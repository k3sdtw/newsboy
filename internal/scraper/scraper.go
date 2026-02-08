package scraper

type ScrapedArticle struct {
	Title         string
	Author        string
	SiteName      string
	Content       string
	ContentHTML   string
	FeaturedImage string
	ImageURLs     []string
	URL           string
}

type ArticleScraper interface {
	Scrape(url string) (*ScrapedArticle, error)
}
