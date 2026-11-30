package repository

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/lelecodedev/villa-backend/internal/dto"
	"github.com/lelecodedev/villa-backend/internal/model"
	"gorm.io/gorm"
)

type BookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) WithTx(tx *gorm.DB) *BookingRepository {
	return &BookingRepository{db: tx}
}

func (r *BookingRepository) GetAll(ctx context.Context, query dto.BookingQuery, userID *uint) ([]model.Booking, int64, error) {
	var bookings []model.Booking
	var total int64

	db := r.db.WithContext(ctx).
		Preload("User").
		Preload("RentalOption").
		Preload("Reason").
		Model(&model.Booking{})

	if userID != nil {
		db = db.Where("user_id = ?", userID)
	}

	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}

	if query.StartDate != "" {
		db = db.Where("check_in_date >= ? ", query.StartDate)
	}

	if query.EndDate != "" {
		db = db.Where("check_out_date <= ? ", query.EndDate)
	}

	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	db = db.Order("created_at " + string(query.Sort))

	if !query.Unpage {
		db = db.Offset(query.GetOffset()).Limit(query.Size)
	}

	if err := db.Find(&bookings).Error; err != nil {
		return nil, 0, err
	}

	return bookings, total, nil
}

func (r *BookingRepository) GetByID(ctx context.Context, id uint) (*model.Booking, error) {
	var booking model.Booking

	if err := r.db.WithContext(ctx).
		Preload("User").
		Preload("RentalOption").
		Preload("Reason").
		First(&booking, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &booking, nil
}

func (r *BookingRepository) ExpiresBookings(ctx context.Context, now time.Time) (int64, error) {
	updates := map[string]any{
		"status":     model.BookingStatusExpired,
		"expires_at": nil,
	}

	res := r.db.WithContext(ctx).Model(&model.Booking{}).
		Where("status = ? AND expires_at IS NOT NULL AND expires_at <= ?",
			model.BookingStatusPending,
			now,
		).
		Updates(updates)

	return res.RowsAffected, res.Error
}

func (r *BookingRepository) TransitionStatus(ctx context.Context, id uint, from, to model.BookingStatus) (bool, error) {
	updates := map[string]any{"status": to}

	if slices.Contains([]model.BookingStatus{
		model.BookingStatusPartiallyPaid,
		model.BookingStatusPaid,
		model.BookingStatusExpired,
		model.BookingStatusCanceled,
	}, to) {
		updates["expires_at"] = nil
	}

	res := r.db.WithContext(ctx).Model(&model.Booking{}).
		Where("id = ? AND status = ?", id, from).
		Updates(updates)
	return res.RowsAffected == 1, res.Error
}

func (r *BookingRepository) SetNullRentalOptionID(ctx context.Context, rentalOptionID uint) error {
	updates := map[string]any{"rental_option_id": nil}
	return r.db.WithContext(ctx).
		Model(&model.Booking{}).
		Where("rental_option_id = ?", rentalOptionID).
		Updates(updates).Error
}

func (r *BookingRepository) SetNullVoucherID(ctx context.Context, voucherID uint) error {
	updates := map[string]any{"voucher_id": nil}
	return r.db.WithContext(ctx).
		Model(&model.Booking{}).
		Where("voucher_id = ?", voucherID).
		Updates(updates).Error
}

func (r *BookingRepository) Create(ctx context.Context, booking *model.Booking) error {
	return r.db.WithContext(ctx).Create(booking).Error
}

func (r *BookingRepository) Update(ctx context.Context, booking *model.Booking) error {
	return r.db.WithContext(ctx).Save(booking).Error
}

func (r *BookingRepository) Delete(ctx context.Context, booking *model.Booking) error {
	return r.db.WithContext(ctx).Delete(booking).Error
}

func (r *BookingRepository) GetBookingConflicts(ctx context.Context, optionID uint, in time.Time, out time.Time, excludeID uint) ([]model.Booking, error) {
	var conflicts []model.Booking
	db := r.db.WithContext(ctx).
		Where("rental_option_id = ?", optionID).
		Where("status NOT IN ?", []model.BookingStatus{
			model.BookingStatusCanceled,
			model.BookingStatusExpired,
			model.BookingStatusCompleted,
			model.BookingStatusNotShow,
		}).
		Where("check_in_date < ? AND check_out_date > ?", out, in)

	if excludeID > 0 {
		db = db.Where("id != ?", excludeID)
	}

	if err := db.Find(&conflicts).Error; err != nil {
		return nil, err
	}

	return conflicts, nil
}

func (r *BookingRepository) CountVoucherUsage(ctx context.Context, userID, voucherID uint) (int64, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&model.Booking{}).
		Where("user_id = ? AND voucher_id = ? AND status NOT IN ?",
			userID,
			voucherID,
			[]model.BookingStatus{model.BookingStatusCanceled, model.BookingStatusExpired},
		).
		Count(&count).Error

	return count, err
}
