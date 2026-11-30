// Package job
package job

import (
	"time"

	"github.com/lelecodedev/villa-backend/internal/scheduler"
	"github.com/lelecodedev/villa-backend/internal/service"
)

func RegisterBookingJob(s *scheduler.Scheduler, service *service.BookingService) {
	t := &scheduler.Task{
		ID:       "sync-expired-booking",
		Interval: time.Minute,
		Fn:       service.SyncExpired,
	}
	s.AddTask(t)
	t.RunNow()
}

func RegisterEventBookingJob(s *scheduler.Scheduler, service *service.EventBookingService) {
	t := &scheduler.Task{
		ID:       "sync-expired-event-booking",
		Interval: time.Minute,
		Fn:       service.SyncExpired,
	}
	s.AddTask(t)
	t.RunNow()
}

func Register(s *scheduler.Scheduler, bookingService *service.BookingService, eventBookingService *service.EventBookingService) {
	RegisterBookingJob(s, bookingService)
	RegisterEventBookingJob(s, eventBookingService)
}
