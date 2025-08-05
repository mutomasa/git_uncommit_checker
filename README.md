# Git Uncommit Checker

Go言語で作成されたGitリポジトリのコミットされていないファイルをチェックするコマンドラインアプリケーションです。

## 機能

- 🔍 指定されたディレクトリ配下のすべてのGitリポジトリを自動検索
- 📁 ディレクトリごとにコミットされていないファイルを表示
- 🎨 カラフルな絵文字とステータス表示
- ⚙️ 柔軟なオプション設定
- 🚀 高速な処理

## 表示されるファイルの種類

- 🟡 **変更済み**: 既存ファイルの変更
- 🟢 **追加済み**: 新しく追加されたファイル
- 🔴 **削除済み**: 削除されたファイル
- 🔄 **リネーム済み**: 名前が変更されたファイル
- 📋 **コピー済み**: コピーされたファイル
- ❓ **未追跡**: Gitで追跡されていないファイル
- 🚫 **無視**: .gitignoreで無視されているファイル
- 🟢 **ステージング済み**: ステージングエリアに追加されたファイル

## インストール

### 前提条件

- Go 1.21以上

### ビルド

```bash
# 依存関係をダウンロード
go mod tidy

# アプリケーションをビルド
go build -o git-uncommit-checker main.go

# または直接実行
go run main.go [ディレクトリパス]
```

## 使用方法

### 基本的な使用方法

```bash
# 現在のディレクトリ配下をチェック
./git-uncommit-checker .

# 指定されたディレクトリ配下をチェック
./git-uncommit-checker /path/to/projects

# 相対パスで指定
./git-uncommit-checker ../my-projects
```

### オプション

```bash
# ヘルプを表示
./git-uncommit-checker --help

# 無視されたファイルも表示
./git-uncommit-checker . --show-ignored

# ステージング済みファイルも表示
./git-uncommit-checker . --show-staged

# 未追跡ファイルを非表示
./git-uncommit-checker . --show-untracked=false

# 複数のオプションを組み合わせ
./git-uncommit-checker . --show-ignored --show-staged
```

### オプション一覧

| オプション | 短縮形 | デフォルト | 説明 |
|-----------|--------|------------|------|
| `--show-ignored` | `-i` | `false` | 無視されたファイルも表示 |
| `--show-staged` | `-s` | `false` | ステージング済みファイルも表示 |
| `--show-untracked` | `-u` | `true` | 未追跡ファイルを表示 |

## 出力例

```
🔍 /home/user/projects 配下で 3 個のGitリポジトリを発見しました

📁 project-a
----
🟡 変更済み: src/main.go
❓ 未追跡: new-file.txt

📁 project-b
----
✅ コミットされていないファイルはありません

📁 project-c
----
🟢 追加済み: docs/README.md
🔴 削除済み: old-file.txt
```

## アーキテクチャ

アプリケーションは小さな関数に分割されており、各機能が独立しています：

- `newGitChecker()` - GitCheckerインスタンスの作成
- `isGitRepo()` - Gitリポジトリの判定
- `findGitRepos()` - Gitリポジトリの検索
- `getRepoStatus()` - リポジトリのステータス取得
- `getRelativePath()` - 相対パスの取得
- `displayFileStatus()` - ファイルステータスの表示
- `displayRepoInfo()` - リポジトリ情報の表示
- `run()` - メイン処理の実行

## 技術スタック

- **言語**: Go 1.21
- **Gitライブラリ**: go-git/v5
- **CLIフレームワーク**: Cobra
- **ファイル操作**: 標準ライブラリ

## エラーハンドリング

アプリケーションは以下のエラーを適切に処理します：

- 指定されたディレクトリが存在しない場合
- Gitリポジトリの読み取りエラー
- ファイルシステムのアクセスエラー
- 無効なGitリポジトリ

## ライセンス

MIT License 