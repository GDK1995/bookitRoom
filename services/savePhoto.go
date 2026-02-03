package services

import (
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type PhotoService interface {
	SavePhoto(file multipart.File, header *multipart.FileHeader) (string, error)
}

type photoService struct {
	direction string
}

func NewPhotoService(direction string) PhotoService {
	return &photoService{direction: direction}
}

func (photoService *photoService) SavePhoto(file multipart.File, header *multipart.FileHeader) (string, error) {
	if err := os.MkdirAll(photoService.direction, 0755); err != nil {
		return "", err
	}

	filename := uuid.New().String() + filepath.Ext(header.Filename)
	path := filepath.Join(photoService.direction, filename)

	dst, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", err
	}

	return "http://localhost:5053/uploads/" + filename, nil
}
