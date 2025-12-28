package utils

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
)

var (
	TitleColor   = color.New(color.FgCyan, color.Bold)
	SuccessColor = color.New(color.FgGreen)
	WarningColor = color.New(color.FgYellow)
	ErrorColor   = color.New(color.FgRed)
	InfoColor    = color.New(color.FgBlue)
)

// PrintTitle 打印标题
func PrintTitle(title string) {
	TitleColor.Println("\n" + strings.Repeat("=", 60))
	TitleColor.Printf("  %s\n", title)
	TitleColor.Println(strings.Repeat("=", 60))
}

// PrintSubTitle 打印子标题
func PrintSubTitle(title string) {
	InfoColor.Printf("\n▶ %s\n", title)
	fmt.Println(strings.Repeat("-", 40))
}

// CreateTable 创建表格
func CreateTable(headers []string) *tablewriter.Table {
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader(headers)
	table.SetBorder(true)
	table.SetRowLine(false)
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
	)
	return table
}

// FormatNumber 格式化数字
func FormatNumber(n int) string {
	if n >= 1000000 {
		return fmt.Sprintf("%.1fM", float64(n)/1000000)
	}
	if n >= 1000 {
		return fmt.Sprintf("%.1fK", float64(n)/1000)
	}
	return fmt.Sprintf("%d", n)
}

// PrintProgressBar 打印进度条
func PrintProgressBar(current, total int, width int) {
	percent := float64(current) / float64(total)
	filled := int(percent * float64(width))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	fmt.Printf("\r[%s] %3.0f%% (%d/%d)", bar, percent*100, current, total)
}

// SortMapByValue 按值排序 map
func SortMapByValue(m map[string]int) []struct {
	Key   string
	Value int
} {
	var sorted []struct {
		Key   string
		Value int
	}
	for k, v := range m {
		sorted = append(sorted, struct {
			Key   string
			Value int
		}{k, v})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value > sorted[j].Value
	})
	return sorted
}
