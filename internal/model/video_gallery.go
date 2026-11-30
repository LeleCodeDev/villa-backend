package model

import (
	"time"

	"gorm.io/gorm"
)

type VideoGalleryType string

const (
	VideoGalleryTypeBooking VideoGalleryType = "booking"
	VideoGalleryTypeWedding VideoGalleryType = "wedding"
)

type VideoGallery struct {
	ID          uint             `gorm:"primaryKey"`
	Title       string           `gorm:"not null"`
	Description string           `gorm:"not null"`
	Video       *string          `gorm:"type:varchar(255)"`
	Type        VideoGalleryType `gorm:"type:varchar(20);not null;default:'booking';check:type IN ('booking','wedding')"`
	SortOrder   int              `gorm:"not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}
