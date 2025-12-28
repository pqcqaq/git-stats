package models

import (
	"time"
)

// AuthorStats 作者统计信息
type AuthorStats struct {
	Name         string
	Email        string
	Commits      int
	Additions    int
	Deletions    int
	FilesChanged int
	FirstCommit  time.Time
	LastCommit   time.Time
}

// CommitInfo 提交信息
type CommitInfo struct {
	Hash      string
	Author    string
	Email     string
	Date      time.Time
	Message   string
	Additions int
	Deletions int
	Files     []string
}

// FileStats 文件统计信息
type FileStats struct {
	Path         string
	Commits      int
	Additions    int
	Deletions    int
	LastModified time.Time
	Authors      map[string]int // 作者 -> 提交次数
}

// DailyStats 每日统计
type DailyStats struct {
	Date      string
	Commits   int
	Additions int
	Deletions int
	Authors   []string
}

// ActivityStats 活跃度统计
type ActivityStats struct {
	Hourly  [24]int // 每小时提交数
	Weekly  [7]int  // 每周几提交数
	Monthly [12]int // 每月提交数
}

// FilterOptions 过滤选项
type FilterOptions struct {
	Authors     []string  // 指定作者
	Since       time.Time // 开始时间
	Until       time.Time // 结束时间
	IncludeGlob []string  // 包含的文件模式
	ExcludeGlob []string  // 排除的文件模式
	MaxCommits  int       // 最大提交数
}
