package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/baisiyi/bilinote/internal/infrastructure/bilibili"
	"github.com/baisiyi/bilinote/internal/infrastructure/openai"
	"github.com/baisiyi/bilinote/internal/service"

	"github.com/briandowns/spinner"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

var (
	bvID       string
	outputFile string
)

func main() {
	// 加载配置
	_ = godotenv.Load("config.env")

	// 构建 CLI
	rootCmd := &cobra.Command{
		Use:   "bilinote",
		Short: "Bilibili Video Note Generator (MVP)",
		Run:   run,
	}

	rootCmd.Flags().StringVarP(&bvID, "bv", "b", "", "Bilibili BV ID (Required)")
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output filename")
	_ = rootCmd.MarkFlagRequired("bv")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) {

	// 启动 Loading 动画
	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Suffix = " 正在连接 Bilibili 神经中枢..."
	s.Color("cyan")
	s.Start()

	defer s.Stop()

	apiKey := os.Getenv("LLM_API_KEY")
	if apiKey == "" {
		fmt.Println("❌ Error: LLM_API_KEY is not set in .env")
		os.Exit(1)
	}
	aiSummarizer := NewLoadingSummarizer(openai.NewOpenAISummarizer(
		apiKey,
		os.Getenv("LLM_BASE_URL"),
		os.Getenv("LLM_MODEL"),
	), s)
	biliFetcher := NewLoadingFetcher(bilibili.NewBiliFetcher(), s)
	noteService := service.NewNoteService(biliFetcher, aiSummarizer)

	// 调用服务
	note, err := noteService.GenerateNote(bvID)
	if err != nil {
		fmt.Printf("\n❌ 任务失败: %v\n", err)
		return
	}

	s.Stop()

	if outputFile == "" {
		safeTitle := strings.ReplaceAll(note.Title, "/", "_")
		safeTitle = strings.ReplaceAll(safeTitle, " ", "_")
		outputFile = fmt.Sprintf("Note_%s.md", safeTitle)
	}
	if filepath.Ext(outputFile) != ".md" {
		outputFile += ".md"
	}

	// 写入文件
	err = os.WriteFile(outputFile, []byte(note.Content), 0644)
	if err != nil {
		fmt.Printf("❌ 写入文件失败: %v\n", err)
		return
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Printf("✅ 笔记生成成功！\n")
	fmt.Printf("📄 标题: %s\n", note.Title)
	fmt.Printf("💾 路径: %s\n", outputFile)
	fmt.Println(strings.Repeat("=", 60))
}
