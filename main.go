package main

import (
	"log"
	"os"

	"github.com/natanaelrusli/go-image-compress/constant"
	"github.com/natanaelrusli/go-image-compress/controller"
	"github.com/natanaelrusli/go-image-compress/database"
	"github.com/natanaelrusli/go-image-compress/repository"
	"github.com/natanaelrusli/go-image-compress/service"
	"github.com/natanaelrusli/go-image-compress/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	db, err := database.InitTursoDB()
	if err != nil {
		log.Fatalf("Failed to initialize DB: %v", err)
	}
	defer db.Close()

	// Initialize dependencies (Dependency Injection)
	imageRepository := repository.NewImageRepository(db)
	imageProcessor := service.NewImageProcessorRepository(imageRepository)
	compressUseCase := usecase.NewCompressUseCase(imageProcessor)
	compressController := controller.NewCompressController(compressUseCase)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		BodyLimit: 50 * 1024 * 1024, // 50MB max file size
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New())

	// Routes
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Image Compression API",
			"endpoints": fiber.Map{
				"POST /compress": "Upload and compress an image",
				"GET /health":    "Health check",
			},
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	app.Post("/compress", compressController.Compress)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		// fallback to default port
		port = constant.ServerPort
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
