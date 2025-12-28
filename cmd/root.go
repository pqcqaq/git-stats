package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"git-stats/internal/models"
)

var (
	repoPath    string
	since       string
	until       string
	authors     []string
	includeGlob []string
	excludeGlob []string
	maxCommits  int
	outputJSON  bool
)

var rootCmd = &cobra.Command{
	Use:   "git-stats",
	Short: "Git 仓库统计工具",
	Long: `Git 仓库统计工具 - 一个强大的 Git 仓库分析器

功能包括：
  - 作者统计与分析
  - 提交历史统计
  - 文件变更追踪
  - 活跃度分析
  - 热点文件识别`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&repoPath, "repo", "r", ".", "仓库路径")
	rootCmd.PersistentFlags().StringVar(&since, "since", "", "开始日期 (YYYY-MM-DD)")
	rootCmd.PersistentFlags().StringVar(&until, "until", "", "结束日期 (YYYY-MM-DD)")
	rootCmd.PersistentFlags().StringSliceVarP(&authors, "author", "a", nil, "过滤作者 (可多次指定)")
	rootCmd.PersistentFlags().StringSliceVarP(&includeGlob, "include", "i", nil, "包含文件模式 (如: *.go)")
	rootCmd.PersistentFlags().StringSliceVarP(&excludeGlob, "exclude", "e", nil, "排除文件模式 (如: vendor/*)")
	rootCmd.PersistentFlags().IntVarP(&maxCommits, "max", "m", 0, "最大提交数 (0=无限)")
	rootCmd.PersistentFlags().BoolVar(&outputJSON, "json", false, "JSON 格式输出")
}

// getFilterOptions 获取过滤选项
func getFilterOptions() models.FilterOptions {
	opts := models.FilterOptions{
		Authors:     authors,
		IncludeGlob: includeGlob,
		ExcludeGlob: excludeGlob,
		MaxCommits:  maxCommits,
	}

	if since != "" {
		t, err := time.Parse("2006-01-02", since)
		if err == nil {
			opts.Since = t
		}
	}

	if until != "" {
		t, err := time.Parse("2006-01-02", until)
		if err == nil {
			opts.Until = t.Add(24*time.Hour - time.Second) // 包含当天
		}
	}

	return opts
}
