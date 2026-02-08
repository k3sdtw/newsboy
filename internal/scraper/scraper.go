package scraper

type ScrapedArticle struct {
	Title    string
	Author   string
	SiteName string
	Content  string
	URL      string
}

type ArticleScraper interface {
	Scrape(url string) (*ScrapedArticle, error)
}
