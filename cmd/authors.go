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

var authorsCmd = &cobra.Command{
	Use:   "authors",
	Short: "作者统计",
	Long:  "显示仓库中所有作者的贡献统计",
	Run:   runAuthors,
}

var topN int

func init() {
	authorsCmd.Flags().IntVarP(&topN, "top", "t", 0, "只显示前 N 名作者")
	rootCmd.AddCommand(authorsCmd)
}

func runAuthors(cmd *cobra.Command, args []string) {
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

	utils.PrintTitle("作者贡献统计")

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"作者", "邮箱", "提交数", "添加行", "删除行", "文件", "首次提交", "最近提交"})
	table.SetBorder(true)

	for _, author := range authors {
		table.Append([]string{
			author.Name,
			author.Email,
			utils.FormatNumber(author.Commits),
			utils.FormatNumber(author.Additions),
			utils.FormatNumber(author.Deletions),
			utils.FormatNumber(author.FilesChanged),
			author.FirstCommit.Format("2006-01-02"),
			author.LastCommit.Format("2006-01-02"),
		})
	}

	table.Render()

	// 显示汇总
	var totalCommits, totalAdditions, totalDeletions int
	for _, a := range authors {
		totalCommits += a.Commits
		totalAdditions += a.Additions
		totalDeletions += a.Deletions
	}

	utils.PrintSubTitle("汇总")
	fmt.Printf("总作者数: %d\n", len(authors))
	fmt.Printf("总提交数: %s\n", utils.FormatNumber(totalCommits))
	fmt.Printf("总添加行: %s\n", utils.FormatNumber(totalAdditions))
	fmt.Printf("总删除行: %s\n", utils.FormatNumber(totalDeletions))
}
