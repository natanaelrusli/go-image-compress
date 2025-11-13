package dto

import "io"

type CompressRequest struct {
	File      io.Reader
	Filename  string
	Size      int64
	Quality   int    `form:"quality"`   // 1-100 for JPEG
	MaxWidth  uint   `form:"maxWidth"`  // Max width in pixels (0 = no resize)
	MaxHeight uint   `form:"maxHeight"` // Max height in pixels (0 = no resize)
	Format    string `form:"format"`    // Output format: jpeg, png, webp
}
