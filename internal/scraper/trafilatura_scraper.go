package scraper

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/markusmobius/go-trafilatura"
	"golang.org/x/net/html"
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

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse html: %w", err)
	}

	parsedURL, err := url.Parse(articleURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	result, err := trafilatura.ExtractDocument(doc, trafilatura.Options{
		OriginalURL:    parsedURL,
		EnableFallback: true,
		IncludeImages:  true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to extract article: %w", err)
	}

	var htmlBuf bytes.Buffer
	if result.ContentNode != nil {
		html.Render(&htmlBuf, result.ContentNode)
	}

	metadata := result.Metadata

	var imageURLs []string
	if result.ContentNode != nil {
		imageURLs = extractImageURLs(result.ContentNode)
	}

	return &ScrapedArticle{
		Title:         metadata.Title,
		Author:        metadata.Author,
		SiteName:      metadata.Sitename,
		Content:       result.ContentText,
		ContentHTML:   htmlBuf.String(),
		FeaturedImage: metadata.Image,
		ImageURLs:     imageURLs,
		URL:           articleURL,
	}, nil
}

func extractImageURLs(node *html.Node) []string {
	var urls []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "img" {
			for _, attr := range n.Attr {
				if attr.Key == "src" && attr.Val != "" {
					urls = append(urls, attr.Val)
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)
	return urls
}
