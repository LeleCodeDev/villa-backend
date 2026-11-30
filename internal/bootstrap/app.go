package bootstrap

import (
	"reflect"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/lelecodedev/villa-backend/internal/client"
	"github.com/lelecodedev/villa-backend/internal/config"
	"github.com/lelecodedev/villa-backend/internal/database"
	"github.com/lelecodedev/villa-backend/internal/handler"
	"github.com/lelecodedev/villa-backend/internal/job"
	"github.com/lelecodedev/villa-backend/internal/middleware"
	"github.com/lelecodedev/villa-backend/internal/notification"
	"github.com/lelecodedev/villa-backend/internal/payment"
	"github.com/lelecodedev/villa-backend/internal/repository"
	"github.com/lelecodedev/villa-backend/internal/scheduler"
	"github.com/lelecodedev/villa-backend/internal/service"
	"gorm.io/gorm"
)

type App struct {
	Router                      *gin.Engine
	DB                          *gorm.DB
	Scheduler                   *scheduler.Scheduler
	AuthMiddleware              gin.HandlerFunc
	HealthHandler               *handler.HealthHandler
	AuthHandler                 *handler.AuthHandler
	UserHandler                 *handler.UserHandler
	ApplicationHandler          *handler.ApplicationHandler
	HeroSectionHandler          *handler.HeroSectionHandler
	FaqHandler                  *handler.FaqHandler
	GalleryHandler              *handler.GalleryHandler
	TestimonyHandler            *handler.TestimonyHandler
	VillaPackageHandler         *handler.VillaPackageHandler
	VillaPackageListHandler     *handler.VillaPackageListHandler
	PricelistHandler            *handler.PricelistHandler
	FacilityHandler             *handler.FacilityHandler
	SpecificationHandler        *handler.SpecificationHandler
	SpecificationGalleryHandler *handler.SpecificationGalleryHandler
	AddonHandler                *handler.AddonHandler
	AddonListHandler            *handler.AddonListHandler
	LogoHandler                 *handler.LogoHandler
	MessageHandler              *handler.MessageHandler
	RentalOptionHandler         *handler.RentalOptionHandler
	AttractionHandler           *handler.AttractionHandler
	TransportHandler            *handler.TransportHandler
	ReasonHandler               *handler.ReasonHandler
	WhatsappTemplateHandler     *handler.WhatsappTemplateHandler
	RentalPriceHandler          *handler.RentalPriceHandler
	SeasonPeriodHandler         *handler.SeasonPeriodHandler
	BookingHandler              *handler.BookingHandler
	PaymentHandler              *handler.PaymentHandler
	EventBookingHandler         *handler.EventBookingHandler
	EventBookingRequestHandler  *handler.EventBookingRequestHandler
	VillaRuleHandler            *handler.VillaRuleHandler
	WhatsappHandler             *handler.WhatsappHandler
	VoucherHandler              *handler.VoucherHandler
	VideoGalleryHandler         *handler.VideoGalleryHandler
}

func NewApp() *App {
	setupValidator()

	r := gin.Default()
	db := database.NewDB()
	txManager := repository.NewTxManager(db)
	gateaway := payment.NewMidtransGateway()
	whatsappClient := client.NewWhatsappClient(config.Env.WhatsappBaseURL, config.Env.WhatsappAPIKey, config.Env.WhatsappSessionID)
	appScheduler := scheduler.NewScheduler()

	applicationRepo := repository.NewApplicationRepository(db)
	userRepo := repository.NewUserRepository(db)
	heroSectionRepo := repository.NewHeroSectionRepository(db)
	faqRepo := repository.NewFaqRepository(db)
	galleryRepo := repository.NewGalleryRepository(db)
	testimonyRepo := repository.NewTestimonyRepository(db)
	villaPackageListRepo := repository.NewVillaPackageListRepository(db)
	villaPackageRepo := repository.NewVillaPackageRepository(db)
	pricelistRepo := repository.NewPricelistRepository(db)
	facilityRepo := repository.NewFacilityRepository(db)
	specificationRepo := repository.NewSpecificationRepository(db)
	specificationGalleryRepo := repository.NewSpecificationGalleryRepository(db)
	addonListRepo := repository.NewAddonListRepository(db)
	addonRepo := repository.NewAddonRepository(db)
	logoRepo := repository.NewLogoRepository(db)
	messageRepo := repository.NewMessageRepository(db)
	rentalOptionRepo := repository.NewRentalOptionRepository(db)
	attractionRepo := repository.NewAttractionRepository(db)
	transportRepo := repository.NewTransportRepository(db)
	reasonRepo := repository.NewReasonRepository(db)
	whatsappTemplateRepo := repository.NewWhatsappTemplateRepository(db)
	rentalPriceRepo := repository.NewRentalPriceRepository(db)
	seasonPeriodRepo := repository.NewSeasonPeriodRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	bookingAddonRepo := repository.NewBookingAddonRepository(db)
	eventBookingRepo := repository.NewEventBookingRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	eventBookingRequestRepo := repository.NewEventBookingRequestRepository(db)
	villaRuleRepo := repository.NewVillaRuleRepository(db)
	voucherRepo := repository.NewVoucherRepository(db)
	videogalleryRepo := repository.NewVideoGalleryRepository(db)

	notifier := notification.NewNotifier(whatsappClient, applicationRepo)

	authService := service.NewAuthService(txManager, userRepo, whatsappClient)
	userService := service.NewUserService(txManager, userRepo)
	applicationService := service.NewApplicationService(txManager, applicationRepo)
	heroSectionService := service.NewHeroSectionService(txManager, heroSectionRepo)
	faqService := service.NewFaqService(txManager, faqRepo)
	galleryService := service.NewGalleryService(txManager, galleryRepo)
	testimonyService := service.NewTestimonyService(txManager, testimonyRepo)
	villaPackageListService := service.NewVillaPackageListService(txManager, villaPackageListRepo, villaPackageRepo)
	villaPackageService := service.NewVillaPackageService(txManager, villaPackageRepo, villaPackageListRepo, eventBookingRepo, eventBookingRequestRepo)
	pricelistService := service.NewPricelistService(txManager, pricelistRepo, rentalOptionRepo)
	facilityService := service.NewFacilityService(txManager, facilityRepo, logoRepo)
	specificationService := service.NewSpecificationService(txManager, specificationRepo, logoRepo)
	specificationGalleryService := service.NewSpecificationGalleryService(txManager, specificationGalleryRepo)
	addonListService := service.NewAddonListService(txManager, addonListRepo, addonRepo)
	addonService := service.NewAddonService(txManager, addonRepo, addonListRepo)
	logoService := service.NewLogoService(txManager, logoRepo, specificationRepo, facilityRepo)
	messageService := service.NewMessageService(txManager, messageRepo)
	rentalOptionService := service.NewRentalOptionService(txManager, rentalOptionRepo, pricelistRepo, rentalPriceRepo)
	attractionService := service.NewAttractionService(txManager, attractionRepo, transportRepo)
	transportService := service.NewTransportService(txManager, transportRepo, attractionRepo)
	reasonService := service.NewReasonService(txManager, reasonRepo)
	whatsappTemplateService := service.NewWhatsappTemplateService(txManager, whatsappTemplateRepo)
	rentalPriceService := service.NewRentalPriceService(txManager, rentalPriceRepo, rentalOptionRepo)
	seasonPeriodService := service.NewSeasonPeriodService(txManager, seasonPeriodRepo)
	bookingService := service.NewBookingService(
		txManager,
		bookingRepo,
		bookingAddonRepo,
		rentalOptionRepo,
		reasonRepo,
		rentalPriceRepo,
		seasonPeriodRepo,
		addonRepo,
		paymentRepo,
		voucherRepo,
		gateaway,
	)
	voucherService := service.NewVoucherService(txManager, voucherRepo, bookingRepo)
	paymentService := service.NewPaymentService(
		txManager,
		paymentRepo,
		bookingRepo,
		eventBookingRepo,
		applicationRepo,
		voucherService,
		gateaway,
		whatsappClient,
		notifier,
	)
	eventBookingService := service.NewEventBookingService(
		txManager,
		eventBookingRepo,
		villaPackageRepo,
		paymentRepo,
		gateaway,
	)
	eventBookingRequestService := service.NewEventBookingRequestService(
		txManager,
		eventBookingRequestRepo,
		villaPackageRepo,
		eventBookingRepo,
		paymentRepo,
		gateaway,
		notifier,
	)
	villaRuleService := service.NewVillaRuleService(txManager, villaRuleRepo)
	whatsappService := service.NewWhatsappService(whatsappClient)
	videoGalleryService := service.NewVideoGalleryService(txManager, videogalleryRepo)

	app := &App{
		Router:                      r,
		DB:                          db,
		Scheduler:                   appScheduler,
		AuthMiddleware:              middleware.AuthMiddleware(userRepo),
		HealthHandler:               handler.NewHealthHandler(),
		AuthHandler:                 handler.NewAuthHandler(authService),
		UserHandler:                 handler.NewUserHandler(userService),
		ApplicationHandler:          handler.NewApplicationHandler(applicationService),
		HeroSectionHandler:          handler.NewHeroSectionHandler(heroSectionService),
		FaqHandler:                  handler.NewFaqHandler(faqService),
		GalleryHandler:              handler.NewGalleryHandler(galleryService),
		TestimonyHandler:            handler.NewTestimonyHandler(testimonyService),
		VillaPackageListHandler:     handler.NewVillaPackageListHandler(villaPackageListService),
		VillaPackageHandler:         handler.NewVillaPackageHandler(villaPackageService, villaPackageListService),
		PricelistHandler:            handler.NewPricelistHandler(pricelistService),
		FacilityHandler:             handler.NewFacilityHandler(facilityService),
		SpecificationHandler:        handler.NewSpecificationHandler(specificationService),
		SpecificationGalleryHandler: handler.NewSpecificationGalleryHandler(specificationGalleryService),
		AddonListHandler:            handler.NewAddonListHandler(addonListService),
		AddonHandler:                handler.NewAddonHandler(addonService, addonListService),
		LogoHandler:                 handler.NewLogoHandler(logoService),
		MessageHandler:              handler.NewMessageHandler(messageService),
		RentalOptionHandler:         handler.NewRentalOptionHandler(rentalOptionService, rentalPriceService),
		AttractionHandler:           handler.NewAttractionHandler(attractionService, transportService),
		TransportHandler:            handler.NewTransportHandler(transportService),
		ReasonHandler:               handler.NewReasonHandler(reasonService),
		WhatsappTemplateHandler:     handler.NewWhatsappTemplateHandler(whatsappTemplateService),
		RentalPriceHandler:          handler.NewRentalPriceHandler(rentalPriceService),
		SeasonPeriodHandler:         handler.NewSeasonPeriodHandler(seasonPeriodService),
		BookingHandler:              handler.NewBookingHandler(bookingService),
		PaymentHandler:              handler.NewPaymentHandler(paymentService),
		EventBookingHandler:         handler.NewEventBookingHandler(eventBookingService),
		EventBookingRequestHandler:  handler.NewEventBookingRequestHandler(eventBookingRequestService),
		VillaRuleHandler:            handler.NewVillaRuleHandler(villaRuleService),
		WhatsappHandler:             handler.NewWhatsappHandler(whatsappService),
		VoucherHandler:              handler.NewVoucherHandler(voucherService),
		VideoGalleryHandler:         handler.NewVideoGalleryHandler(videoGalleryService),
	}

	app.Router.Use(cors.New(cors.Config{
		AllowOrigins:     config.Env.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: false,
		MaxAge:           7200,
	}))

	app.RegisterRoute()

	job.Register(appScheduler, bookingService, eventBookingService)

	return app
}

func (a *App) Run(addr string) error {
	defer a.Scheduler.StopAllTasks()
	return a.Router.Run(addr)
}

func setupValidator() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(field reflect.StructField) string {
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if name == "" || name == "-" {
				return field.Name
			}
			return name
		})
	}
}
