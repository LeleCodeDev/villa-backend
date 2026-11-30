package main

import (
	"log"

	"github.com/lelecodedev/villa-backend/internal/config"
	"github.com/lelecodedev/villa-backend/internal/database"
	"github.com/lelecodedev/villa-backend/internal/model"
)

func init() {
	config.LoadConfig()
}

func main() {
	db := database.NewDB()

	models := []any{
		&model.User{},
		&model.HeroSection{},
		&model.Specification{},
		&model.Faq{},
		&model.Gallery{},
		&model.SpecificationGallery{},
		&model.Application{},
		&model.Facility{},
		&model.Testimony{},
		&model.Message{},
		&model.Addon{},
		&model.AddonList{},
		&model.VillaPackage{},
		&model.VillaPackageList{},
		&model.Reason{},
		&model.RentalOption{},
		&model.Logo{},
		&model.Attraction{},
		&model.Pricelist{},
		&model.Transport{},
		&model.WhatsappTemplate{},
		&model.RentalPrice{},
		&model.SeasonPeriod{},
		&model.Booking{},
		&model.BookingAddon{},
		&model.EventBooking{},
		&model.Payment{},
		&model.EventBookingRequest{},
		&model.VillaRule{},
		&model.Voucher{},
		&model.VideoGallery{},
	}

	if err := db.AutoMigrate(models...); err != nil {
		log.Fatal("Migration failed:", err.Error())
	}

	log.Println("Successfully migrate all tables")
}
