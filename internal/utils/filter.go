package utils

import (
	"path/filepath"
	"strings"
	"time"

	"git-stats/internal/models"
)

// FileFilter 文件过滤器
type FileFilter struct {
	IncludePatterns []string
	ExcludePatterns []string
}

// NewFileFilter 创建文件过滤器
func NewFileFilter(include, exclude []string) *FileFilter {
	return &FileFilter{
		IncludePatterns: include,
		ExcludePatterns: exclude,
	}
}

// Match 检查文件是否匹配过滤条件
func (f *FileFilter) Match(filename string) bool {
	// 如果有包含模式，检查是否匹配任一包含模式
	if len(f.IncludePatterns) > 0 {
		matched := false
		for _, pattern := range f.IncludePatterns {
			if matchPattern(filename, pattern) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 检查是否匹配任一排除模式
	for _, pattern := range f.ExcludePatterns {
		if matchPattern(filename, pattern) {
			return false
		}
	}

	return true
}

// matchPattern 匹配文件模式
func matchPattern(filename, pattern string) bool {
	// 支持简单的 glob 模式
	if strings.HasPrefix(pattern, "*.") {
		ext := strings.TrimPrefix(pattern, "*")
		return strings.HasSuffix(filename, ext)
	}

	if strings.HasSuffix(pattern, "/*") {
		dir := strings.TrimSuffix(pattern, "/*")
		return strings.HasPrefix(filename, dir+"/")
	}

	if strings.Contains(pattern, "*") {
		matched, _ := filepath.Match(pattern, filepath.Base(filename))
		return matched
	}

	return strings.Contains(filename, pattern)
}

// MatchAuthor 检查作者是否在列表中
func MatchAuthor(author string, authors []string) bool {
	if len(authors) == 0 {
		return true
	}
	author = strings.ToLower(author)
	for _, a := range authors {
		if strings.ToLower(a) == author || strings.Contains(author, strings.ToLower(a)) {
			return true
		}
	}
	return false
}

// IsInTimeRange 检查时间是否在范围内
func IsInTimeRange(t time.Time, opts models.FilterOptions) bool {
	if !opts.Since.IsZero() && t.Before(opts.Since) {
		return false
	}
	if !opts.Until.IsZero() && t.After(opts.Until) {
		return false
	}
	return true
}
