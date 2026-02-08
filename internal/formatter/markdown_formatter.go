package formatter

import (
	"fmt"
	"time"
)

type MarkdownArticle struct {
	Title       string
	Content     string
	SourceURL   string
	SourceTitle string
}

func FormatMarkdown(article MarkdownArticle) string {
	brewedAt := time.Now().Format("2006-01-02 15:04:05")

	return fmt.Sprintf(`---
title: "%s"
source_url: "%s"
source_title: "%s"
brewed_at: "%s"
---

%s

---

## 원문 출처

[%s](%s)
`, article.Title, article.SourceURL, article.SourceTitle, brewedAt,
		article.Content,
		article.SourceTitle, article.SourceURL)
}
