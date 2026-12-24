# CyberChefGO 設計書 (v0.1)

> この `pages` ブランチは WebAssembly 版です。以下の HTTP サーバーに関する記述は `server` ブランチのもので、エンジンとパイプラインの設計は同じです。現在の構成は README を参照してください。

## 1. 調査結果（公式 CyberChef）

### 1.1 確認済み

- 公式 UI: <https://gchq.github.io/CyberChef/>、リポジトリ: <https://github.com/gchq/CyberChef>
- ライセンス: **Apache-2.0 / Crown Copyright**。UI・操作名・説明文は参考資料としてのみ使用し、公式の JS/CSS/画像/フォントは一切同梱しない（独自実装）。
- README 記載の 4 領域: Input（右上）/ Output（右下）/ Operations（左）/ Recipe（中央）。
- `src/web/html/index.html` の構造: `#banner`（Download / Options / About）、`#operations`（`#search` + `#categories` + `#search-results`）、`#recipe`（`#rec-list` + `#controls`: Step / Bake! / Auto Bake）、`#IO`（`#input` / `#output`）。Recipe ツールバーは Hide arguments / Save / Load / Clear、I/O ツールバーは Load file / Clear / Reset layout、Output ツールバーは Save / Copy / Replace input with output / Maximise / Magic。
- `src/core/Recipe.mjs`: recipe 設定は `[{op, args, breakpoint, disabled}]`。各操作中に `dish.get(inputType)` → `op.validateIngredients()` → `op.run()` → `dish.set(output, outputType)`。breakpoint は操作実行前に停止、エラーは OperationError なら Output に文字列として表示、制御フローは state を差し替えて実行位置を変更する。
- `src/core/Operation.mjs`: `name / description / inputType / outputType / args / flowControl / breakpoint / disabled / ingValues`。Ingredient 型は `string / boolean / number / option / editableOption / toggleString / binaryString / text / structured / optionList / ...`。
- `src/core/config/Categories.json`: カテゴリ順と全操作名（Favourites は空の初期カテゴリ）。`src/core/operations/*.mjs` は master 時点で **506 ファイル**。分類・名前の一覧はこの 2 点から生成した（`tools/data/Categories.json` にスナップショットを保存）。
- 初期実装対象の引数既定値は各 Operation のコンストラクタから確認済み（例: From Base64 = Alphabet `A-Za-z0-9+/=` / Remove non-alphabet chars `true` / Strict mode `false`、XOR = Key toggleString / Scheme Standard / Null preserving false、ROT13 = lower true / upper true / numbers false / amount 13、To Hex = Delimiter Space / Bytes per line 0）。

### 1.2 推測（公式コードを全面調査していない部分）

- 公式フロントエンドの Split.js / CodeMirror に相当する実装は、軽量さを優先し独自の CSS + Pointer Events に置き換える。見た目・操作順は参考にするが、外観のピクセル単位の一致は目標にしない。
- パフォーマンス目標（待機 30 MiB / 処理 128 MiB）は「目標」。計測方法と実測値は README に別途記載する。
- 公式の Deep link（`#recipe=...&input=...`）は初版では読み取り専用の簡易対応にとどめる（詳細は OPERATIONS.md）。

## 2. 構成

```
[Browser]  HTML/CSS/Vanilla TS (web/src)  -- build -->  webassets/dist (go:embed)
    |  JSON / multipart
[Go server] 127.0.0.1:8080 (既定)  -- engine --> registry / recipe / ops / temp store
```

- 実行時依存は Go バイナリのみ。Node.js は `npm run build` のときだけ必要。
- 3 カラム（Operations / Recipe / Input+Output）を maintain。余計なアニメーション、装飾は使用しない。
- 操作定義はデータ（Ingredient schema）と Runner に分离し、UI は schema から input を自動生成する。操作ごとの専用 UI は作らない。

## 3. データモデルとパイプライン

- すべてのデータを `[]byte` ストリームとして扱う。文字列 / バイト列 / 構造化データの違いは Ingredient schema の型（`string` / `toggleString(bytes)` / `number` / `boolean` / `structured`）で表現する。
- `engine.Stream` は `io.Reader` と `SizeHint` のみを持ち、前の操作の出力が次の入力になる。必要なときだけ `io.Pipe` で操作を連結する。
- 処理方式は 3 種:
  1. **Stream**: 固定バッファ（32 KiB）で逐次変換（Base64/hex/binary/XOR/ROT13/URL/HTML/hash/gzip/zlib など）。
  2. **Buffer**: 小さな状態のみ保持（Base64 の残余 4 文字、hex の 1 文字など）。
  3. **Materialize**: 正規表現の全体マッチや JSON の並べ替えなど、全体が必要な場合のみ一時ファイルへ spool する。
- 出力は常に一時ファイルへ spool し、ブラウザには先頭 `previewBytes`（既定 256 KiB）だけを返す。全データは `GET /api/output/{id}` でダウンロードする。DOM に巨大テキストを入れない。
- 一時ファイルは `os.TempDir()/cyberchefgo-<pid>-<random>` に `0700` で作成し、ジョブ終了/有効期限（30 分）/プロセス終了時に削除する。
- Auto Bake は 300 ms debounce、`jobId` が同じ古いジョブはキャンセル、同時実行数は 1。入力が 4 MiB 超の場合は Auto Bake を止めて手動 Bake を促す。

### 3.1 互換性を優先してストリーム化しない場合

- 正規表現の `^` / `$` / `.` に改行が絡む場合や `JSON Beautify` のキーソートは全体が必要なため Materialize に切り替える。
- 意味が変わる恐れがある場合はストリーム化せず、該当操作を Buffer/Materialize に分類する（例: `Find / Replace` の Regex モード）。
- 公式と Go の正規表現エンジンは構文が異なる（XRegExp vs RE2）。_non-backtracking_ な構文（先読み/後方参照/再帰）は未対応として明確にエラーにする。

## 4. HTTP API

| Method | Path | 用途 |
|---|---|---|
| GET | `/api/meta` | 操作一覧 + Ingredient schema + 制限値 |
| POST | `/api/bake` | Recipe 実行。`{jobId, source:{kind:"text"|"file",...}, recipe:[...], inputEncoding, previewBytes, stopAfter?}` |
| POST | `/api/upload` | multipart ファイルを一時ファイルへ保存、`{id,size,name}` を返す |
| GET | `/api/output/{id}` | 全バイトをダウンロード |
| DELETE | `/api/upload/{id}` | アップロード済みファイルを破棄 |
| GET | `/api/stats` | Go ヒープ統計（メモリ測定用。入力內容は含まない） |
| GET | `/api/health` | 死活確認 |

- 初期状態は `127.0.0.1` のみ。`-host` 指定時も既定は loopback で、Host/Origin 検証を行う。
- リクエスト上限: JSON 8 MiB / upload 256 MiB / output 512 MiB / bake 60 秒。圧縮展開は比率 100 倍・展開後 512 MiB を上限とする。
- 入力データ、鍵、結果、レシピはログに出さない（アクセスログ自体を出さない）。エラーメ河は操作名と理由のみクライアントへ返す。

## 5. Recipe / 制御フロー

- Step は `{id, args, disabled, breakpoint}`。実行前に registry で解決し、未対応 ID と `flowControl=true` の操作（Fork / Merge / Register / Jump / Label / Conditional Jump / Subsection / Magic など）は **明確なエラー** を返して実行を中断する。無視して次へ進まない。
- `stopAfter` 指定時は指定ステップ実行後に停止し、そこまでの出力を返す（Step ボタン）。Breakpoint も同様にその手前で停止する。
- JSON エクスポートは公式互換の `[{op,args}]`（breakpoint/disabled は付加情報として保持）。インポートは公式形式と独自形式の両方を受け付ける。

## 6. 未実装・既知の制限（初期版）

- 制御フロー（Fork/Merge/Register/Jump/Label/Subsection/Magic）は未実装でエラーになる。
- AES/JWT/証明書/ネットワーク/ファイル/画像解析は未実装（カタログには「unsupported」として表示）。
- 正規表現は RE2 ベースのため先読み・後方参照は不可。XRegExp 拡張構文は未対応。
- `Regular expression` 操作の出力は公式の HTML ハイライトではなく、シンプルな `offset<TAB>一致文字列` 行リスト（互換性ありとは言い切れないため OPERATIONS.md に明記）。
- マルチ Input タブ、Favourites 編集モーダル、Theme、Deep link の完全互換、構文ハイライト、バイトハイライト連動は未実装。
- ブラウザの自動起動は Windows のみ（Linux では URL を標準出力に表示）。

## 7. 開発順序と状況

1. 調査 ✅
2. DESIGN.md / OPERATIONS.md ✅
3. Go engine / registry / temp store ✅
4. Recipe engine / 初期 Operation ✅
5. CyberChef 風 Web UI ✅
6. Stream / メモリ管理 / preview 統合 ✅
7. テスト・メモリ測定（README に実測値） ✅
8. GitHub Actions / README ✅

詳細な対応状況・未検証項目は最終報告で正直に記載する。
