# Tools

Git 専用以外の CLI を置くディレクトリです。各ツールは独立した Go module にします。

```text
src/tools/
  build.sh
  serve/
    go.mod
    main.go
    ...
  <追加するツール>/
    go.mod
    main.go
```

```bash
./src/tools/build.sh             # 全ツールを .bash/bin/ にビルド
./src/tools/build.sh build serve # 指定したツールだけビルド
./src/tools/build.sh test        # 全ツールのテスト（race detector 付き）
```

Go 1.27.5 以上が必要です。ビルド済みバイナリは Git 管理しません。
新しいツールは直下に `go.mod` と `main` パッケージを持つディレクトリを追加すれば、自動的にビルド対象になります。

- [serve](serve/README.md): HTML / Markdown のローカルプレビュー
