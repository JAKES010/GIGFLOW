package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/template/html/v2" // ← Template engine

	"github.com/samjakes/gigflow/internal/config"
	"github.com/samjakes/gigflow/internal/handler"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// Setup Template Engine
	engine := html.New("./web/templates", ".html")

	app := fiber.New(fiber.Config{
		AppName: cfg.App.Name,
		Views:   engine, // Important: Connect template engine
	})

	// Middleware
	app.Use(logger.New())

	// Routes
	app.Get("/", handler.HomePage)
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	log.Printf("🚀 Server running on http://localhost:%s", cfg.Server.Port)
	log.Println("Visit → http://localhost:3000")

	if err := app.Listen(":" + cfg.Server.Port); err != nil {
		log.Fatal(err)
	}
}
