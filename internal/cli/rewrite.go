package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"newsboy/internal/config"
	"newsboy/internal/formatter"
	"newsboy/internal/rewriter"
	"newsboy/internal/storage"
)

// rewriteCmd는 저장된 원문 파일을 AI로 재작성하는 커맨드다.
// 사용법: newsboy rewrite output/raw/2025-12-15-some-article.txt
var rewriteCmd = &cobra.Command{
	Use:   "rewrite [file]",
	Short: "저장된 원문을 AI로 재작성",
	Long:  "output/raw/에 저장된 원문 텍스트 파일을 AI가 Long Black 스타일로 재작성하여 마크다운으로 저장한다.",
	Args:  cobra.ExactArgs(1),
	RunE:  runRewrite,
}

func init() {
	rootCmd.AddCommand(rewriteCmd)
}

func runRewrite(cmd *cobra.Command, args []string) error {
	filePath := args[0]

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fileStorage := storage.NewFileStorage(cfg.OutputDir)
	rawContent, err := fileStorage.LoadRawArticle(filePath)
	if err != nil {
		return fmt.Errorf("failed to load raw article: %w", err)
	}

	baseName := filepath.Base(filePath)
	titleFromFile := strings.TrimSuffix(baseName, filepath.Ext(baseName))

	fmt.Printf("[1/4] Loaded raw article: %s\n", baseName)
	fmt.Printf("  Length: %d characters\n\n", len([]rune(rawContent)))

	var articleRewriter rewriter.ArticleRewriter

	ollamaRewriter, err := rewriter.NewOllamaRewriter(
		cfg.Provider.OllamaHost,
		cfg.Provider.Model,
	)
	if err != nil {
		return fmt.Errorf("failed to create ollama rewriter: %w", err)
	}
	articleRewriter = ollamaRewriter

	fmt.Printf("[2/4] Rewriting in Long Black style...\n")
	fmt.Printf("  Provider: %s | Model: %s\n\n", cfg.Provider.Name, cfg.Provider.Model)

	rewritten, err := articleRewriter.Rewrite(titleFromFile, rawContent)
	if err != nil {
		return fmt.Errorf("failed to rewrite article: %w", err)
	}

	preview := truncateContent(rewritten.Content, 300)
	fmt.Printf("  Preview:\n  %s...\n\n", preview)

	if !confirmPrompt("Save this rewritten article?") {
		fmt.Println("Cancelled.")
		return nil
	}

	markdownContent := formatter.FormatMarkdown(formatter.MarkdownArticle{
		Title:       rewritten.Title,
		Content:     rewritten.Content,
		SourceURL:   rewritten.SourceURL,
		SourceTitle: rewritten.SourceTitle,
	})

	mdFilename := strings.TrimSuffix(baseName, filepath.Ext(baseName)) + ".md"

	mdPath := filepath.Join(cfg.OutputDir, mdFilename)

	if err := writeFile(mdPath, markdownContent); err != nil {
		return fmt.Errorf("failed to save markdown: %w", err)
	}

	fmt.Printf("\n[3/4] Saved → %s\n", mdPath)
	fmt.Println("[4/4] Done!")

	return nil
}

func writeFile(path string, content string) error {
	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	return os.WriteFile(path, []byte(content), 0644)
}
