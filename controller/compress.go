package controller

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/natanaelrusli/go-image-compress/domain"
	"github.com/natanaelrusli/go-image-compress/dto"
	"github.com/natanaelrusli/go-image-compress/errors"
	"github.com/natanaelrusli/go-image-compress/service"
)

// CompressController handles HTTP requests for image compression
type CompressController struct {
	imageProcessorService *service.ImageProcessorService
}

// NewCompressController creates a new CompressController instance
func NewCompressController(imageProcessorService *service.ImageProcessorService) *CompressController {
	return &CompressController{
		imageProcessorService: imageProcessorService,
	}
}

// Compress handles the POST /compress endpoint
func (ctrl *CompressController) Compress(c *fiber.Ctx) error {
	file, err := c.FormFile("image")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.NewErrorResponse(errors.BadRequest, "No image file provided", fiber.StatusBadRequest),
		)
	}

	// Parse compression options with default values
	qualityStr := c.FormValue("quality", "85")
	maxWidthStr := c.FormValue("maxWidth", "0")
	maxHeightStr := c.FormValue("maxHeight", "0")
	outputFormat := c.FormValue("format", "png")

	// Parse quality
	quality, err := strconv.Atoi(qualityStr)
	if err != nil {
		quality = 85
	}

	// Parse dimensions
	var maxWidth, maxHeight uint
	maxWidth64, err := strconv.ParseUint(maxWidthStr, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.NewErrorResponse(errors.BadRequest, "Invalid maxWidth", fiber.StatusBadRequest),
		)
	}
	maxWidth = uint(maxWidth64)

	maxHeight64, err := strconv.ParseUint(maxHeightStr, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.NewErrorResponse(errors.BadRequest, "Invalid maxHeight", fiber.StatusBadRequest),
		)
	}
	maxHeight = uint(maxHeight64)

	// Open uploaded file
	src, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(
			dto.NewErrorResponse(errors.InternalServerError, "Failed to open file", fiber.StatusInternalServerError),
		)
	}
	defer src.Close()

	req := dto.CompressRequest{
		File:      src,
		Filename:  file.Filename,
		Size:      file.Size,
		Quality:   quality,
		MaxWidth:  maxWidth,
		MaxHeight: maxHeight,
		Format:    outputFormat,
	}

	result, err := ctrl.imageProcessorService.Execute(req)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			dto.NewErrorResponse(errors.BadRequest, err.Error(), fiber.StatusBadRequest),
		)
	}

	// Decode the encoded image bytes back to image.Image for saving
	reader := bytes.NewReader(result.ImageData)
	var decodedImg image.Image
	var format string
	switch result.ContentType {
	case "image/png":
		decodedImg, err = png.Decode(reader)
		format = "png"
	case "image/jpeg":
		decodedImg, err = jpeg.Decode(reader)
		format = "jpeg"
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(
			dto.NewErrorResponse(errors.InternalServerError, "Unsupported image format for saving", fiber.StatusInternalServerError),
		)
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(
			dto.NewErrorResponse(errors.InternalServerError, "Failed to decode image for saving", fiber.StatusInternalServerError),
		)
	}

	err = ctrl.imageProcessorService.SaveImage(&domain.ImageData{
		Image:    decodedImg,
		Format:   format,
		FileName: result.Filename,
	})

	// Set response headers
	dto.SetCompressionResponseHeaders(c, result)

	return c.Send(result.ImageData)
}
