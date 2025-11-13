package service

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"

	"github.com/natanaelrusli/go-image-compress/domain"
	"github.com/natanaelrusli/go-image-compress/repository"
	"github.com/nfnt/resize"
)

// ImageProcessorRepository implements domain.ImageProcessor interface
type ImageProcessorRepository struct {
	imageRepository *repository.ImageRepository
}

// NewImageProcessorRepository creates a new ImageProcessorRepository instance
func NewImageProcessorRepository(imageRepository *repository.ImageRepository) *ImageProcessorRepository {
	return &ImageProcessorRepository{
		imageRepository: imageRepository,
	}
}

// DecodeImage decodes image data into ImageData
func (r *ImageProcessorRepository) DecodeImage(data []byte) (*domain.ImageData, error) {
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
func (r *ImageProcessorRepository) ResizeImage(imgData *domain.ImageData, width, height uint) (*domain.ImageData, error) {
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
func (r *ImageProcessorRepository) EncodeImage(imgData *domain.ImageData, options domain.CompressionOptions) ([]byte, string, error) {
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

func (r *ImageProcessorRepository) SaveImage(imgData *domain.ImageData) error {
	return r.imageRepository.SaveImage(imgData)
}
