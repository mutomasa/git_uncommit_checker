package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/spf13/cobra"
)

// Gitリポジトリの情報を格納する構造体
type RepoInfo struct {
	Path   string
	Status *git.Status
	Error  error
}

// アプリケーションの設定
type AppConfig struct {
	RootPath    string
	ShowIgnored bool
	ShowStaged  bool
	ShowUntracked bool
}

// アプリケーションのメイン構造体
type GitChecker struct {
	config AppConfig
}

// 新しいGitCheckerインスタンスを作成する関数
func newGitChecker(config AppConfig) *GitChecker {
	return &GitChecker{
		config: config,
	}
}

// ディレクトリがGitリポジトリかどうかをチェックする関数
func (gc *GitChecker) isGitRepo(path string) bool {
	gitPath := filepath.Join(path, ".git")
	info, err := os.Stat(gitPath)
	return err == nil && info.IsDir()
}

// 指定されたパス配下のすべてのGitリポジトリを検索する関数
func (gc *GitChecker) findGitRepos(rootPath string) ([]string, error) {
	var repos []string
	
	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		// .gitディレクトリが見つかった場合
		if info.IsDir() && info.Name() == ".git" {
			repoPath := filepath.Dir(path)
			repos = append(repos, repoPath)
			// .gitディレクトリ内は探索しない
			return filepath.SkipDir
		}
		
		return nil
	})
	
	return repos, err
}

// Gitリポジトリのステータスを取得する関数
func (gc *GitChecker) getRepoStatus(repoPath string) RepoInfo {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return RepoInfo{
			Path:  repoPath,
			Error: fmt.Errorf("リポジトリを開けませんでした: %v", err),
		}
	}
	
	worktree, err := repo.Worktree()
	if err != nil {
		return RepoInfo{
			Path:  repoPath,
			Error: fmt.Errorf("ワークツリーを取得できませんでした: %v", err),
		}
	}
	
	status, err := worktree.Status()
	if err != nil {
		return RepoInfo{
			Path:  repoPath,
			Error: fmt.Errorf("ステータスを取得できませんでした: %v", err),
		}
	}
	
	return RepoInfo{
		Path:   repoPath,
		Status: &status,
		Error:  nil,
	}
}

// リポジトリの相対パスを取得する関数
func (gc *GitChecker) getRelativePath(repoPath string) string {
	relPath, err := filepath.Rel(gc.config.RootPath, repoPath)
	if err != nil {
		return repoPath
	}
	return relPath
}

// ファイルステータスを表示する関数
func (gc *GitChecker) displayFileStatus(repoPath string, status *git.Status) {
	relativePath := gc.getRelativePath(repoPath)
	fmt.Printf("\n📁 %s\n", relativePath)
	fmt.Println(strings.Repeat("-", len(relativePath)+4))
	
	hasChanges := false
	
	// すべてのファイルステータスを処理
	for file, fileStatus := range *status {
		statusSymbol := "🟡"
		statusText := "変更済み"
		
		// ステージングエリアの状態をチェック
		if gc.config.ShowStaged && fileStatus.Staging != git.Unmodified {
			switch fileStatus.Staging {
			case git.Modified:
				statusSymbol = "🟡"
				statusText = "ステージング済み(変更)"
			case git.Added:
				statusSymbol = "🟢"
				statusText = "ステージング済み(追加)"
			case git.Deleted:
				statusSymbol = "🔴"
				statusText = "ステージング済み(削除)"
			case git.Renamed:
				statusSymbol = "🔄"
				statusText = "ステージング済み(リネーム)"
			case git.Copied:
				statusSymbol = "📋"
				statusText = "ステージング済み(コピー)"
			}
			fmt.Printf("%s %s: %s\n", statusSymbol, statusText, file)
			hasChanges = true
		}
		
		// ワークツリーの状態をチェック
		if fileStatus.Worktree != git.Unmodified {
			switch fileStatus.Worktree {
			case git.Modified:
				statusSymbol = "🟡"
				statusText = "変更済み"
			case git.Added:
				statusSymbol = "🟢"
				statusText = "追加済み"
			case git.Deleted:
				statusSymbol = "🔴"
				statusText = "削除済み"
			case git.Renamed:
				statusSymbol = "🔄"
				statusText = "リネーム済み"
			case git.Copied:
				statusSymbol = "📋"
				statusText = "コピー済み"
			}
			fmt.Printf("%s %s: %s\n", statusSymbol, statusText, file)
			hasChanges = true
		}
	}
	
	if !hasChanges {
		fmt.Println("✅ コミットされていないファイルはありません")
	}
}

// リポジトリの情報を表示する関数
func (gc *GitChecker) displayRepoInfo(repoInfo RepoInfo) {
	if repoInfo.Error != nil {
		relativePath := gc.getRelativePath(repoInfo.Path)
		fmt.Printf("\n❌ %s: %v\n", relativePath, repoInfo.Error)
		return
	}
	
	if repoInfo.Status == nil {
		return
	}
	
	// 変更があるかチェック
	hasChanges := false
	
	for _, fileStatus := range *repoInfo.Status {
		if gc.config.ShowStaged && fileStatus.Staging != git.Unmodified {
			hasChanges = true
			break
		}
		if fileStatus.Worktree != git.Unmodified {
			hasChanges = true
			break
		}
	}
	
	if hasChanges {
		gc.displayFileStatus(repoInfo.Path, repoInfo.Status)
	}
}

// メインのチェック処理を実行する関数
func (gc *GitChecker) run() error {
	// ルートパスが存在するかチェック
	if _, err := os.Stat(gc.config.RootPath); os.IsNotExist(err) {
		return fmt.Errorf("指定されたパスが存在しません: %s", gc.config.RootPath)
	}
	
	// Gitリポジトリを検索
	repos, err := gc.findGitRepos(gc.config.RootPath)
	if err != nil {
		return fmt.Errorf("Gitリポジトリの検索中にエラーが発生しました: %v", err)
	}
	
	if len(repos) == 0 {
		fmt.Printf("📂 %s 配下にGitリポジトリが見つかりませんでした\n", gc.config.RootPath)
		return nil
	}
	
	fmt.Printf("🔍 %s 配下で %d 個のGitリポジトリを発見しました\n", gc.config.RootPath, len(repos))
	
	// 各リポジトリのステータスをチェック
	for _, repoPath := range repos {
		repoInfo := gc.getRepoStatus(repoPath)
		gc.displayRepoInfo(repoInfo)
	}
	
	return nil
}

// コマンドライン引数を処理する関数
func main() {
	var config AppConfig
	
	var rootCmd = &cobra.Command{
		Use:   "git-uncommit-checker [ディレクトリパス]",
		Short: "指定されたディレクトリ配下のGitリポジトリでコミットされていないファイルをチェックします",
		Long: `指定されたディレクトリ配下のすべてのGitリポジトリを検索し、
コミットされていないファイル（変更済み、ステージング済み、未追跡、無視）を表示します。

使用例:
  git-uncommit-checker /path/to/projects
  git-uncommit-checker . --show-ignored --show-staged`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			config.RootPath = args[0]
			checker := newGitChecker(config)
			return checker.run()
		},
	}
	
	// フラグの設定
	rootCmd.Flags().BoolVarP(&config.ShowIgnored, "show-ignored", "i", false, "無視されたファイルも表示")
	rootCmd.Flags().BoolVarP(&config.ShowStaged, "show-staged", "s", false, "ステージング済みファイルも表示")
	rootCmd.Flags().BoolVarP(&config.ShowUntracked, "show-untracked", "u", true, "未追跡ファイルを表示（デフォルト: true）")
	
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "エラー: %v\n", err)
		os.Exit(1)
	}
} 