// Package bootstrap
package bootstrap

import (
	"github.com/lelecodedev/villa-backend/internal/middleware"
	"github.com/lelecodedev/villa-backend/internal/model"
)

func (a *App) RegisterRoute() {
	api := a.Router.Group("/api")

	api.Static("/uploads", "uploads")

	auth := api.Group("/auth")
	{
		auth.POST("/register", a.AuthHandler.Register)
		auth.POST("/login", a.AuthHandler.Login)
	}

	public := api.Group("")
	{
		// Health
		public.GET("/health", a.HealthHandler.CheckHealth)

		// Hero Section
		public.GET("/hero-section", a.HeroSectionHandler.GetHeroSection)

		// FAQ
		public.GET("/faqs", a.FaqHandler.GetAllFaqs)

		// Gallery
		public.GET("/galleries", a.GalleryHandler.GetAllGalleries)

		// Video Gallery
		public.GET("/video-galleries", a.VideoGalleryHandler.GetAllVideoGalleries)

		// Application
		public.GET("/application", a.ApplicationHandler.GetApplication)

		// Testimony
		public.GET("/testimonies", a.TestimonyHandler.GetAllTestimonies)

		// Villa Package
		public.GET("/villa-packages", a.VillaPackageHandler.GetAllVillaPackages)

		// Villa Package List
		public.GET("/villa-package-lists", a.VillaPackageListHandler.GetAllVillaPackageLists)

		// Pricelist
		public.GET("/pricelists", a.PricelistHandler.GetAllPricelists)
		public.GET("/pricelists/:id", a.PricelistHandler.GetPricelistByID)

		// Facility
		public.GET("/facilities", a.FacilityHandler.GetAllFacilities)

		// Specification
		public.GET("/specifications", a.SpecificationHandler.GetAllSpecifications)

		// Specification Gallery
		public.GET("/specification-gallery", a.SpecificationGalleryHandler.GetSpecificationGallery)

		// Addon
		public.GET("/addons", a.AddonHandler.GetAllAddons)

		// Addon List
		public.GET("/addon-lists", a.AddonListHandler.GetAllAddonLists)

		// Logo
		public.GET("/logos", a.LogoHandler.GetAllLogos)

		// Message
		public.POST("/messages", a.MessageHandler.CreateMessage)

		// Rental Option
		public.GET("/rental-options", a.RentalOptionHandler.GetAllRentalOptions)
		public.GET("/rental-options/available", a.RentalOptionHandler.GetAvailableRentalOptions)
		public.GET("/rental-options/:id", a.RentalOptionHandler.GetRentalOptionByID)
		public.GET("/rental-options/:id/rental-prices", a.RentalOptionHandler.GetAllRentalPriceByRentalOptionID)

		// Attraction
		public.GET("/attractions", a.AttractionHandler.GetAllAttractions)

		// Transport
		public.GET("/transports", a.TransportHandler.GetAllTransports)

		// Reason
		public.GET("/reasons", a.ReasonHandler.GetAllReasons)

		// Whatsapp Template
		public.GET("/whatsapp-templates", a.WhatsappTemplateHandler.GetAllWhatsappTemplates)

		// Rental Price
		public.GET("/rental-prices", a.RentalPriceHandler.GetAllRentalPrices)
		public.GET("/rental-prices/:id", a.RentalPriceHandler.GetRentalPriceByID)

		// Villa Rule
		public.GET("/villa-rules", a.VillaRuleHandler.GetAllVillaRules)

		// Payment Callback
		public.POST("/payments/midtrans/notification", a.PaymentHandler.Notification)
	}

	authenticated := api.Group("")
	authenticated.Use(a.AuthMiddleware)

	adminAndUser := authenticated.Group("")
	adminAndUser.Use(middleware.RoleMiddleware(model.RoleAdmin, model.RoleUser))
	{
		// Booking
		adminAndUser.GET("/bookings/:id", a.BookingHandler.GetBookingByID)

		// Event Booking
		adminAndUser.GET("/event-bookings/:id", a.EventBookingHandler.GetEventBookingByID)

		// Event Booking Request
		adminAndUser.GET("/event-requests/:id", a.EventBookingRequestHandler.GetEventBookingRequestByID)

		// Whatsapp Message
		adminAndUser.POST("/whatsapp/send-text", a.WhatsappHandler.SendText)
	}

	user := authenticated.Group("")
	user.Use(middleware.RoleMiddleware(model.RoleUser))
	{
		// Booking
		user.GET("/my-bookings", a.BookingHandler.GetMyBookings)
		user.POST("/my-bookings", a.BookingHandler.CreateBooking)
		user.POST("/my-bookings/:id/balance", a.BookingHandler.PayBookingBalance)
		user.PUT("/my-bookings/:id/cancel", a.BookingHandler.CanceledBooking)

		// Event Booking
		user.GET("/my-event-bookings", a.EventBookingHandler.GetMyEventBookings)
		user.POST("/my-event-bookings", a.EventBookingHandler.CreateEventBooking)
		user.PUT("/my-event-bookings/:id/cancel", a.EventBookingHandler.CanceledEventBooking)

		// Event Booking Request
		user.GET("/my-event-requests", a.EventBookingRequestHandler.GetMyEventBookingRequests)
		user.POST("/my-event-requests", a.EventBookingRequestHandler.CreateEventBookingRequest)
		user.PUT("/my-event-requests/:id/cancel", a.EventBookingRequestHandler.CancelEventBookingRequest)
		user.PUT("/my-event-requests/:id/pay", a.EventBookingRequestHandler.PayEventBookingRequest)

		// Reason
		user.POST("/my-reasons", a.ReasonHandler.CreateCustomReason)

		// Voucher validate
		user.POST("/vouchers/validate", a.VoucherHandler.ValidateVoucher)
	}

	admin := authenticated.Group("")
	admin.Use(middleware.RoleMiddleware(model.RoleAdmin))
	{
		// User
		admin.GET("/users", a.UserHandler.GetAllUsers)
		admin.GET("/users/:id", a.UserHandler.GetUserByID)
		admin.POST("/users", a.UserHandler.CreateUser)
		admin.PUT("/users/:id", a.UserHandler.UpdateUser)

		// Hero Section
		admin.POST("/hero-section", a.HeroSectionHandler.CreateHeroSection)
		admin.PUT("/hero-section", a.HeroSectionHandler.UpdateHeroSection)
		admin.DELETE("/hero-section", a.HeroSectionHandler.DeleteHeroSection)

		// FAQ
		admin.GET("/faqs/:id", a.FaqHandler.GetFaqByID)
		admin.POST("/faqs", a.FaqHandler.CreateFaq)
		admin.PUT("/faqs/:id", a.FaqHandler.UpdateFaq)
		admin.DELETE("/faqs/:id", a.FaqHandler.DeleteFaq)

		// Gallery
		admin.GET("/galleries/:id", a.GalleryHandler.GetGalleryByID)
		admin.POST("/galleries", a.GalleryHandler.CreateGallery)
		admin.PUT("/galleries/:id", a.GalleryHandler.UpdateGallery)
		admin.DELETE("/galleries/:id", a.GalleryHandler.DeleteGallery)

		// Video Gallery
		admin.GET("/video-galleries/:id", a.VideoGalleryHandler.GetVideoGalleryByID)
		admin.POST("/video-galleries", a.VideoGalleryHandler.CreateVideoGallery)
		admin.PUT("/video-galleries/:id", a.VideoGalleryHandler.UpdateVideoGallery)
		admin.DELETE("/video-galleries/:id", a.VideoGalleryHandler.DeleteVideoGallery)

		// Application
		admin.POST("/application", a.ApplicationHandler.CreateApplication)
		admin.PUT("/application", a.ApplicationHandler.UpdateApplication)
		admin.DELETE("/application", a.ApplicationHandler.DeleteApplication)

		// Testimony
		admin.GET("/testimonies/:id", a.TestimonyHandler.GetTestimonyByID)
		admin.POST("/testimonies", a.TestimonyHandler.CreateTestimony)
		admin.PUT("/testimonies/:id", a.TestimonyHandler.UpdateTestimony)
		admin.DELETE("/testimonies/:id", a.TestimonyHandler.DeleteTestimony)

		// Villa Package
		admin.GET("/villa-packages/:id", a.VillaPackageHandler.GetVillaPackageByID)
		admin.POST("/villa-packages", a.VillaPackageHandler.CreateVillaPackage)
		admin.PUT("/villa-packages/:id", a.VillaPackageHandler.UpdateVillaPackage)
		admin.DELETE("/villa-packages/:id", a.VillaPackageHandler.DeleteVillaPackage)
		admin.GET("/villa-packages/:id/lists", a.VillaPackageHandler.GetAllVillaPackageListsByID)

		// Villa Package List
		admin.GET("/villa-package-lists/:id", a.VillaPackageListHandler.GetVillaPackageListByID)
		admin.POST("/villa-package-lists", a.VillaPackageListHandler.CreateVillaPackageList)
		admin.PUT("/villa-package-lists/:id", a.VillaPackageListHandler.UpdateVillaPackageList)
		admin.DELETE("/villa-package-lists/:id", a.VillaPackageListHandler.DeleteVillaPackageList)

		// Pricelist
		admin.POST("/pricelists", a.PricelistHandler.CreatePricelist)
		admin.PUT("/pricelists/:id", a.PricelistHandler.UpdatePricelist)
		admin.DELETE("/pricelists/:id", a.PricelistHandler.DeletePricelist)

		// Facility
		admin.GET("/facilities/:id", a.FacilityHandler.GetFacilityByID)
		admin.POST("/facilities", a.FacilityHandler.CreateFacility)
		admin.PUT("/facilities/:id", a.FacilityHandler.UpdateFacility)
		admin.DELETE("/facilities/:id", a.FacilityHandler.DeleteFacility)

		// Specification
		admin.GET("/specifications/:id", a.SpecificationHandler.GetSpecificationByID)
		admin.POST("/specifications", a.SpecificationHandler.CreateSpecification)
		admin.PUT("/specifications/:id", a.SpecificationHandler.UpdateSpecification)
		admin.DELETE("/specifications/:id", a.SpecificationHandler.DeleteSpecification)

		// Specification Gallery
		admin.POST("/specification-gallery", a.SpecificationGalleryHandler.CreateSpecificationGallery)
		admin.PUT("/specification-gallery", a.SpecificationGalleryHandler.UpdateSpecificationGallery)
		admin.DELETE("/specification-gallery", a.SpecificationGalleryHandler.DeleteSpecificationGallery)

		// Addon
		admin.GET("/addons/:id", a.AddonHandler.GetAddonByID)
		admin.POST("/addons", a.AddonHandler.CreateAddon)
		admin.PUT("/addons/:id", a.AddonHandler.UpdateAddon)
		admin.DELETE("/addons/:id", a.AddonHandler.DeleteAddon)
		admin.GET("/addons/:id/lists", a.AddonHandler.GetAllAddonListsByID)

		// Addon List
		admin.GET("/addon-lists/:id", a.AddonListHandler.GetAddonListByID)
		admin.POST("/addon-lists", a.AddonListHandler.CreateAddonList)
		admin.PUT("/addon-lists/:id", a.AddonListHandler.UpdateAddonList)
		admin.DELETE("/addon-lists/:id", a.AddonListHandler.DeleteAddonList)

		// Logo
		admin.GET("/logos/:id", a.LogoHandler.GetLogoByID)
		admin.POST("/logos", a.LogoHandler.CreateLogo)
		admin.PUT("/logos/:id", a.LogoHandler.UpdateLogo)
		admin.DELETE("/logos/:id", a.LogoHandler.DeleteLogo)

		// Message
		admin.GET("/messages", a.MessageHandler.GetAllMessages)
		admin.GET("/messages/:id", a.MessageHandler.GetMessageByID)

		// Rental Option
		admin.POST("/rental-options", a.RentalOptionHandler.CreateRentalOption)
		admin.PUT("/rental-options/:id", a.RentalOptionHandler.UpdateRentalOption)
		admin.DELETE("/rental-options/:id", a.RentalOptionHandler.DeleteRentalOption)

		// Attraction
		admin.GET("/attractions/:id", a.AttractionHandler.GetAttractionByID)
		admin.POST("/attractions", a.AttractionHandler.CreateAttraction)
		admin.PUT("/attractions/:id", a.AttractionHandler.UpdateAttraction)
		admin.DELETE("/attractions/:id", a.AttractionHandler.DeleteAttraction)
		admin.GET("/attractions/:id/transports", a.AttractionHandler.GetAllAttractionTransportsByID)

		// Transport
		admin.GET("/transports/:id", a.TransportHandler.GetTransportByID)
		admin.POST("/transports", a.TransportHandler.CreateTransport)
		admin.DELETE("/transports/:id", a.TransportHandler.DeleteTransport)
		admin.PUT("/transports/:id", a.TransportHandler.UpdateTransport)

		// Reason
		admin.GET("/reasons/:id", a.ReasonHandler.GetReasonByID)
		admin.POST("/reasons", a.ReasonHandler.CreateReason)
		admin.PUT("/reasons/:id", a.ReasonHandler.UpdateReason)
		admin.DELETE("/reasons/:id", a.ReasonHandler.DeleteReason)

		// Whatsapp Template
		admin.GET("/whatsapp-templates/:id", a.WhatsappTemplateHandler.GetWhatsappTemplateByID)
		admin.POST("/whatsapp-templates", a.WhatsappTemplateHandler.CreateWhatsappTemplate)
		admin.PUT("/whatsapp-templates/:id", a.WhatsappTemplateHandler.UpdateWhatsappTemplate)
		admin.DELETE("/whatsapp-templates/:id", a.WhatsappTemplateHandler.DeleteWhatsappTemplate)

		// Rental Price
		admin.POST("/rental-prices", a.RentalPriceHandler.CreateRentalPrice)
		admin.PUT("/rental-prices/:id", a.RentalPriceHandler.UpdateRentalPrice)

		// Season Period
		admin.GET("/seasons", a.SeasonPeriodHandler.GetAllSeasonPeriods)
		admin.GET("/seasons/:id", a.SeasonPeriodHandler.GetSeasonPeriodByID)
		admin.POST("/seasons", a.SeasonPeriodHandler.CreateSeasonPeriod)
		admin.PUT("/seasons/:id", a.SeasonPeriodHandler.UpdateSeasonPeriod)

		// Booking
		admin.GET("/bookings", a.BookingHandler.GetAllBookings)
		admin.PUT("/bookings/:id/check-in", a.BookingHandler.CheckInBooking)
		admin.PUT("/bookings/:id/complete", a.BookingHandler.CompletedBooking)

		// Event Booking
		admin.GET("/event-bookings", a.EventBookingHandler.GetAllEventBookings)
		admin.PUT("/event-bookings/:id/check-in", a.EventBookingHandler.CheckInEventBooking)
		admin.PUT("/event-bookings/:id/complete", a.EventBookingHandler.CompletedEventBooking)

		// Event Booking Request
		admin.GET("/event-requests", a.EventBookingRequestHandler.GetAllEventBookingRequests)
		admin.PUT("/event-requests/:id/approve", a.EventBookingRequestHandler.ApproveEventBookingRequest)
		admin.PUT("/event-requests/:id/reject", a.EventBookingRequestHandler.RejectEventBookingRequest)

		// Villa Rule
		admin.GET("/villa-rules/:id", a.VillaRuleHandler.GetVillaRuleByID)
		admin.POST("/villa-rules", a.VillaRuleHandler.CreateVillaRule)
		admin.PUT("/villa-rules/:id", a.VillaRuleHandler.UpdateVillaRule)
		admin.DELETE("/villa-rules/:id", a.VillaRuleHandler.DeleteVillaRule)

		// Voucher
		admin.GET("/vouchers", a.VoucherHandler.GetAllVouchers)
		admin.GET("/vouchers/:id", a.VoucherHandler.GetVoucherByID)
		admin.POST("/vouchers", a.VoucherHandler.CreateVoucher)
		admin.PUT("/vouchers/:id", a.VoucherHandler.UpdateVoucher)
		admin.DELETE("/vouchers/:id", a.VoucherHandler.DeleteVoucher)

		// Payment
		admin.GET("/payments", a.PaymentHandler.GetAllPayments)
		admin.GET("/payments/:id", a.PaymentHandler.GetPaymentByID)
	}
}
