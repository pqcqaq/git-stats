package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"git-stats/internal/analyzer"
	"git-stats/internal/utils"
)

var commitsCmd = &cobra.Command{
	Use:   "commits",
	Short: "提交统计",
	Long:  "显示提交历史统计信息",
}

var dailyCmd = &cobra.Command{
	Use:   "daily",
	Short: "每日提交统计",
	Run:   runDailyStats,
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "列出提交",
	Run:   runListCommits,
}

var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "仓库概要",
	Run:   runSummary,
}

func init() {
	commitsCmd.AddCommand(dailyCmd)
	commitsCmd.AddCommand(listCmd)
	commitsCmd.AddCommand(summaryCmd)
	rootCmd.AddCommand(commitsCmd)
}

func runDailyStats(cmd *cobra.Command, args []string) {
	a, err := analyzer.NewAnalyzer(repoPath, getFilterOptions())
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	daily, err := a.GetDailyStats()
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	if outputJSON {
		data, _ := json.MarshalIndent(daily, "", "  ")
		fmt.Println(string(data))
		return
	}

	utils.PrintTitle("每日提交统计")

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"日期", "提交数", "添加行", "删除行", "活跃作者数"})
	table.SetBorder(true)

	// 限制显示最近 30 天
	limit := 30
	if len(daily) < limit {
		limit = len(daily)
	}

	for i := 0; i < limit; i++ {
		d := daily[i]
		table.Append([]string{
			d.Date,
			fmt.Sprintf("%d", d.Commits),
			utils.FormatNumber(d.Additions),
			utils.FormatNumber(d.Deletions),
			fmt.Sprintf("%d", len(d.Authors)),
		})
	}

	table.Render()

	if len(daily) > 30 {
		fmt.Printf("\n(仅显示最近 30 天，共 %d 天有提交)\n", len(daily))
	}
}

func runListCommits(cmd *cobra.Command, args []string) {
	a, err := analyzer.NewAnalyzer(repoPath, getFilterOptions())
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	commits, err := a.GetAllCommits()
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	if outputJSON {
		var list []map[string]interface{}
		for _, c := range commits {
			list = append(list, map[string]interface{}{
				"hash":    c.Hash.String()[:8],
				"author":  c.Author.Name,
				"email":   c.Author.Email,
				"date":    c.Author.When.Format("2006-01-02 15:04:05"),
				"message": c.Message,
			})
		}
		data, _ := json.MarshalIndent(list, "", "  ")
		fmt.Println(string(data))
		return
	}

	utils.PrintTitle("提交列表")

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Hash", "作者", "日期", "消息"})
	table.SetBorder(true)
	table.SetColWidth(60)

	// 限制显示
	limit := 50
	if len(commits) < limit {
		limit = len(commits)
	}

	for i := 0; i < limit; i++ {
		c := commits[i]
		msg := c.Message
		if len(msg) > 50 {
			msg = msg[:47] + "..."
		}
		// 只取第一行
		for j, ch := range msg {
			if ch == '\n' {
				msg = msg[:j]
				break
			}
		}

		table.Append([]string{
			c.Hash.String()[:8],
			c.Author.Name,
			c.Author.When.Format("2006-01-02 15:04"),
			msg,
		})
	}

	table.Render()

	if len(commits) > 50 {
		fmt.Printf("\n(仅显示最近 50 条，共 %d 条提交)\n", len(commits))
	}
}

func runSummary(cmd *cobra.Command, args []string) {
	a, err := analyzer.NewAnalyzer(repoPath, getFilterOptions())
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	summary, err := a.GetSummary()
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	if outputJSON {
		data, _ := json.MarshalIndent(summary, "", "  ")
		fmt.Println(string(data))
		return
	}

	utils.PrintTitle("仓库概要")

	fmt.Println()
	fmt.Printf("  📊 总提交数:     %s\n", utils.FormatNumber(summary["total_commits"].(int)))
	fmt.Printf("  👥 总作者数:     %d\n", summary["total_authors"].(int))
	fmt.Printf("  ➕ 总添加行:     %s\n", utils.FormatNumber(summary["total_additions"].(int)))
	fmt.Printf("  ➖ 总删除行:     %s\n", utils.FormatNumber(summary["total_deletions"].(int)))
	fmt.Printf("  🌿 分支数:       %d\n", summary["branches"].(int))
	fmt.Printf("  🏷️  标签数:       %d\n", summary["tags"].(int))
	fmt.Printf("  📅 活跃天数:     %d 天\n", summary["active_days"].(int))
	fmt.Printf("  📈 平均提交/天:  %.2f\n", summary["commits_per_day"].(float64))
	fmt.Println()

	if first, ok := summary["first_commit"].(time.Time); ok {
		fmt.Printf("  🕐 首次提交:     %s\n", first.Format("2006-01-02 15:04:05"))
	}
	if last, ok := summary["last_commit"].(time.Time); ok {
		fmt.Printf("  🕐 最近提交:     %s\n", last.Format("2006-01-02 15:04:05"))
	}
	fmt.Println()
}
