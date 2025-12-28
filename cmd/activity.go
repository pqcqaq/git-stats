package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"git-stats/internal/analyzer"
	"git-stats/internal/utils"
)

var activityCmd = &cobra.Command{
	Use:   "activity",
	Short: "活跃度分析",
	Long:  "分析提交活跃度（按小时、星期、月份）",
	Run:   runActivity,
}

func init() {
	rootCmd.AddCommand(activityCmd)
}

func runActivity(cmd *cobra.Command, args []string) {
	a, err := analyzer.NewAnalyzer(repoPath, getFilterOptions())
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	stats, err := a.GetActivityStats()
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	if outputJSON {
		data, _ := json.MarshalIndent(stats, "", "  ")
		fmt.Println(string(data))
		return
	}

	utils.PrintTitle("活跃度分析")

	// 按小时统计
	utils.PrintSubTitle("按小时分布")
	printHourlyChart(stats.Hourly)

	// 按星期统计
	utils.PrintSubTitle("按星期分布")
	printWeeklyChart(stats.Weekly)

	// 按月份统计
	utils.PrintSubTitle("按月份分布")
	printMonthlyChart(stats.Monthly)
}

func printHourlyChart(hourly [24]int) {
	maxVal := 0
	for _, v := range hourly {
		if v > maxVal {
			maxVal = v
		}
	}

	for hour := 0; hour < 24; hour++ {
		count := hourly[hour]
		barLen := 0
		if maxVal > 0 {
			barLen = count * 40 / maxVal
		}
		bar := strings.Repeat("█", barLen)
		fmt.Printf("  %02d:00  %s %d\n", hour, bar, count)
	}
}

func printWeeklyChart(weekly [7]int) {
	days := []string{"日", "一", "二", "三", "四", "五", "六"}
	maxVal := 0
	for _, v := range weekly {
		if v > maxVal {
			maxVal = v
		}
	}

	for day := 0; day < 7; day++ {
		count := weekly[day]
		barLen := 0
		if maxVal > 0 {
			barLen = count * 40 / maxVal
		}
		bar := strings.Repeat("█", barLen)
		fmt.Printf("  周%s  %s %d\n", days[day], bar, count)
	}
}

func printMonthlyChart(monthly [12]int) {
	months := []string{"1月", "2月", "3月", "4月", "5月", "6月",
		"7月", "8月", "9月", "10月", "11月", "12月"}
	maxVal := 0
	for _, v := range monthly {
		if v > maxVal {
			maxVal = v
		}
	}

	for month := 0; month < 12; month++ {
		count := monthly[month]
		barLen := 0
		if maxVal > 0 {
			barLen = count * 40 / maxVal
		}
		bar := strings.Repeat("█", barLen)
		fmt.Printf("  %s  %s %d\n", months[month], bar, count)
	}
}
