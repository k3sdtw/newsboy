package rewriter

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/ollama/ollama/api"
)

type OllamaRewriter struct {
	client *api.Client
	model  string
}

func NewOllamaRewriter(host string, model string) (*OllamaRewriter, error) {
	parsedURL, err := url.Parse(host)
	if err != nil {
		return nil, fmt.Errorf("failed to parse ollama host: %w", err)
	}

	client := api.NewClient(parsedURL, http.DefaultClient)

	return &OllamaRewriter{
		client: client,
		model:  model,
	}, nil
}

func (o *OllamaRewriter) Rewrite(title string, content string, imageURLs []string) (*RewrittenArticle, error) {
	userPrompt := BuildRewritePrompt(title, content, imageURLs)

	req := &api.ChatRequest{
		Model: o.model,
		Messages: []api.Message{
			{
				Role:    "system",
				Content: systemPrompt,
			},
			{
				Role:    "user",
				Content: userPrompt,
			},
		},
	}

	var responseBuilder strings.Builder

	err := o.client.Chat(context.Background(), req, func(response api.ChatResponse) error {
		responseBuilder.WriteString(response.Message.Content)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to call ollama: %w", err)
	}

	fullResponse := responseBuilder.String()

	rewrittenTitle := extractMarkdownTitle(fullResponse)

	return &RewrittenArticle{
		Title:       rewrittenTitle,
		Content:     fullResponse,
		SourceURL:   "", // 호출자가 나중에 설정
		SourceTitle: title,
	}, nil
}

func extractMarkdownTitle(markdown string) string {
	for part := range strings.SplitSeq(markdown, "\n") {
		trimmed := strings.TrimSpace(part)
		if title, found := strings.CutPrefix(trimmed, "# "); found {
			return title
		}
	}

	return "Untitled"
}
