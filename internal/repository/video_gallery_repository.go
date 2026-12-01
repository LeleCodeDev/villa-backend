package repository

import (
	"context"
	"errors"

	"github.com/lelecodedev/villa-backend/internal/dto"
	"github.com/lelecodedev/villa-backend/internal/model"
	"gorm.io/gorm"
)

type VideoGalleryRepository struct {
	db *gorm.DB
}

func NewVideoGalleryRepository(db *gorm.DB) *VideoGalleryRepository {
	return &VideoGalleryRepository{db: db}
}

func (r *VideoGalleryRepository) WithTx(tx *gorm.DB) *VideoGalleryRepository {
	return &VideoGalleryRepository{db: tx}
}

func (r *VideoGalleryRepository) GetAll(ctx context.Context, query dto.VideoGalleryQuery) ([]model.VideoGallery, int64, error) {
	var videoGalleries []model.VideoGallery
	var total int64

	db := r.db.WithContext(ctx).Model(&model.VideoGallery{})

	if query.Type != "" {
		db = db.Where("type = ?", query.Type)
	}

	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	db = db.Order("sort_order " + string(query.Sort))

	if !query.Unpage {
		db = db.Offset(query.GetOffset()).Limit(query.Size)
	}

	if err := db.Find(&videoGalleries).Error; err != nil {
		return nil, 0, err
	}

	return videoGalleries, total, nil
}

func (r *VideoGalleryRepository) GetByID(ctx context.Context, id uint) (*model.VideoGallery, error) {
	var videoGallery model.VideoGallery

	if err := r.db.WithContext(ctx).First(&videoGallery, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &videoGallery, nil
}

func (r *VideoGalleryRepository) Create(ctx context.Context, videoGallery *model.VideoGallery) error {
	return r.db.WithContext(ctx).Create(videoGallery).Error
}

func (r *VideoGalleryRepository) Update(ctx context.Context, videoGallery *model.VideoGallery) error {
	return r.db.WithContext(ctx).Save(videoGallery).Error
}

func (r *VideoGalleryRepository) Delete(ctx context.Context, videoGallery *model.VideoGallery) error {
	return r.db.WithContext(ctx).Delete(videoGallery).Error
}

func (r *VideoGalleryRepository) GetMaxSortOrder(ctx context.Context) (int, error) {
	var max int

	err := r.db.WithContext(ctx).
		Model(&model.VideoGallery{}).
		Select("COALESCE(MAX(sort_order), 0)").
		Scan(&max).Error

	return max, err
}

func (r *VideoGalleryRepository) UpdateSortOrderRange(ctx context.Context, start, end, delta int) error {
	return r.db.WithContext(ctx).
		Model(&model.VideoGallery{}).
		Where("sort_order BETWEEN ? AND ?", start, end).
		Update("sort_order", gorm.Expr("sort_order + ?", delta)).Error
}

func (r *VideoGalleryRepository) ShiftSortOrder(ctx context.Context, sortOrder int) error {
	return r.db.WithContext(ctx).
		Model(&model.VideoGallery{}).
		Where("sort_order >= ?", sortOrder).
		Update("sort_order", gorm.Expr("sort_order + 1")).Error
}

func (r *VideoGalleryRepository) UpdateVideoResult(ctx context.Context, id uint, path *string, status string) error {
	res := r.db.WithContext(ctx).Model(&model.VideoGallery{}).
		Where("id = ?", id).
		Updates(map[string]any{"video": path, "status": status})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
