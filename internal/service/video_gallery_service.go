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
	var createdVideoGallery *model.VideoGallery
	var videoPath *string

	if req.Video != nil {
		path, err := video.Save("uploads/video_galleries", req.Video, video.DefaultOptions())
		if err != nil {
			return dto.VideoGalleryResponse{}, err
		}
		videoPath = &path
	}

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

		gallery := mapper.ToVideoGalleryModel(req, videoPath, sortOrder)
		if err := txRepo.Create(ctx, gallery); err != nil {
			return err
		}

		createdVideoGallery = gallery
		return nil
	}); err != nil {
		if videoPath != nil {
			if delErr := media.Delete(*videoPath); delErr != nil {
				log.Printf("failed to cleanup video %s: %v", *videoPath, delErr)
			}
		}
		return dto.VideoGalleryResponse{}, err
	}

	return mapper.ToVideoGalleryResponse(createdVideoGallery), nil
}

func (s *VideoGalleryService) Update(ctx context.Context, req dto.VideoGalleryRequest, id uint) (dto.VideoGalleryResponse, error) {
	var updatedVideoGallery *model.VideoGallery
	var oldVideo *string
	var newVideo *string

	if req.Video != nil {
		existing, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return dto.VideoGalleryResponse{}, err
		}
		if existing == nil {
			return dto.VideoGalleryResponse{}, appError.NotFound(fmt.Sprintf("Video gallery not found with ID: %d", id))
		}

		path, err := video.Save("uploads/video_galleries", req.Video, video.DefaultOptions())
		if err != nil {
			return dto.VideoGalleryResponse{}, err
		}
		newVideo = &path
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

		videoPath := gallery.Video
		if newVideo != nil {
			oldVideo = gallery.Video
			videoPath = newVideo
		}

		mapper.UpdateVideoGalleryModel(gallery, req, videoPath, *newOrder)
		if err := txRepo.Update(ctx, gallery); err != nil {
			return err
		}

		updatedVideoGallery = gallery
		return nil
	}); err != nil {
		if newVideo != nil {
			if delErr := media.Delete(*newVideo); delErr != nil {
				log.Printf("failed to cleanup new video %s: %v", *newVideo, delErr)
			}
		}
		return dto.VideoGalleryResponse{}, err
	}

	if oldVideo != nil {
		if delErr := media.Delete(*oldVideo); delErr != nil {
			log.Printf("failed to delete old video %s: %v", *oldVideo, delErr)
		}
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
