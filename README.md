# Focus Timer (集中タイマー)

Go + Templ + HTMX で作られたシンプルなフォーカスセッションタイマーアプリです。

## 機能

- **2つのタイマーモード**
  - ポモドーロ: 25分フォーカス + 5分休憩
  - 52/17: 52分フォーカス + 17分休憩

- **タイマー操作**
  - 開始 / 一時停止 / リセット
  - フォーカス完了後、休憩タイマーが自動開始
  - 休憩完了後は停止状態（手動で次のセッションを開始）

- **通知機能**
  - 音声通知（ビープ音）
  - ブラウザ通知（デスクトップ通知）

- **セッション履歴**
  - 今日の完了セッション数を表示
  - 過去7日間の履歴をグラフ表示
  - データは `~/.focus-timer-history.json` に保存

## 技術スタック

- **Go** - HTTPサーバー、タイマーロジック
- **Templ** - HTMLテンプレートエンジン
- **HTMX** - フロントエンドインタラクション
- **SSE** - リアルタイムタイマー更新

## インストール

### 必要なもの

- Go 1.21+
- templ CLI

### セットアップ

```bash
# templ CLI をインストール
go install github.com/a-h/templ/cmd/templ@latest

# リポジトリをクローン
git clone https://github.com/TakamitsuKadoki/focus-time-25-5.git
cd focus-time-25-5

# テンプレートを生成
templ generate

# 依存関係をインストール
go mod tidy

# ビルド
go build -o focus-timer .
```

## 起動

```bash
./focus-timer
```

ブラウザで http://localhost:8080 にアクセス

## プロジェクト構造

```
.
├── main.go              # エントリーポイント
├── timer/
│   └── timer.go         # タイマーロジック・履歴管理
├── handlers/
│   └── handlers.go      # HTTPハンドラー・SSE
├── templates/
│   ├── layout.templ     # 共通レイアウト
│   ├── index.templ      # メインページ
│   └── components.templ # タイマーコンポーネント
└── static/
    └── styles.css       # スタイルシート
```

## ライセンス

MIT
