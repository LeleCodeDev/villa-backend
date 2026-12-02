package service

import (
	"context"
	"fmt"
	"log"
	"math"
	"strconv"

	appError "github.com/lelecodedev/villa-backend/internal/apperror"
	"github.com/lelecodedev/villa-backend/internal/client"
	"github.com/lelecodedev/villa-backend/internal/dto"
	"github.com/lelecodedev/villa-backend/internal/mapper"
	"github.com/lelecodedev/villa-backend/internal/model"
	"github.com/lelecodedev/villa-backend/internal/notification"
	"github.com/lelecodedev/villa-backend/internal/payment"
	"github.com/lelecodedev/villa-backend/internal/repository"
	"gorm.io/gorm"
)

type PaymentService struct {
	txManager        *repository.TxManager
	paymentRepo      *repository.PaymentRepository
	bookingRepo      *repository.BookingRepository
	eventBookingRepo *repository.EventBookingRepository
	applicationRepo  *repository.ApplicationRepository
	voucherService   *VoucherService
	gateway          *payment.MidtransGateway
	client           *client.WhatsappClient
	notifier         *notification.Notifier
}

func NewPaymentService(
	txManager *repository.TxManager,
	paymentRepo *repository.PaymentRepository,
	bookingRepo *repository.BookingRepository,
	eventBookingRepo *repository.EventBookingRepository,
	applicationRepo *repository.ApplicationRepository,
	voucherService *VoucherService,
	gateway *payment.MidtransGateway,
	client *client.WhatsappClient,
	notifier *notification.Notifier,
) *PaymentService {
	return &PaymentService{
		txManager:        txManager,
		paymentRepo:      paymentRepo,
		bookingRepo:      bookingRepo,
		eventBookingRepo: eventBookingRepo,
		applicationRepo:  applicationRepo,
		voucherService:   voucherService,
		gateway:          gateway,
		client:           client,
		notifier:         notifier,
	}
}

func (s *PaymentService) GetAll(ctx context.Context, query dto.PaymentQuery) ([]dto.AdminPaymentResponse, int64, error) {
	payments, total, err := s.paymentRepo.GetAll(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]dto.AdminPaymentResponse, 0, len(payments))
	for _, payment := range payments {
		responses = append(responses, mapper.ToAdminPaymentResponse(&payment))
	}

	return responses, total, nil
}

func (s *PaymentService) GetByID(ctx context.Context, id uint) (dto.AdminPaymentResponse, error) {
	payment, err := s.paymentRepo.GetByID(ctx, id)
	if err != nil {
		return dto.AdminPaymentResponse{}, err
	}
	if payment == nil {
		return dto.AdminPaymentResponse{}, appError.NotFound(fmt.Sprintf("Payment not found with ID: %d", id))
	}

	return mapper.ToAdminPaymentResponse(payment), err
}

func (s *PaymentService) HandleNotificationCallback(ctx context.Context, n dto.MidtransCallbackRequest) error {
	p, err := s.paymentRepo.GetByOrderID(ctx, n.OrderID)
	if err != nil {
		return err
	}
	if p == nil {
		return appError.NotFound(fmt.Sprintf("Payment not found with order ID : %s", n.OrderID))
	}

	checkID := n.OrderID
	if n.Bank == "seabank" || n.Bank == "bsi" {
		checkID = n.TransactionID
	}

	status, err := s.gateway.CheckTransaction(ctx, checkID)
	if err != nil {
		return err
	}

	grossAmount, err := strconv.ParseFloat(n.GrossAmount, 64)
	if err != nil || int64(math.Round(grossAmount)) != p.Amount {
		return appError.Conflict("Amount mismatch")
	}

	target, ok := mapPaymentStatus(status.TransactionStatus, status.FraudStatus)
	if !ok || p.Status == target {
		return nil
	}

	if err := s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		txPaymentRepo := s.paymentRepo.WithTx(tx)
		txBookingRepo := s.bookingRepo.WithTx(tx)
		txEventBookingRepo := s.eventBookingRepo.WithTx(tx)

		updated, err := txPaymentRepo.TransitionStatus(ctx, p.ID, model.PaymentStatusPending, target)
		if err != nil {
			return err
		}
		if !updated {
			if target == model.PaymentStatusPaid {
				log.Printf("REVIEW NEEDED: payment %s paid but was already %s", p.OrderID, p.Status)
			}

			return nil
		}

		if p.BookingID != nil {
			from, to, ok := bookingTransition(p.Kind, target)
			if !ok {
				return nil
			}

			moved, err := txBookingRepo.TransitionStatus(ctx, *p.BookingID, from, to)
			if err != nil {
				return err
			}

			if !moved && target == model.PaymentStatusPaid {
				log.Printf("REVIEW NEEDED: payment %s paid but booking not in status %s", p.OrderID, from)
			}

			if p.Booking != nil && (to == model.BookingStatusPaid || to == model.BookingStatusPartiallyPaid) {
				go s.notify(p, p.Booking, nil)
			}

		}

		if p.EventBookingID != nil {
			from, to, ok := eventBookingTransition(p.Kind, target)
			if !ok {
				return nil
			}

			moved, err := txEventBookingRepo.TransitionStatus(ctx, *p.EventBookingID, from, to)
			if err != nil {
				return err
			}

			if !moved && target == model.PaymentStatusPaid {
				log.Printf("REVIEW NEEDED: payment %s paid but event booking not in status %s", p.OrderID, from)
			}

			if p.EventBooking != nil && to == model.EventBookingStatusPaid {
				go s.notify(p, nil, p.EventBooking)
			}
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

func (s *PaymentService) notify(payment *model.Payment, booking *model.Booking, eventBooking *model.EventBooking) {
	s.notifier.Send(payment.OrderID, func(ctx context.Context, app *model.Application) []notification.Message {
		var reward *model.Voucher

		if booking != nil && payment.Kind == model.PaymentKindFull {
			v, err := s.voucherService.CreateRewardVoucher(ctx, booking)
			if err != nil {
				log.Printf("notify %s: failed to create voucher: %v", payment.OrderID, err)
			}

			reward = v
		}

		return notification.PaidMessages(app, payment, booking, eventBooking, reward)
	})
}

func mapPaymentStatus(transactionStatus, fraudStatus string) (model.PaymentStatus, bool) {
	switch transactionStatus {
	case "settlement":
		return model.PaymentStatusPaid, true
	case "capture":
		if fraudStatus == "accept" {
			return model.PaymentStatusPaid, true
		}
	case "expire":
		return model.PaymentStatusExpired, true
	case "cancel":
		return model.PaymentStatusCanceled, true
	case "deny":
		return model.PaymentStatusFailed, true
	}
	return "", false
}

func bookingTransition(kind model.PaymentKind, target model.PaymentStatus) (from, to model.BookingStatus, ok bool) {
	switch target {
	case model.PaymentStatusPaid:
		switch kind {
		case model.PaymentKindDeposit:
			return model.BookingStatusPending, model.BookingStatusPartiallyPaid, true
		case model.PaymentKindFull:
			return model.BookingStatusPending, model.BookingStatusPaid, true
		case model.PaymentKindBalance:
			return model.BookingStatusPartiallyPaid, model.BookingStatusPaid, true
		}

	case model.PaymentStatusExpired, model.PaymentStatusFailed, model.PaymentStatusCanceled:
		if kind == model.PaymentKindBalance {
			return "", "", false
		}

		switch target {
		case model.PaymentStatusExpired:
			return model.BookingStatusPending, model.BookingStatusExpired, true
		default:
			return model.BookingStatusPending, model.BookingStatusCanceled, true
		}
	}

	return "", "", false
}

func eventBookingTransition(kind model.PaymentKind, target model.PaymentStatus) (from, to model.EventBookingStatus, ok bool) {
	if kind == model.PaymentKindFull && target == model.PaymentStatusPaid {
		return model.EventBookingStatusPending, model.EventBookingStatusPaid, true
	}
	return "", "", false
}
