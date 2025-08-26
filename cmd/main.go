package main

import (
	"log"

	"gitgub.com/Alksndr9/GO-CalculatorApp/config"
	"gitgub.com/Alksndr9/GO-CalculatorApp/internal/controller"
	"gitgub.com/Alksndr9/GO-CalculatorApp/internal/db"
	"gitgub.com/Alksndr9/GO-CalculatorApp/internal/repository"
	"gitgub.com/Alksndr9/GO-CalculatorApp/internal/service"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		log.Fatal(err)
	}

	db, err := db.InitDB(cfg)
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewCalculationRepository(db)
	service := service.NewCalculationService(repo)
	controller := controller.NewCalculationController(service)

	e := echo.New()

	e.Use(middleware.CORS())
	e.Use(middleware.Logger())

	e.GET("/calculations", controller.GetCalculations)
	e.POST("/calculations", controller.PostCalculations)
	e.PATCH("/calculations/:id", controller.PatchCalculations)
	e.DELETE("/calculations/:id", controller.DeleteCalculations)

	e.Start(cfg.HTTPAddress)
}
