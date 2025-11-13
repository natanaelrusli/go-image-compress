package usecase

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/natanaelrusli/go-image-compress/domain"
)

// CompressUseCase handles the business logic for image compression
type CompressUseCase struct {
	imageProcessor domain.ImageProcessor
}

// NewCompressUseCase creates a new CompressUseCase instance
func NewCompressUseCase(imageProcessor domain.ImageProcessor) *CompressUseCase {
	return &CompressUseCase{
		imageProcessor: imageProcessor,
	}
}

// CompressRequest represents the input for compression
type CompressRequest struct {
	File      io.Reader
	Filename  string
	Size      int64
	Quality   int
	MaxWidth  uint
	MaxHeight uint
	Format    string
}

func (uc *CompressUseCase) SaveImage(imgData *domain.ImageData) error {
	return uc.imageProcessor.SaveImage(imgData)
}

// Execute performs the image compression
func (uc *CompressUseCase) Execute(req CompressRequest) (*domain.CompressionResult, error) {
	// Read file data
	fileData, err := io.ReadAll(req.File)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Decode image
	imgData, err := uc.imageProcessor.DecodeImage(fileData)
	if err != nil {
		return nil, fmt.Errorf("invalid image file or unsupported format: %w", err)
	}

	// Resize if dimensions specified
	if req.MaxWidth > 0 || req.MaxHeight > 0 {
		imgData, err = uc.imageProcessor.ResizeImage(imgData, req.MaxWidth, req.MaxHeight)
		if err != nil {
			return nil, fmt.Errorf("failed to resize image: %w", err)
		}
	}

	// Validate and set quality
	quality := req.Quality
	if quality < 1 || quality > 100 {
		quality = 85
	}

	// Prepare compression options
	options := domain.CompressionOptions{
		Quality:     quality,
		MaxWidth:    req.MaxWidth,
		MaxHeight:   req.MaxHeight,
		Format:      req.Format,
		InputFormat: imgData.Format,
	}

	// Encode image
	encodedData, contentType, err := uc.imageProcessor.EncodeImage(imgData, options)
	if err != nil {
		return nil, fmt.Errorf("failed to encode image: %w", err)
	}

	// Generate filename
	filename := uc.generateFilename(req.Filename, req.Format)

	// Calculate compression metrics
	compressedSize := int64(len(encodedData))
	compressionRatio := float64(compressedSize) / float64(req.Size) * 100

	return &domain.CompressionResult{
		ImageData:        encodedData,
		ContentType:      contentType,
		Filename:         filename,
		OriginalSize:     req.Size,
		CompressedSize:   compressedSize,
		CompressionRatio: compressionRatio,
		OriginalFormat:   imgData.Format,
	}, nil
}

// generateFilename creates a filename for the compressed image
func (uc *CompressUseCase) generateFilename(originalFilename, outputFormat string) string {
	baseName := strings.TrimSuffix(originalFilename, filepath.Ext(originalFilename))
	if baseName == "" {
		baseName = "image"
	}

	// Normalize extension (jpeg -> jpg for better compatibility)
	fileExt := outputFormat
	if outputFormat == "jpeg" {
		fileExt = "jpg"
	}

	return fmt.Sprintf("compressed_%s.%s", baseName, fileExt)
}
