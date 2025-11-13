package dto

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/natanaelrusli/go-image-compress/domain"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func NewErrorResponse(error string, message string, code int) *ErrorResponse {
	return &ErrorResponse{
		Error:   error,
		Message: message,
		Code:    code,
	}
}

func NewErrorResponseWithCode(error string, code int) *ErrorResponse {
	return &ErrorResponse{
		Error: error,
		Code:  code,
	}
}

func NewErrorResponseWithMessage(error string, message string) *ErrorResponse {
	return &ErrorResponse{
		Error:   error,
		Message: message,
	}
}

func SetCompressionResponseHeaders(c *fiber.Ctx, result *domain.CompressionResult) {
	c.Set("Content-Type", result.ContentType)
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", result.Filename))
	c.Set("X-Original-Size", fmt.Sprintf("%d", result.OriginalSize))
	c.Set("X-Compressed-Size", fmt.Sprintf("%d", result.CompressedSize))
	c.Set("X-Compression-Ratio", fmt.Sprintf("%.2f%%", result.CompressionRatio))
	c.Set("X-Original-Format", result.OriginalFormat)
}
