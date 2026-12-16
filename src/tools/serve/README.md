# serve

HTML / Markdown / JSON / CSV を localhost で開く macOS 向け CLI です。
バックグラウンドのサーバー1つに、ファイルを順次追加します。

```bash
./src/tools/build.sh build serve

serve a.html       # サーバー起動・登録・既定ブラウザで開く
serve b.html       # 同じサーバーに追加
serve c.md         # Markdown を HTML に変換して開く
serve data.json    # JSON を整形表示
serve table.csv    # CSV を表表示
serve docs/        # フォルダ内の対応ファイルを再帰登録してポータルを開く
serve docs/*       # シェルが展開した複数のファイル・ディレクトリを登録
serve docs/* pitchfork/ # 展開した入力を /pitchfork/ 配下に公開
serve a.html hoge/ # a.html を /hoge/a.html として公開
serve docs/ hoge/  # フォルダ内を /hoge/ 配下として公開
serve status      # 公開フォルダごとの公開元・停止コマンド・ファイルとタブ数
serve status --json # 起動中・停止中の状態を JSON で取得
serve status --grep report # ファイル名・URL・公開元パスの部分一致で絞り込む
serve status -g report -j # --grep report --json と同じ
serve reload      # 接続中の全ページをリロード
serve restart     # ファイル・URL・設定を引き継いで現在のバイナリで再起動
serve stop        # サーバー全体を終了
serve stop pitchfork # /pitchfork/ 配下だけ公開解除（pitchfork/ でも同じ）
serve stop --id g-0123abcd # 公開グループを ID で解除（ルート直下も対象）
```

既定 URL は `http://localhost:8787/a.html` です。同じファイルを再指定すると
URL を再利用してブラウザで開きます。`status` などと同じ名前のファイルは `./status` のように指定します。

## オプション

オプションは入力の前後どちらにも指定できます。
短縮形は `-g`（`--grep`）、`-j`（`--json`）、`-p`（`--port`）、`-h`（ヘルプ）です。

```bash
serve --no-open a.html                         # URL 表示のみ
serve --exit-on-close a.html                   # 全タブ切断後、30秒で終了
serve --exit-on-close --idle-timeout 10s a.html # 猶予を変更（初回起動時）
SERVE_PORT=9000 serve a.html                   # ポート変更
SERVE_PORT=9000 serve status
SERVE_PORT=9000 serve stop
serve --port 9000 a.html                       # 環境変数より優先
serve -p 9000 a.html                           # --port と同じ
serve docs/ --only html,csv                    # HTML と CSV だけ登録
serve docs/ --html --csv                       # 上と同じ
serve docs/ --exclude --json                   # JSON を登録対象から除外
serve docs/ --exclude=json,csv                 # JSON と CSV を除外
serve docs/ --only html,csv --exclude --csv    # HTML のみ
serve docs/ --ignore json                     # JSON 以外を登録
serve docs/ --ignore json,csv                 # JSON と CSV を除外
serve docs/ --only html,csv --ignore csv       # HTML のみ
```

サーバーはポートごとに独立します。`stop` / `reload` は指定ポートの全ファイルが対象です。
`--exit-on-close` は起動済みサーバーにも有効化でき、全ファイルに適用されます。
猶予時間の変更・自動終了の無効化には、一度 `stop` して起動し直してください。

形式は `html`（`.htm` も含む）、`md`（`.markdown` も含む）、`json`、`csv` です。
`--html`、`--md` / `--markdown`、`--json`、`--csv` は複数指定できます。
`--exclude` を付けると形式フラグを除外指定として扱います。`--only` の選択と除外を組み合わせることもできます。
`--ignore json,csv` は `--only` の反対として形式名を直接指定する除外オプションです。
`--html --csv --ignore json` のように組み合わせても、形式フラグの意味は選択のままです。
`serve status --json` の `--json` は従来どおり状態の JSON 出力です。
フィルターはサイドバーへの新規登録に適用します。既存の公開を絞り直す場合は、そのグループを停止して再登録してください。
HTML が参照する JSON / CSV などのアセットは、フィルターに関係なく引き続き取得できます。

## 配信とリロード

- `Cmd+K`（または `Ctrl+K`）で自作の検索パレットを開きます。ファイル名・URL パスを検索し、
  上下キーで選択、Enter で開きます。Esc で閉じます。サイドバーを閉じていても使えます。
  スペース区切りの AND 検索、日本語、大文字・小文字を区別しない検索に対応します。
  同じ一致箇所を複数の語で重複利用せず、ファイル名の語頭一致を優先します。
  例えば `pitchfork fork` は `pitchfork` だけに一致するファイルを除き、`FORK_SAFETY.md` などを上位に表示します。
- `http://localhost:8787/` はポータルです。ファイルを自動で開かず、サイドバーから選べます。
  ポータルではサイドバーを開いて表示します。ヘッダーの `serve` を押すとポータルへ戻れます。
  ポータルの配色も保存済みのテーマに合わせます。
- `/pitchfork` と `/pitchfork/` はどちらもフォルダの目次を開きます（末尾 `/` 付きへ統一）。
  子フォルダにも目次があり、目次のフォルダはサイドバーで自動展開します。
  サイドバーのフォルダ行にある `↗` からも目次へ移動できます。追加・削除の結果は目次にも反映します。
  `serve a.html --as hoge` のような単一ファイルも `/hoge/a.html` で表示し、`/hoge/` は目次になります。
  旧版のファイル名なし URL で登録していたファイルは、`serve restart` 時にファイル名付きへ移行します。
- ページ左側のサイドバーから、登録済みファイルを同じタブで切り替えられます。
  URL のフォルダ構造に沿ったツリー表示で、フォルダはクリックやキーボードで折り畳めます。
  行にはファイル名だけを表示し、フルパスはマウスを重ねると確認できます。
  開閉状態を保存し、現在のファイルの親フォルダは移動時に自動で展開します。
  後から追加したファイルも自動反映します。
  `Ctrl+B` または開閉ボタンで表示を切り替えます。開閉状態は同じタブでの移動・リロード後も維持します。
- サイドバーは既定でダークテーマです。ヘッダーの太陽 / 月ボタンでライト / ダークを切り替えられます。
  右端をドラッグすると幅を調整できます。境界にフォーカスして左右キーでも調整できます。
  220px 以下ではテーマ切り替えアイコンを隠します。
  幅（通常 160〜640px、狭い画面では画面幅に制限）とテーマは `localStorage` に保存し、
  次回起動・別タブでも復元します。保存設定は同じホスト・ポートで共有します。
- 画面右上の「通常 / 広め」で本文の横幅を切り替えられます。「広め」は本文とその外側のコンテナの
  幅制限を外し、「通常」は元のページのレイアウトに戻します。設定は全ページ共通で `localStorage` に保存し、
  ページ移動・再読み込み後も維持します。同じホスト・ポートの別タブにも反映します。
- 最初のディレクトリは `/`、別ディレクトリは追加順に `/2/`、`/3/` … に割り当てます。
  同名ファイルでも衝突せず、同じディレクトリのファイルは同じ URL 接頭辞を使います。
- JS / CSS / 画像やリンクを動かすため、登録したファイルのあるディレクトリ内は配信対象です。
  ディレクトリ一覧は表示せず、親ディレクトリや配信範囲外へのシンボリックリンクは配信しません。
  最初のディレクトリ内の `2/` などは、追加ディレクトリの接頭辞と重なるとアクセスできなくなります。
- HTML は JavaScript をそのまま実行します。Markdown は GFM（表・チェックリストなど）、
  見出し ID、埋め込み HTML に対応し、標準スタイルを付けます。自分で信頼するファイルのプレビュー用です。
- 毎回ディスクから読み、ブラウザの通常リロードでも最新内容を表示します。ファイルの変更監視はしません。
- `serve reload` / `serve restart` は削除済みファイルを登録から外し、空になった公開フォルダも整理します。
  削除されたページ・空になった目次を開いていたタブはポータルへ戻ります。
  公開元ディレクトリごと削除した場合も、残っているファイルを引き継いで再起動します。
- HTML に通知用スクリプトを挿入します。`serve reload` は Server-Sent Events 経由でブラウザへ通知します。
  HTML 側の CSP がインラインスクリプトや接続を禁止している場合、手動リロードはできますが、
  サイドバー・全体リロード・タブ検知は動作しません。
- タブ数は通知接続数です。全切断後の猶予により、通常のリロードで即終了しないようにしています。
  ブラウザが一度も接続しない場合も猶予後に終了します。スリープや接続中断でも終了する場合があります。
- 待受は `127.0.0.1` のみです。操作用 API はユーザー専用の Unix ソケットを使います。

状態・ログは macOS の `~/Library/Caches/dotfiles-serve/<port>/` に置きます。
`SERVE_STATE_DIR` で保存先を変更できます。起動失敗時は配下の `server.log` を参照してください。
登録情報は終了時に破棄されます。

## ディレクトリ・複数入力・公開先

`serve docs/` はサブフォルダの HTML / Markdown / JSON / CSV も一覧に追加します。
最初に登録した場合、`docs/guide/start.md` は `/guide/start.md` になり、相対リンクと画像などの階層も維持します。
ディレクトリ内のシンボリックリンクは再帰登録しません。

`serve docs/*` は通常のシェル展開を利用します。複数入力では JS / CSS / 画像などを一覧登録から除外しますが、
HTML から参照するアセットとして配信します。CLI 自体は引用符付きのワイルドカードを展開しません。
ディレクトリまたは複数入力ではポータルを1タブだけ開き、ファイル単体ではそのファイルを開きます。

公開先は `--as pitchfork`（または `--as pitchfork/`）で明示できます。入力の前・後どちらにも指定できます。
最後が存在しない拡張子なしのパスなら、`serve docs/* pitchfork` のような省略記法も使えます。
最後が実在するフォルダで入力と公開先が曖昧な場合は、末尾 `/` の有無によらずエラーにします。
公開先なら `--as`、すべて入力なら `serve -- <入力...>` で明示してください。
複数入力に公開先を付けると、共通のディレクトリを基準に階層を維持します。

```bash
serve a.html hoge/         # http://localhost:8787/hoge/a.html
serve docs/ preview/docs/  # http://localhost:8787/preview/docs/guide/start.md など
serve docs/* pitchfork/   # http://localhost:8787/pitchfork/guide/start.md など
serve docs/* pitchfork    # pitchfork が存在しなければ上と同じ
serve docs/* --as pitchfork # pitchfork が実在しても公開先として扱う
serve a.html b.md          # 2ファイルを登録してポータルを開く
serve -- a.html ./other/   # ファイルとディレクトリを両方入力として登録
```

公開先 `/` はポータル用です。異なるディレクトリが使用している公開先は上書きせずエラーにします。
公開先・ディレクトリ構造は `serve restart` 後も維持します。

`serve stop pitchfork` と `serve stop pitchfork/` は同じです。指定はローカルのパスではなく URL のフォルダ名で、
その配下の一覧・HTML・アセットの公開を解除します。ほかのファイルとサーバーは維持します。
解除したページを開いていたタブはポータルへ戻ります。もう一度登録すると公開を再開できます。
引数なしの `serve stop` は従来どおりサーバー全体を終了します。

`serve status` は各公開グループの停止コマンドを表示します。ID は見出しに重複表示せず、
必要な場合だけ `停止: serve stop --id g-...` の形で表示するので、そのコマンドをコピーして使えます。
ID を個別に取得する場合は `serve status --json` の `groups[].id` を参照してください。
各ファイル行は状態の横に完全な URL を表示します。ターミナルのリンク機能からそのまま開けます。
`--grep report` は大文字・小文字を区別しない部分一致で、ファイル名・公開 URL・公開元パスを検索します。
一致しないファイルと空のグループを非表示にし、`--json` とも併用できます。
表示だけの絞り込みなので、停止コマンドは引き続きグループ全体を対象にします。
`serve stop --id <ID>` はそのグループだけを解除し、ルート直下 `/` のファイルにも使えます。
ID は公開先と公開元から決まるため、同じグループでは再起動後も変わりません。

## JSON / CSV Viewer

外部ライブラリや CDN を使わず、ブラウザでファイルを直接開いたときだけ Viewer を表示します。
サイドバー・検索パレット・テーマ切り替え・リロードに対応します。

- JSON: 数値やキー順を保った整形表示。読み取りは最大 1 MiB、表示は先頭 256 KiB までです。
  深い階層や整形で膨らむデータは整形を省略します。不正な JSON も元の内容を確認できます。
- CSV: UTF-8（BOM 付きも可）、引用符内のカンマ・改行に対応します。先頭行を固定ヘッダーにします。
  最大 1 MiB・500 データ行・50 列で、長いセルも省略します。大きな表の全件描画はしません。
- Viewer の「元ファイルを保存」で完全なファイルを取得できます。
  `?raw=1` は元データ、`?view=1` は Viewer の明示指定です。
- HTML からの通常の `fetch()` や `Accept: application/json` には元データを返します。
  Viewer 用 HTML へ変えて JSON の読み込みを壊さないようにしています。

## ビルド後の更新

```bash
./src/tools/build.sh build serve
serve restart
```

`restart` は新しいバイナリでサーバーを起動し直します。登録ファイルと URL、
自動終了設定を引き継ぎ、開いているタブは再接続時に自動でリロードします。
`reload` はサーバーを再起動せず、ページだけを更新します。
再起動に失敗した場合は、表示される復元情報ファイルと `server.log` を確認してください。

`serve status --json`（または `serve --json status`）は `running`、`pid`、`port`、
`exit_on_close`、`idle_timeout`、`groups`、`pages` を返します。`groups` には公開先 `prefix`、
公開元 `source`、公開 ID `id`、ファイル数 `files`、タブ数 `tabs`、停止コマンド `stop_command` が入ります。
`pages` にはファイルごとの `path`、`url`、`route`、所属先 `group`、`tabs`、`state` が入ります。
ルート直下 `/` の `stop_command` は `serve stop --id <ID>` になります。停止中も正常終了し、
`running: false`、`pid: 0`、`pages: []` を返します。

## 開発

```bash
./src/tools/build.sh test serve
```
