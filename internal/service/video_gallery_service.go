package service

import (
	"context"
	"fmt"
	"log"

	appError "github.com/lelecodedev/villa-backend/internal/apperror"
	"github.com/lelecodedev/villa-backend/internal/dto"
	"github.com/lelecodedev/villa-backend/internal/mapper"
	"github.com/lelecodedev/villa-backend/internal/media"
	"github.com/lelecodedev/villa-backend/internal/model"
	"github.com/lelecodedev/villa-backend/internal/repository"
	"github.com/lelecodedev/villa-backend/internal/video"

	"gorm.io/gorm"
)

type VideoGalleryService struct {
	txManager *repository.TxManager
	repo      *repository.VideoGalleryRepository
}

func NewVideoGalleryService(
	txManager *repository.TxManager,
	repo *repository.VideoGalleryRepository,
) *VideoGalleryService {
	return &VideoGalleryService{
		txManager: txManager,
		repo:      repo,
	}
}

var encodeSem = make(chan struct{}, 1)

const rawDir = "uploads/video_galleries/_raw"

func (s *VideoGalleryService) encodeAsync(id uint, rawPath string, oldVideo *string) {
	go func() {
		encodeSem <- struct{}{}
		defer func() { <-encodeSem }()
		defer media.Delete(rawPath)

		finalPath, err := video.Compress(rawPath, "uploads/video_galleries", video.DefaultOptions())
		if err != nil {
			log.Printf("video %d failed: %v", id, err)
			_ = s.repo.UpdateVideoResult(context.Background(), id, oldVideo, "failed")
			return
		}

		if err := s.repo.UpdateVideoResult(context.Background(), id, &finalPath, "ready"); err != nil {
			_ = media.Delete(finalPath)
			return
		}

		if oldVideo != nil {
			_ = media.Delete(*oldVideo)
		}
	}()
}

func (s *VideoGalleryService) GetAll(ctx context.Context, query dto.VideoGalleryQuery) ([]dto.VideoGalleryResponse, int64, error) {
	videoGalleries, total, err := s.repo.GetAll(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]dto.VideoGalleryResponse, 0, len(videoGalleries))
	for _, videoGallery := range videoGalleries {
		responses = append(responses, mapper.ToVideoGalleryResponse(&videoGallery))
	}

	return responses, total, nil
}

func (s *VideoGalleryService) GetByID(ctx context.Context, id uint) (dto.VideoGalleryResponse, error) {
	gallery, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return dto.VideoGalleryResponse{}, err
	}
	if gallery == nil {
		return dto.VideoGalleryResponse{}, appError.NotFound(fmt.Sprintf("Video gallery not found with ID: %d", id))
	}

	return mapper.ToVideoGalleryResponse(gallery), nil
}

func (s *VideoGalleryService) Create(ctx context.Context, req dto.VideoGalleryRequest) (dto.VideoGalleryResponse, error) {
	var rawPath *string
	if req.Video != nil {
		path, err := video.SaveRaw(rawDir, req.Video, video.DefaultOptions())
		if err != nil {
			return dto.VideoGalleryResponse{}, err
		}

		rawPath = &path
	}

	var createdGallery *model.VideoGallery
	if err := s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)

		var sortOrder int
		if req.SortOrder == nil {
			maxOrder, err := txRepo.GetMaxSortOrder(ctx)
			if err != nil {
				return err
			}
			sortOrder = maxOrder + 1
		} else {
			sortOrder = *req.SortOrder
			if err := txRepo.ShiftSortOrder(ctx, sortOrder); err != nil {
				return err
			}
		}

		gallery := mapper.ToVideoGalleryModel(req, nil, sortOrder)
		gallery.Status = model.VideoGalleryStatusReady
		if rawPath != nil {
			gallery.Status = model.VideoGalleryStatusProcessing
		}

		if err := txRepo.Create(ctx, gallery); err != nil {
			return err
		}

		createdGallery = gallery

		return nil
	}); err != nil {
		if rawPath != nil {
			_ = media.Delete(*rawPath)
		}
		return dto.VideoGalleryResponse{}, err
	}

	if rawPath != nil {
		s.encodeAsync(createdGallery.ID, *rawPath, nil)
	}

	return mapper.ToVideoGalleryResponse(createdGallery), nil
}

func (s *VideoGalleryService) Update(ctx context.Context, req dto.VideoGalleryRequest, id uint) (dto.VideoGalleryResponse, error) {
	var updatedVideoGallery *model.VideoGallery
	var oldVideo *string
	var rawPath *string

	if req.Video != nil {
		p, err := video.SaveRaw(rawDir, req.Video, video.DefaultOptions())
		if err != nil {
			return dto.VideoGalleryResponse{}, err
		}
		rawPath = &p
	}

	if err := s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)

		gallery, err := txRepo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if gallery == nil {
			return appError.NotFound(fmt.Sprintf("Video gallery not found with ID: %d", id))
		}
		if rawPath != nil && gallery.Status == "processing" {
			return appError.BadRequest("A video is still being processed for this gallery")
		}

		oldOrder := gallery.SortOrder
		newOrder := req.SortOrder

		if newOrder == nil {
			newOrder = &oldOrder
		} else if *newOrder != oldOrder {
			if *newOrder < oldOrder {
				if err := txRepo.UpdateSortOrderRange(ctx, *newOrder, oldOrder-1, +1); err != nil {
					return err
				}
			} else {
				if err := txRepo.UpdateSortOrderRange(ctx, oldOrder+1, *newOrder, -1); err != nil {
					return err
				}
			}
		}

		mapper.UpdateVideoGalleryModel(gallery, req, gallery.Video, *newOrder)

		if rawPath != nil {
			oldVideo = gallery.Video
			gallery.Status = "processing"
		}

		if err := txRepo.Update(ctx, gallery); err != nil {
			return err
		}

		updatedVideoGallery = gallery
		return nil
	}); err != nil {
		if rawPath != nil {
			if delErr := media.Delete(*rawPath); delErr != nil {
				log.Printf("failed to cleanup raw video %s: %v", *rawPath, delErr)
			}
		}

		return dto.VideoGalleryResponse{}, err
	}

	if rawPath != nil {
		s.encodeAsync(id, *rawPath, oldVideo)
	}

	return mapper.ToVideoGalleryResponse(updatedVideoGallery), nil
}

func (s *VideoGalleryService) Delete(ctx context.Context, id uint) error {
	var videoPath *string

	if err := s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)

		gallery, err := txRepo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if gallery == nil {
			return appError.NotFound(fmt.Sprintf("Video gallery not found with ID: %d", id))
		}

		videoPath = gallery.Video

		maxOrder, err := txRepo.GetMaxSortOrder(ctx)
		if err != nil {
			return err
		}
		if err := txRepo.UpdateSortOrderRange(ctx, gallery.SortOrder+1, maxOrder, -1); err != nil {
			return err
		}

		return txRepo.Delete(ctx, gallery)
	}); err != nil {
		return err
	}

	if videoPath != nil {
		if delErr := media.Delete(*videoPath); delErr != nil {
			log.Printf("failed to delete video %s: %v", *videoPath, delErr)
		}
	}

	return nil
}
