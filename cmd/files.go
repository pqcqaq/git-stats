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

// 转换为切片并排序
type extStat struct {
	ext       string
	count     int
	commits   int
	additions int
	deletions int
}

var filesCmd = &cobra.Command{
	Use:   "files",
	Short: "文件统计",
	Long:  "显示文件变更统计信息",
}

var hotfilesCmd = &cobra.Command{
	Use:   "hot",
	Short: "热点文件",
	Long:  "显示修改最频繁的文件",
	Run:   runHotFiles,
}

var historyCmd = &cobra.Command{
	Use:   "history [file]",
	Short: "文件历史",
	Long:  "显示指定文件的修改历史",
	Args:  cobra.ExactArgs(1),
	Run:   runFileHistory,
}

var statsFilesCmd = &cobra.Command{
	Use:   "stats",
	Short: "文件统计汇总",
	Run:   runFilesStats,
}

func init() {
	hotfilesCmd.Flags().IntVarP(&topN, "top", "t", 20, "显示前 N 个文件")
	filesCmd.AddCommand(hotfilesCmd)
	filesCmd.AddCommand(historyCmd)
	filesCmd.AddCommand(statsFilesCmd)
	rootCmd.AddCommand(filesCmd)
}

func runHotFiles(cmd *cobra.Command, args []string) {
	a, err := analyzer.NewAnalyzer(repoPath, getFilterOptions())
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	files, err := a.GetFileStats()
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	if topN > 0 && topN < len(files) {
		files = files[:topN]
	}

	if outputJSON {
		data, _ := json.MarshalIndent(files, "", "  ")
		fmt.Println(string(data))
		return
	}

	utils.PrintTitle("热点文件 (修改最频繁)")

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"文件", "提交数", "添加行", "删除行", "作者数", "最后修改"})
	table.SetBorder(true)
	table.SetColWidth(50)

	for _, f := range files {
		path := f.Path
		if len(path) > 45 {
			path = "..." + path[len(path)-42:]
		}

		table.Append([]string{
			path,
			fmt.Sprintf("%d", f.Commits),
			utils.FormatNumber(f.Additions),
			utils.FormatNumber(f.Deletions),
			fmt.Sprintf("%d", len(f.Authors)),
			f.LastModified.Format("2006-01-02"),
		})
	}

	table.Render()
}

func runFileHistory(cmd *cobra.Command, args []string) {
	filePath := args[0]

	a, err := analyzer.NewAnalyzer(repoPath, getFilterOptions())
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	history, err := a.GetFileHistory(filePath)
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	if len(history) == 0 {
		utils.WarningColor.Printf("未找到文件 '%s' 的历史记录\n", filePath)
		return
	}

	if outputJSON {
		data, _ := json.MarshalIndent(history, "", "  ")
		fmt.Println(string(data))
		return
	}

	utils.PrintTitle(fmt.Sprintf("文件历史: %s", filePath))

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Hash", "作者", "日期", "增/删", "消息"})
	table.SetBorder(true)
	table.SetColWidth(50)

	for _, h := range history {
		msg := h.Message
		if len(msg) > 40 {
			msg = msg[:37] + "..."
		}

		table.Append([]string{
			h.Hash,
			h.Author,
			h.Date.Format("2006-01-02 15:04"),
			fmt.Sprintf("+%d/-%d", h.Additions, h.Deletions),
			msg,
		})
	}

	table.Render()
	fmt.Printf("\n共 %d 次修改\n", len(history))
}

func runFilesStats(cmd *cobra.Command, args []string) {
	a, err := analyzer.NewAnalyzer(repoPath, getFilterOptions())
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	files, err := a.GetFileStats()
	if err != nil {
		utils.ErrorColor.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	// 按扩展名统计
	extStats := make(map[string]struct {
		count     int
		commits   int
		additions int
		deletions int
	})

	for _, f := range files {
		ext := getFileExtension(f.Path)
		stats := extStats[ext]
		stats.count++
		stats.commits += f.Commits
		stats.additions += f.Additions
		stats.deletions += f.Deletions
		extStats[ext] = stats
	}

	if outputJSON {
		data, _ := json.MarshalIndent(extStats, "", "  ")
		fmt.Println(string(data))
		return
	}

	utils.PrintTitle("文件类型统计")

	var sorted []extStat
	for ext, stats := range extStats {
		sorted = append(sorted, extStat{ext, stats.count, stats.commits, stats.additions, stats.deletions})
	}
	sortExtStats(sorted)

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"类型", "文件数", "提交次数", "添加行", "删除行"})
	table.SetBorder(true)

	for _, s := range sorted {
		if s.count < 1 {
			continue
		}
		table.Append([]string{
			s.ext,
			fmt.Sprintf("%d", s.count),
			fmt.Sprintf("%d", s.commits),
			utils.FormatNumber(s.additions),
			utils.FormatNumber(s.deletions),
		})
	}

	table.Render()

	fmt.Printf("\n总文件数: %d\n", len(files))
}

func getFileExtension(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '.' {
			return path[i:]
		}
		if path[i] == '/' {
			break
		}
	}
	return "(无扩展名)"
}

func sortExtStats(s []extStat) {
	for i := 0; i < len(s)-1; i++ {
		for j := i + 1; j < len(s); j++ {
			if s[j].commits > s[i].commits {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
}
