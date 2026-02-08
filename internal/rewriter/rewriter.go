package rewriter

type RewrittenArticle struct {
	Title       string
	Content     string
	SourceURL   string
	SourceTitle string
}

type ArticleRewriter interface {
	Rewrite(title string, content string, imageURLs []string) (*RewrittenArticle, error)
}
