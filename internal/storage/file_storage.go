package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type FileStorage struct {
	OutputDir string
}

func NewFileStorage(outputDir string) *FileStorage {
	return &FileStorage{
		OutputDir: outputDir,
	}
}

func (fs *FileStorage) SaveRawArticle(title string, content string) (string, error) {
	rawDir := filepath.Join(fs.OutputDir, "raw")

	if err := os.MkdirAll(rawDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create raw directory: %w", err)
	}

	filename := makeSlug(title, ".text")
	filePath := filepath.Join(rawDir, filename)

	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write raw article: %w", err)
	}

	return filePath, nil
}

func (fs *FileStorage) LoadRawArticle(filePath string) (string, error) {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read raw article: %w", err)
	}

	return string(bytes), nil
}

func makeSlug(title string, extension string) string {
	today := time.Now().Format("2006-01-02")

	slug := strings.ToLower(title)

	// Only allow lowercase letters, numbers, spaces and hyphens
	reg := regexp.MustCompile(`[^\p{L}0-9\s-]`)

	slug = reg.ReplaceAllString(slug, "")
	spaceReg := regexp.MustCompile(`\s+`)
	slug = spaceReg.ReplaceAllString(slug, "-")

	slug = strings.Trim(slug, "-")

	hyphenReg := regexp.MustCompile(`-{2,}`)
	slug = hyphenReg.ReplaceAllString(slug, "-")
	return fmt.Sprintf("%s-%s%s", today, slug, extension)
}
