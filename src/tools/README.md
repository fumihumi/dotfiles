# Tools

Git 専用以外の CLI を置くディレクトリです。各ツールは独立した Go module にします。

```text
src/tools/
  build.sh
  <追加するツール>/
    go.mod
    main.go
```

```bash
./src/tools/build.sh             # 全ツールを .bash/bin/ にビルド
./src/tools/build.sh test        # 全ツールのテスト（race detector 付き）
```

Go 1.27.5 以上が必要です。ビルド済みバイナリは Git 管理しません。
新しいツールは直下に `go.mod` と `main` パッケージを持つディレクトリを追加すれば、自動的にビルド対象になります。

HTML / Markdown のローカルプレビュー用 CLI `serve` は [fumihumi/serve](https://github.com/fumihumi/serve) に移行しました。
