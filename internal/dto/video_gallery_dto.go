package dto

import (
	"mime/multipart"
	"time"

	"github.com/lelecodedev/villa-backend/internal/model"
)

type (
	VideoGalleryQuery struct {
		PaginationQuery
		SortQuery
		Type   model.VideoGalleryType `form:"type" binding:"omitempty,oneof=booking wedding"`
		Unpage bool                   `form:"unpage"`
	}

	VideoGalleryResponse struct {
		ID          uint                     `json:"id"`
		Title       string                   `json:"title"`
		Description string                   `json:"description"`
		Video       *string                  `json:"video"`
		Type        model.VideoGalleryType   `json:"type"`
		Status      model.VideoGalleryStatus `json:"status"`
		SortOrder   int                      `json:"sort_order"`
		CreatedAt   time.Time                `json:"created_at"`
		UpdatedAt   time.Time                `json:"updated_at"`
	}

	VideoGalleryRequest struct {
		Title       string                 `json:"title" form:"title" binding:"required"`
		Description string                 `json:"description" form:"description" binding:"required"`
		SortOrder   *int                   `json:"sort_order" form:"sort_order" binding:"omitempty,gt=0"`
		Video       *multipart.FileHeader  `json:"video" form:"video" binding:"omitempty"`
		Type        model.VideoGalleryType `json:"type" form:"type" binding:"required,oneof=booking wedding"`
	}
)

func (gq *VideoGalleryQuery) SetDefault() {
	gq.setDefaultPagination()
	gq.SetDefaultSort(SortAsc)
}
