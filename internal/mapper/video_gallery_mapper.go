package mapper

import (
	"github.com/lelecodedev/villa-backend/internal/dto"
	"github.com/lelecodedev/villa-backend/internal/media"
	"github.com/lelecodedev/villa-backend/internal/model"
)

func ToVideoGalleryResponse(gallery *model.VideoGallery) dto.VideoGalleryResponse {
	return dto.VideoGalleryResponse{
		ID:          gallery.ID,
		Title:       gallery.Title,
		Description: gallery.Description,
		Type:        gallery.Type,
		Video:       media.BuildURLPtr(gallery.Video),
		Status:      gallery.Status,
		SortOrder:   gallery.SortOrder,
		CreatedAt:   gallery.CreatedAt,
		UpdatedAt:   gallery.UpdatedAt,
	}
}

func ToVideoGalleryModel(req dto.VideoGalleryRequest, filename *string, order int) *model.VideoGallery {
	return &model.VideoGallery{
		Title:       req.Title,
		Description: req.Description,
		Type:        req.Type,
		Video:       filename,
		SortOrder:   order,
	}
}

func UpdateVideoGalleryModel(gallery *model.VideoGallery, req dto.VideoGalleryRequest, filename *string, order int) {
	gallery.Title = req.Title
	gallery.Description = req.Description
	gallery.Type = req.Type
	gallery.Video = filename
	gallery.SortOrder = order
}
