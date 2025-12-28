package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"git-stats/internal/analyzer"
	"git-stats/internal/utils"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "综合统计",
	Long:  "显示仓库的综合统计信息",
	Run:   runStats,
}

var branchesCmd = &cobra.Command{
	Use:   "branches",
	Short: "分支列表",
	Run:   runBranches,
}

var tagsCmd = &cobra.Command{
	Use:   "tags",
	Short: "标签列表",
	Run:   runTags,
}

var contributorsCmd = &cobra.Command{
	Use:   "contributors",
	Short: "贡献者排行",
	Run:   runContributors,
}

func init() {
	statsCmd.AddCommand(branchesCmd)
	statsCmd.AddCommand(tagsCmd)
	statsCmd.AddCommand(contributorsCmd)
	contributorsCmd.Flags().IntVarP(&topN, "top", "t", 10, "显示前 N 名贡献者")
	rootCmd.AddCommand(statsCmd)
}

func runStats(cmd *cobra.Command, args []string) {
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

	authors, _ := a.GetAuthors()
	files, _ := a.GetFileStats()
	activity, _ := a.GetActivityStats()

	if outputJSON {
		result := map[string]interface{}{
			"summary":  summary,
			"authors":  len(authors),
			"files":    len(files),
			"activity": activity,
		}
		data, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(data))
		return
	}

	utils.PrintTitle("仓库综合统计")

	// 基本信息
	utils.PrintSubTitle("基本信息")
	fmt.Printf("  总提交数:       %s\n", utils.FormatNumber(summary["total_commits"].(int)))
	fmt.Printf("  总作者数:       %d\n", summary["total_authors"].(int))
	fmt.Printf("  活跃天数:       %d 天\n", summary["active_days"].(int))
	fmt.Printf("  平均提交/天:    %.2f\n", summary["commits_per_day"].(float64))

	// 代码变更
	utils.PrintSubTitle("代码变更")
	fmt.Printf("  总添加行:       %s\n", utils.FormatNumber(summary["total_additions"].(int)))
	fmt.Printf("  总删除行:       %s\n", utils.FormatNumber(summary["total_deletions"].(int)))
	fmt.Printf("  净增加行:       %s\n", utils.FormatNumber(summary["total_additions"].(int)-summary["total_deletions"].(int)))

	// 分支和标签
	utils.PrintSubTitle("分支和标签")
	fmt.Printf("  分支数:         %d\n", summary["branches"].(int))
	fmt.Printf("  标签数:         %d\n", summary["tags"].(int))

	// Top 贡献者
	if len(authors) > 0 {
		utils.PrintSubTitle("Top 5 贡献者")
		limit := 5
		if len(authors) < limit {
			limit = len(authors)
		}
		for i := 0; i < limit; i++ {
			a := authors[i]
			fmt.Printf("  %d. %s (%d 提交)\n", i+1, a.Name, a.Commits)
		}
	}

	// 最活跃时段
	utils.PrintSubTitle("最活跃时段")
	maxHour, maxHourCount := 0, 0
	for h, c := range activity.Hourly {
		if c > maxHourCount {
			maxHour, maxHourCount = h, c
		}
	}
	fmt.Printf("  最活跃小时:     %02d:00 (%d 提交)\n", maxHour, maxHourCount)

	days := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	maxDay, maxDayCount := 0, 0
	for d, c := range activity.Weekly {
		if c > maxDayCount {
			maxDay, maxDayCount = d, c
		}
	}
	fmt.Printf("  最活跃星期:     %s (%d 提交)\n", days[maxDay], maxDayCount)
}

func runBranches(cmd *cobra.Command, args []string) {
	a, err := analyzer.NewAnalyzer(repoPath, getFilterOptions())
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	branches, err := a.GetBranches()
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	if outputJSON {
		data, _ := json.MarshalIndent(branches, "", "  ")
		fmt.Println(string(data))
		return
	}

	utils.PrintTitle("分支列表")

	for _, b := range branches {
		fmt.Printf("  • %s\n", b)
	}
	fmt.Printf("\n共 %d 个分支\n", len(branches))
}

func runTags(cmd *cobra.Command, args []string) {
	a, err := analyzer.NewAnalyzer(repoPath, getFilterOptions())
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	tags, err := a.GetTags()
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	if outputJSON {
		data, _ := json.MarshalIndent(tags, "", "  ")
		fmt.Println(string(data))
		return
	}

	utils.PrintTitle("标签列表")

	if len(tags) == 0 {
		fmt.Println("  (无标签)")
		return
	}

	for _, t := range tags {
		fmt.Printf("  🏷️  %s\n", t)
	}
	fmt.Printf("\n共 %d 个标签\n", len(tags))
}

func runContributors(cmd *cobra.Command, args []string) {
	a, err := analyzer.NewAnalyzer(repoPath, getFilterOptions())
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	authors, err := a.GetAuthors()
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	if topN > 0 && topN < len(authors) {
		authors = authors[:topN]
	}

	if outputJSON {
		data, _ := json.MarshalIndent(authors, "", "  ")
		fmt.Println(string(data))
		return
	}

	utils.PrintTitle(fmt.Sprintf("贡献者排行 (Top %d)", len(authors)))

	// 计算总提交数用于百分比
	var totalCommits int
	for _, a := range authors {
		totalCommits += a.Commits
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"排名", "贡献者", "提交数", "占比", "贡献条"})
	table.SetBorder(true)

	maxCommits := 0
	if len(authors) > 0 {
		maxCommits = authors[0].Commits
	}

	for i, author := range authors {
		percent := float64(author.Commits) * 100 / float64(totalCommits)
		barLen := author.Commits * 20 / maxCommits
		bar := ""
		for j := 0; j < barLen; j++ {
			bar += "█"
		}

		table.Append([]string{
			fmt.Sprintf("#%d", i+1),
			author.Name,
			fmt.Sprintf("%d", author.Commits),
			fmt.Sprintf("%.1f%%", percent),
			bar,
		})
	}

	table.Render()
}
