package cli

import (
	"github.com/spf13/cobra"
)

var version = "0.1.0"
var rootCmd = &cobra.Command{
	Use:   "newsboy",
	Short: "개발자를 위한 기술 콘텐츠 리라이터",
	Long:  "테크 블로그 아티클을 AI가 Long Black 스타일로 재작성하는 CLI 도구",
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "버전 출력",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Println("newsboy version", version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

func Execute() error {
	return rootCmd.Execute()
}
