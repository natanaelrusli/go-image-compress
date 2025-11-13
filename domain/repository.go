package domain

// ImageProcessor defines the interface for image processing operations
type ImageProcessor interface {
	DecodeImage(data []byte) (*ImageData, error)
	ResizeImage(img *ImageData, width, height uint) (*ImageData, error)
	EncodeImage(img *ImageData, options CompressionOptions) ([]byte, string, error)
	SaveImage(img *ImageData) error
}
