## Go 言語での RDBMS プロジェクト

### ディレクトリ構成

```markdown
├── cmd
│   └── dbcore
│       └── main.go
├── go.mod
├── internal
│   ├── engine
│   ├── parser
│   └── storage
│       ├── pager.go // ファイルの保存処理
│       └── row.go // ファイルの読み書き処理
└── README.md
```
