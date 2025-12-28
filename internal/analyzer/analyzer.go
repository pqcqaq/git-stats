package analyzer

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"

	"git-stats/internal/models"
	"git-stats/internal/utils"
)

// Analyzer Git 仓库分析器
type Analyzer struct {
	repo        *git.Repository
	filter      *utils.FileFilter
	opts        models.FilterOptions
	commitCache []*object.Commit
}

// NewAnalyzer 创建分析器
func NewAnalyzer(repoPath string, opts models.FilterOptions) (*Analyzer, error) {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return nil, fmt.Errorf("无法打开仓库: %w", err)
	}

	return &Analyzer{
		repo:   repo,
		filter: utils.NewFileFilter(opts.IncludeGlob, opts.ExcludeGlob),
		opts:   opts,
	}, nil
}

// GetAllCommits 获取所有提交
func (a *Analyzer) GetAllCommits() ([]*object.Commit, error) {
	if a.commitCache != nil {
		return a.commitCache, nil
	}

	ref, err := a.repo.Head()
	if err != nil {
		return nil, err
	}

	iter, err := a.repo.Log(&git.LogOptions{From: ref.Hash()})
	if err != nil {
		return nil, err
	}

	var commits []*object.Commit
	count := 0

	err = iter.ForEach(func(c *object.Commit) error {
		// 时间过滤
		if !utils.IsInTimeRange(c.Author.When, a.opts) {
			return nil
		}

		// 作者过滤
		if !utils.MatchAuthor(c.Author.Name, a.opts.Authors) &&
			!utils.MatchAuthor(c.Author.Email, a.opts.Authors) {
			return nil
		}

		commits = append(commits, c)
		count++

		if a.opts.MaxCommits > 0 && count >= a.opts.MaxCommits {
			return fmt.Errorf("max commits reached")
		}

		return nil
	})

	if err != nil && err.Error() != "max commits reached" {
		return nil, err
	}

	a.commitCache = commits
	return commits, nil
}

// GetAuthors 获取所有作者
func (a *Analyzer) GetAuthors() ([]models.AuthorStats, error) {
	commits, err := a.GetAllCommits()
	if err != nil {
		return nil, err
	}

	authorMap := make(map[string]*models.AuthorStats)

	for _, c := range commits {
		key := c.Author.Email
		if _, exists := authorMap[key]; !exists {
			authorMap[key] = &models.AuthorStats{
				Name:        c.Author.Name,
				Email:       c.Author.Email,
				FirstCommit: c.Author.When,
				LastCommit:  c.Author.When,
			}
		}

		stats := authorMap[key]
		stats.Commits++

		if c.Author.When.Before(stats.FirstCommit) {
			stats.FirstCommit = c.Author.When
		}
		if c.Author.When.After(stats.LastCommit) {
			stats.LastCommit = c.Author.When
		}

		// 计算变更统计
		changes, err := a.getCommitChanges(c)
		if err == nil {
			stats.Additions += changes.additions
			stats.Deletions += changes.deletions
			stats.FilesChanged += changes.files
		}
	}

	var result []models.AuthorStats
	for _, s := range authorMap {
		result = append(result, *s)
	}

	// 按提交数排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Commits > result[j].Commits
	})

	return result, nil
}

type commitChanges struct {
	additions int
	deletions int
	files     int
}

// getCommitChanges 获取提交的变更统计
func (a *Analyzer) getCommitChanges(c *object.Commit) (commitChanges, error) {
	var changes commitChanges

	// 获取父提交
	parentIter := c.Parents()
	parent, err := parentIter.Next()
	if err != nil {
		// 没有父提交（初始提交）
		tree, err := c.Tree()
		if err != nil {
			return changes, err
		}
		tree.Files().ForEach(func(f *object.File) error {
			if a.filter.Match(f.Name) {
				lines, _ := f.Lines()
				changes.additions += len(lines)
				changes.files++
			}
			return nil
		})
		return changes, nil
	}

	// 获取差异
	patch, err := parent.Patch(c)
	if err != nil {
		return changes, err
	}

	for _, fileStat := range patch.Stats() {
		if a.filter.Match(fileStat.Name) {
			changes.additions += fileStat.Addition
			changes.deletions += fileStat.Deletion
			changes.files++
		}
	}

	return changes, nil
}

// GetDailyStats 获取每日统计
func (a *Analyzer) GetDailyStats() ([]models.DailyStats, error) {
	commits, err := a.GetAllCommits()
	if err != nil {
		return nil, err
	}

	dailyMap := make(map[string]*models.DailyStats)
	authorSet := make(map[string]map[string]bool)

	for _, c := range commits {
		dateKey := c.Author.When.Format("2006-01-02")

		if _, exists := dailyMap[dateKey]; !exists {
			dailyMap[dateKey] = &models.DailyStats{Date: dateKey}
			authorSet[dateKey] = make(map[string]bool)
		}

		daily := dailyMap[dateKey]
		daily.Commits++
		authorSet[dateKey][c.Author.Email] = true

		changes, err := a.getCommitChanges(c)
		if err == nil {
			daily.Additions += changes.additions
			daily.Deletions += changes.deletions
		}
	}

	var result []models.DailyStats
	for date, stats := range dailyMap {
		for author := range authorSet[date] {
			stats.Authors = append(stats.Authors, author)
		}
		result = append(result, *stats)
	}

	// 按日期排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Date > result[j].Date
	})

	return result, nil
}

// GetFileStats 获取文件统计
func (a *Analyzer) GetFileStats() ([]models.FileStats, error) {
	commits, err := a.GetAllCommits()
	if err != nil {
		return nil, err
	}

	fileMap := make(map[string]*models.FileStats)

	for _, c := range commits {
		changes, err := a.getCommitFileChanges(c)
		if err != nil {
			continue
		}

		for _, fc := range changes {
			if !a.filter.Match(fc.name) {
				continue
			}

			if _, exists := fileMap[fc.name]; !exists {
				fileMap[fc.name] = &models.FileStats{
					Path:    fc.name,
					Authors: make(map[string]int),
				}
			}

			stats := fileMap[fc.name]
			stats.Commits++
			stats.Additions += fc.additions
			stats.Deletions += fc.deletions
			stats.Authors[c.Author.Email]++

			if stats.LastModified.IsZero() || c.Author.When.After(stats.LastModified) {
				stats.LastModified = c.Author.When
			}
		}
	}

	var result []models.FileStats
	for _, s := range fileMap {
		result = append(result, *s)
	}

	// 按提交数排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Commits > result[j].Commits
	})

	return result, nil
}

type fileChange struct {
	name      string
	additions int
	deletions int
}

// getCommitFileChanges 获取提交中每个文件的变更
func (a *Analyzer) getCommitFileChanges(c *object.Commit) ([]fileChange, error) {
	var changes []fileChange

	parentIter := c.Parents()
	parent, err := parentIter.Next()
	if err != nil {
		// 初始提交
		tree, err := c.Tree()
		if err != nil {
			return nil, err
		}
		tree.Files().ForEach(func(f *object.File) error {
			lines, _ := f.Lines()
			changes = append(changes, fileChange{
				name:      f.Name,
				additions: len(lines),
			})
			return nil
		})
		return changes, nil
	}

	patch, err := parent.Patch(c)
	if err != nil {
		return nil, err
	}

	for _, fileStat := range patch.Stats() {
		changes = append(changes, fileChange{
			name:      fileStat.Name,
			additions: fileStat.Addition,
			deletions: fileStat.Deletion,
		})
	}

	return changes, nil
}

// GetActivityStats 获取活跃度统计
func (a *Analyzer) GetActivityStats() (*models.ActivityStats, error) {
	commits, err := a.GetAllCommits()
	if err != nil {
		return nil, err
	}

	stats := &models.ActivityStats{}

	for _, c := range commits {
		when := c.Author.When
		stats.Hourly[when.Hour()]++
		stats.Weekly[when.Weekday()]++
		stats.Monthly[when.Month()-1]++
	}

	return stats, nil
}

// GetFileHistory 获取文件历史
func (a *Analyzer) GetFileHistory(filePath string) ([]models.CommitInfo, error) {
	ref, err := a.repo.Head()
	if err != nil {
		return nil, err
	}

	iter, err := a.repo.Log(&git.LogOptions{
		From:     ref.Hash(),
		FileName: &filePath,
	})
	if err != nil {
		return nil, err
	}

	var history []models.CommitInfo

	err = iter.ForEach(func(c *object.Commit) error {
		if !utils.IsInTimeRange(c.Author.When, a.opts) {
			return nil
		}

		info := models.CommitInfo{
			Hash:    c.Hash.String()[:8],
			Author:  c.Author.Name,
			Email:   c.Author.Email,
			Date:    c.Author.When,
			Message: strings.Split(c.Message, "\n")[0],
		}

		// 获取该文件在此提交中的变更
		changes, _ := a.getCommitFileChanges(c)
		for _, fc := range changes {
			if fc.name == filePath {
				info.Additions = fc.additions
				info.Deletions = fc.deletions
				break
			}
		}

		history = append(history, info)
		return nil
	})

	return history, err
}

// GetBranches 获取分支列表
func (a *Analyzer) GetBranches() ([]string, error) {
	branches, err := a.repo.Branches()
	if err != nil {
		return nil, err
	}

	var result []string
	err = branches.ForEach(func(ref *plumbing.Reference) error {
		result = append(result, ref.Name().Short())
		return nil
	})

	return result, err
}

// GetTags 获取标签列表
func (a *Analyzer) GetTags() ([]string, error) {
	tags, err := a.repo.Tags()
	if err != nil {
		return nil, err
	}

	var result []string
	err = tags.ForEach(func(ref *plumbing.Reference) error {
		result = append(result, ref.Name().Short())
		return nil
	})

	return result, err
}

// GetSummary 获取仓库概要
func (a *Analyzer) GetSummary() (map[string]interface{}, error) {
	commits, err := a.GetAllCommits()
	if err != nil {
		return nil, err
	}

	authors := make(map[string]bool)
	var totalAdditions, totalDeletions int
	var firstCommit, lastCommit time.Time

	for i, c := range commits {
		authors[c.Author.Email] = true

		if i == 0 || c.Author.When.After(lastCommit) {
			lastCommit = c.Author.When
		}
		if firstCommit.IsZero() || c.Author.When.Before(firstCommit) {
			firstCommit = c.Author.When
		}

		changes, _ := a.getCommitChanges(c)
		totalAdditions += changes.additions
		totalDeletions += changes.deletions
	}

	branches, _ := a.GetBranches()
	tags, _ := a.GetTags()

	return map[string]interface{}{
		"total_commits":   len(commits),
		"total_authors":   len(authors),
		"total_additions": totalAdditions,
		"total_deletions": totalDeletions,
		"first_commit":    firstCommit,
		"last_commit":     lastCommit,
		"branches":        len(branches),
		"tags":            len(tags),
		"active_days":     int(lastCommit.Sub(firstCommit).Hours() / 24),
		"commits_per_day": float64(len(commits)) / (lastCommit.Sub(firstCommit).Hours() / 24),
	}, nil
}
