package service

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"path/filepath"
	"strings"

	"github.com/natanaelrusli/go-image-compress/domain"
	"github.com/natanaelrusli/go-image-compress/dto"
	"github.com/natanaelrusli/go-image-compress/repository"
	"github.com/nfnt/resize"
)

// ImageProcessorRepository implements domain.ImageProcessor interface
type ImageProcessorService struct {
	imageRepository *repository.ImageRepository
}

// NewImageProcessorRepository creates a new ImageProcessorRepository instance
func NewImageProcessorRepository(imageRepository *repository.ImageRepository) *ImageProcessorService {
	return &ImageProcessorService{
		imageRepository: imageRepository,
	}
}

// DecodeImage decodes image data into ImageData
func (r *ImageProcessorService) DecodeImage(data []byte) (*domain.ImageData, error) {
	reader := bytes.NewReader(data)
	img, format, err := image.Decode(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return &domain.ImageData{
		Image:  img,
		Format: format,
	}, nil
}

// ResizeImage resizes an image to the specified dimensions
func (r *ImageProcessorService) ResizeImage(imgData *domain.ImageData, width, height uint) (*domain.ImageData, error) {
	if width == 0 && height == 0 {
		return imgData, nil
	}

	resizedImg := resize.Resize(width, height, imgData.Image, resize.Lanczos3)

	return &domain.ImageData{
		Image:  resizedImg,
		Format: imgData.Format,
	}, nil
}

// EncodeImage encodes an image according to the specified options
func (r *ImageProcessorService) EncodeImage(imgData *domain.ImageData, options domain.CompressionOptions) ([]byte, string, error) {
	var buf bytes.Buffer
	var contentType string

	switch options.Format {
	case "png":
		encoder := png.Encoder{CompressionLevel: png.BestCompression}
		if err := encoder.Encode(&buf, imgData.Image); err != nil {
			return nil, "", fmt.Errorf("failed to encode PNG: %w", err)
		}
		contentType = "image/png"

	case "jpeg", "jpg":
		if err := jpeg.Encode(&buf, imgData.Image, &jpeg.Options{Quality: options.Quality}); err != nil {
			return nil, "", fmt.Errorf("failed to encode JPEG: %w", err)
		}
		contentType = "image/jpeg"

	default:
		return nil, "", fmt.Errorf("unsupported output format: %s (use jpeg or png)", options.Format)
	}

	return buf.Bytes(), contentType, nil
}

// Execute performs the image compression and resizing
func (r *ImageProcessorService) Execute(req dto.CompressRequest) (*domain.CompressionResult, error) {
	// Read file data
	fileData, err := io.ReadAll(req.File)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Decode image
	imgData, err := r.DecodeImage(fileData)
	if err != nil {
		return nil, fmt.Errorf("invalid image file or unsupported format: %w", err)
	}

	// Resize if dimensions specified
	if req.MaxWidth > 0 || req.MaxHeight > 0 {
		imgData, err = r.ResizeImage(imgData, req.MaxWidth, req.MaxHeight)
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
	encodedData, contentType, err := r.EncodeImage(imgData, options)
	if err != nil {
		return nil, fmt.Errorf("failed to encode image: %w", err)
	}

	// Generate filename
	filename := r.generateFilename(req.Filename, req.Format)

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
func (r *ImageProcessorService) generateFilename(originalFilename, outputFormat string) string {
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

func (r *ImageProcessorService) SaveImage(imgData *domain.ImageData) error {
	return r.imageRepository.SaveImage(imgData)
}
