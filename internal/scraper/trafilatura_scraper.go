package scraper

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/markusmobius/go-trafilatura"
)

type TrafilaturaScraper struct {
	TimeoutSeconds int
}

func NewTrafilaturaScraper(timeoutSeconds int) *TrafilaturaScraper {
	return &TrafilaturaScraper{
		TimeoutSeconds: timeoutSeconds,
	}
}

func (t *TrafilaturaScraper) Scrape(articleURL string) (*ScrapedArticle, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(t.TimeoutSeconds)*time.Second,
	)

	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, articleURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch url: %w", err)
	}

	defer resp.Body.Close()

	parsedURL, err := url.Parse(articleURL)
	result, err := trafilatura.Extract(resp.Body, trafilatura.Options{
		OriginalURL:    parsedURL,
		EnableFallback: true,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to extract article: %w", err)
	}

	metadata := result.Metadata

	return &ScrapedArticle{
		Title:    metadata.Title,
		Author:   metadata.Author,
		SiteName: metadata.Sitename,
		Content:  result.ContentText,
		URL:      articleURL,
	}, nil
}
