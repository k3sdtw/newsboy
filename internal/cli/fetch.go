package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"newsboy/internal/config"
	"newsboy/internal/scraper"
	"newsboy/internal/storage"

	"github.com/spf13/cobra"
)

var fetchCmd = &cobra.Command{
	Use:   "fetch [url]",
	Short: "scrape the article from the given URL and then save it to the output dir",
	Long:  "Extract the article content from the provided URL using the scraper and save it to the specified output directory.",
	Args:  cobra.ExactArgs(1),
	RunE:  runFetch,
}

func init() {
	rootCmd.AddCommand(fetchCmd)
}

func runFetch(cmd *cobra.Command, args []string) error {
	url := args[0]

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	articleScraper := scraper.NewTrafilaturaScraper(cfg.Scraper.TimeoutSeconds)

	fmt.Println("[1/3] Fetching article...")
	article, err := articleScraper.Scrape(url)
	if err != nil {
		return fmt.Errorf("failed to scrape article: %w", err)
	}

	preview := truncateContent(article.Content, 200)

	fmt.Printf("  Title:  %s\n", article.Title)
	fmt.Printf("  Site:   %s\n", article.SiteName)
	fmt.Printf("  Length: %d characters\n", len([]rune(article.Content)))
	fmt.Printf("  Preview:\n  %s...\n\n", preview)

	if !confirmPrompt("Proceed with saving this article?") {
		fmt.Println("Cancelled.")
		return nil
	}

	fileStorage := storage.NewFileStorage(cfg.OutputDir)
	savedPath, err := fileStorage.SaveRawArticle(article.Title, article.Content)
	if err != nil {
		return fmt.Errorf("failed to save article: %w", err)
	}

	fmt.Printf("\n[2/3] Raw text saved -> %s \n", savedPath)
	fmt.Printf("[3/3] Done! Use 'newsboy rewrite' to rewrite this article.")

	return nil
}

func truncateContent(content string, maxLen int) string {
	// []rune 변환: 바이트 → 유니코드 코드포인트 단위
	runes := []rune(content)
	if len(runes) <= maxLen {
		return content
	}
	return string(runes[:maxLen])
}

func confirmPrompt(question string) bool {
	reader := bufio.NewReader(os.Stdin)

	fmt.Printf("? %s [Y/n] ", question)

	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))

	return answer == "y" || answer == "yes"
}
