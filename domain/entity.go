package domain

import "image"

// CompressionOptions represents the options for image compression
type CompressionOptions struct {
	Quality     int    // 1-100 for JPEG
	MaxWidth    uint   // Max width in pixels (0 = no resize)
	MaxHeight   uint   // Max height in pixels (0 = no resize)
	Format      string // Output format: jpeg, png
	InputFormat string // Original image format
}

// CompressionResult represents the result of image compression
type CompressionResult struct {
	ImageData        []byte
	ContentType      string
	Filename         string
	OriginalSize     int64
	CompressedSize   int64
	CompressionRatio float64
	OriginalFormat   string
}

// ImageData represents decoded image data
type ImageData struct {
	Image    image.Image
	Format   string
	FileName string
}
