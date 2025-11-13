package repository

import (
	"database/sql"

	"github.com/natanaelrusli/go-image-compress/domain"
)

func NewImageRepository(db *sql.DB) *ImageRepository {
	return &ImageRepository{db: db}
}

type ImageRepository struct {
	db *sql.DB
}

func (r *ImageRepository) SaveImage(imgData *domain.ImageData) error {
	return nil
}
