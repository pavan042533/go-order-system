package main

import (
	"log"
	"order-system/internal/db"
	"order-system/internal/handlers"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)
func main(){

	if err:=godotenv.Load(".env");err!=nil{
		log.Fatal("failed to load env")
	}

	db.InitDB()

	app := fiber.New()

	// Order endpoints
	app.Post("/orders", handlers.CreateOrder)
	app.Post("/orders/:id/payment", handlers.ConfirmPayment)
	app.Get("/orders/:id", handlers.GetOrder)

	app.Listen(":3000")
}
