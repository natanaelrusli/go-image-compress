package controller

import (
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/natanaelrusli/go-image-compress/usecase"
)

// CompressController handles HTTP requests for image compression
type CompressController struct {
	compressUseCase *usecase.CompressUseCase
}

// NewCompressController creates a new CompressController instance
func NewCompressController(compressUseCase *usecase.CompressUseCase) *CompressController {
	return &CompressController{
		compressUseCase: compressUseCase,
	}
}

// Compress handles the POST /compress endpoint
func (ctrl *CompressController) Compress(c *fiber.Ctx) error {
	// Parse multipart form
	file, err := c.FormFile("image")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "No image file provided",
		})
	}

	// Parse compression options
	qualityStr := c.FormValue("quality", "85")
	maxWidthStr := c.FormValue("maxWidth", "0")
	maxHeightStr := c.FormValue("maxHeight", "0")
	outputFormat := c.FormValue("format", "jpeg")

	// Parse quality
	quality, err := strconv.Atoi(qualityStr)
	if err != nil {
		quality = 85
	}

	// Parse dimensions
	var maxWidth, maxHeight uint
	fmt.Sscanf(maxWidthStr, "%d", &maxWidth)
	fmt.Sscanf(maxHeightStr, "%d", &maxHeight)

	// Open uploaded file
	src, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to open uploaded file",
		})
	}
	defer src.Close()

	// Execute use case
	req := usecase.CompressRequest{
		File:      src,
		Filename:  file.Filename,
		Size:      file.Size,
		Quality:   quality,
		MaxWidth:  maxWidth,
		MaxHeight: maxHeight,
		Format:    outputFormat,
	}

	result, err := ctrl.compressUseCase.Execute(req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Set response headers
	c.Set("Content-Type", result.ContentType)
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", result.Filename))
	c.Set("X-Original-Size", fmt.Sprintf("%d", result.OriginalSize))
	c.Set("X-Compressed-Size", fmt.Sprintf("%d", result.CompressedSize))
	c.Set("X-Compression-Ratio", fmt.Sprintf("%.2f%%", result.CompressionRatio))
	c.Set("X-Original-Format", result.OriginalFormat)

	return c.Send(result.ImageData)
}
