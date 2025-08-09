package main

import (
	"dropbox/database"
	"dropbox/services"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
)

func main() {
	defer database.Shutdown()
	go services.ResetLogs()
	app := fiber.New(fiber.Config{
		BodyLimit: 10 * 1024 * 1024,
	})

	app.Use(services.RateLimiter)

	app.Get("/", services.Welcome)

	app.Post("/register", services.Signup)
	app.Post("/login", services.Login)
	app.Get("/logout", services.TokenCheck, services.Logout)

	app.Post("/upload", services.TokenCheck, services.UploadFile)
	app.Get("/download", services.DownloadFile)

	log.Fatal(app.Listen(":" + os.Getenv("PORT")))
}
