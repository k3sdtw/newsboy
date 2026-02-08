package storage

import (
	"encoding/json"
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

type ArticleMetadata struct {
	Title         string   `json:"title"`
	Author        string   `json:"author"`
	SiteName      string   `json:"site_name"`
	FeaturedImage string   `json:"featured_image"`
	ImageURLs     []string `json:"image_urls"`
	SourceURL     string   `json:"source_url"`
	ScrapedAt     string   `json:"scraped_at"`
}

func NewFileStorage(outputDir string) *FileStorage {
	return &FileStorage{
		OutputDir: outputDir,
	}
}

func (fs *FileStorage) SaveRawArticle(title string, contentHTML string, metadata ArticleMetadata) (string, error) {
	rawDir := filepath.Join(fs.OutputDir, "raw")

	if err := os.MkdirAll(rawDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create raw directory: %w", err)
	}

	slug := makeSlug(title, "")

	htmlPath := filepath.Join(rawDir, slug+".html")
	if err := os.WriteFile(htmlPath, []byte(contentHTML), 0644); err != nil {
		return "", fmt.Errorf("failed to write HTML article: %w", err)
	}

	metaPath := filepath.Join(rawDir, slug+".meta.json")
	metaJSON, err := json.MarshalIndent(metadata, "", " ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal metadata: %w", err)
	}

	if err := os.WriteFile(metaPath, metaJSON, 0644); err != nil {
		return "", fmt.Errorf("failed to write metadata: %w", err)
	}

	return htmlPath, nil
}

func (fs *FileStorage) LoadRawArticle(htmlPath string) (string, ArticleMetadata, error) {
	htmlBytes, err := os.ReadFile(htmlPath)
	if err != nil {
		return "", ArticleMetadata{}, fmt.Errorf("failed to read HTML article: %w", err)
	}

	metaPath := strings.TrimSuffix(htmlPath, ".html") + ".meta.json"
	metaBytes, err := os.ReadFile(metaPath)
	if err != nil {
		return "", ArticleMetadata{}, fmt.Errorf("failed to read metadata: %w", err)
	}

	var metadata ArticleMetadata
	if err := json.Unmarshal(metaBytes, &metadata); err != nil {
		return "", ArticleMetadata{}, fmt.Errorf("failed to parse metadata: %w", err)
	}

	return string(htmlBytes), metadata, nil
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
