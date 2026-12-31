package util

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func StaticPath(imgPath string) string {
	return strings.Replace(imgPath, os.Getenv("IMAGE_PATH"), "/img", -1)
}

// ImageExtension checks that the upload is a JPEG or PNG and returns the file
// extension matching its content. The client's filename is never trusted,
// because the extension decides the Content-Type the file is later served with.
func ImageExtension(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("unable to open file: %w", err)
	}
	defer src.Close()

	buffer := make([]byte, 512)
	n, err := src.Read(buffer)
	if err != nil {
		return "", fmt.Errorf("unable to read file: %w", err)
	}

	switch contentType := http.DetectContentType(buffer[:n]); contentType {
	case "image/jpeg":
		return ".jpg", nil
	case "image/png":
		return ".png", nil
	default:
		return "", fmt.Errorf("invalid file type: %s. Only JPEG and PNG images are allowed", contentType)
	}
}

func SaveFile(file *multipart.FileHeader) (string, error) {
	ext, err := ImageExtension(file)
	if err != nil {
		return "", err
	}

	// Destination
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	p := filepath.Join(os.Getenv("IMAGE_PATH"), "tiles")
	dst, err := os.CreateTemp(p, "bingoscape-*"+ext)

	if err != nil {
		return "", err
	}
	defer dst.Close()

	// Copy
	if _, err = io.Copy(dst, src); err != nil {
		return "", err
	}
	return StaticPath(dst.Name()), nil
}

func IsDevelopment() bool {
	return os.Getenv("RUN_MODE") == "development"
}

// Name description
func IsProduction() bool {
	return os.Getenv("RUN_MODE") == "production"
}

func IsEmptyOrWhitespace(s string) bool {
	return len(strings.TrimSpace(s)) == 0
}
