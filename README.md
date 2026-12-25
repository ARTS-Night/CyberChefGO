# CyberChefGO

> **[GCHQ CyberChef](https://github.com/gchq/CyberChef) の非公式版です。** 個人による再実装で、GCHQ とは関係ありません。
> 本家: [アプリ](https://gchq.github.io/CyberChef/) / [ソース](https://github.com/gchq/CyberChef)

| 版 | 使い方 | ソース |
|---|---|---|
| Webページ版 | [ブラウザで開く](https://arts-night.github.io/CyberChefGO/)（サーバー不要、処理はブラウザ内で完結。通信する操作を BAKE! したときだけ外へ送ります） | [`pages`](https://github.com/ARTS-Night/CyberChefGO/tree/pages) ブランチ |
| デスクトップ版（Windows / Linux） | [リリースからダウンロード](https://github.com/ARTS-Night/CyberChefGO/releases) | [`main`](https://github.com/ARTS-Night/CyberChefGO/tree/main) ブランチ |
| ローカルサーバー版 | ソースからビルド | [`server`](https://github.com/ARTS-Night/CyberChefGO/tree/server) ブランチ |

CyberChef の基本的な使い方を再実装した、手元で動かすための省メモリな単体バイナリです。おなじみの **Operations / Recipe / Input / Output** の配置を保ちつつ、公式のWebアプリは同梱せず、小さな TypeScript の画面と、ストリーム処理をする Go のバックエンドで作っています。

画面は実行ファイルに埋め込んだファイルから配信します。実行時に Node.js、Python、ブラウザ拡張は必要ありません。

## 状況

v0.2 系の実装で、実際に使えます。公式の操作はほぼそろっていますが、CyberChef を画素単位で再現したものではありません。

- 操作は508件を掲載しています（公式の名前と、いくつかの別名）。
- 508件すべてを実装しています（最新の自動生成一覧は OPERATIONS.md）。すべて Go の標準ライブラリだけで書いていて、外部モジュールはありません。
- `SHA256` と `SHA512` は、長さを固定した `SHA2` の、CyberChefGO 独自の別名です。
- 対応状況の一覧と互換性の注意は [OPERATIONS.md](OPERATIONS.md)（`go run ./tools/genops` で生成）にあります。
- 本家の調査結果、設計、意図的に変えた点は [DESIGN.md](DESIGN.md) にあります。

## はじめ方

### ソースからビルド

リポジトリのルートで実行してください。必要なのは **Go 1.26.12以上** です。ビルド済みのフロントエンドは `webassets/dist` に含まれているため、通常のビルドにはNode.jsは不要です。

ビルドスクリプトを引数なしで実行すると、WindowsかLinuxを選べます。成果物は `dist/` に作成されます。

Windows（PowerShell）：

```powershell
.\build.ps1                 # 対話形式で選択
.\build.ps1 windows         # dist/cyberchefgo-windows-amd64.exe
.\build.ps1 linux           # dist/cyberchefgo-linux-amd64
.\build.ps1 linux arm64     # dist/cyberchefgo-linux-arm64
```

Linux（シェル）：

```sh
./build.sh                  # 対話形式で選択
./build.sh linux            # dist/cyberchefgo-linux-amd64
./build.sh windows          # dist/cyberchefgo-windows-amd64.exe
./build.sh linux arm64      # dist/cyberchefgo-linux-arm64
```

スクリプトはターゲットに応じて `GOOS`、`GOARCH`、`CGO_ENABLED=0` を設定し、単体バイナリをビルドします。既定のCPUアーキテクチャは `amd64`、選択肢は `amd64` と `arm64` です。異なるOS向けのクロスコンパイルも可能です。Windows PowerShellの実行ポリシーでスクリプトがブロックされる場合は、`powershell -ExecutionPolicy Bypass -File .\build.ps1 windows` のように実行してください。

生成したWindowsの `.exe` をWindows上で起動するか、LinuxバイナリをLinuxへコピーして実行してください。

```sh
chmod +x dist/cyberchefgo-linux-amd64
./dist/cyberchefgo-linux-amd64 -host 127.0.0.1 -port 8080
```

表示されたURL（通常は `http://127.0.0.1:8080`）をブラウザで開いてください。Windowsでは既定でブラウザを自動起動します。Linuxでは自動起動しません。

#### フロントエンドを変更した場合

Node.js 20以上が必要です。埋め込み用ファイルを再生成してからGoバイナリをビルドしてください。以下はWindows PowerShellとLinuxシェルの両方で使えます。

```sh
cd web
npm ci
npm run check
npm test
npm run build     # ../webassets/dist を更新
cd ..
```

その後、上記のビルドスクリプトを実行してください。

### 起動オプション

| オプション | 既定値 | 意味 |
|---|---:|---|
| `-host` | `127.0.0.1` | 待ち受けアドレス。ループバック以外は拒否します。 |
| `-port` | `8080` | 待ち受けポート。 |
| `-open` | `true` | Windows で既定のブラウザを開きます。他のOSでは無視します。 |

一時ファイルは `os.TempDir()/cyberchefgo-*` の専用ディレクトリに書きます。終了時に削除し、動かし続けている場合も30分で期限切れにします。

## 画面の操作

1. 左の列で操作を探し、ダブルクリックかドラッグでレシピに追加します。検索欄で Enter を押すと、選択中か先頭の結果を追加します。
2. 中央の列で、ステップの有効・無効、複製、並べ替え、ブレークポイントを設定します。
3. 右上の欄に入力するか、ファイルを読み込むかドロップします。
4. **Bake!** を押すか、**Auto Bake** をオンにするか、**Step** で選んだ操作の後で止めます。
5. 右下の欄から、出力をコピー、保存、または入力へ戻します。

引数の入力欄は Go の操作定義から生成しています。操作ごとの画面のコードはありません。

## HTTP API

すべてのリクエストはループバックの `Host` が必要です。`Origin` ヘッダーがある場合もループバックに限ります。

| メソッド | パス | 用途 |
|---|---|---|
| `GET` | `/api/health` | 稼働確認とバージョン。 |
| `GET` | `/api/meta` | 操作、引数、分類、上限。 |
| `POST` | `/api/bake` | レシピを実行。 |
| `POST` | `/api/upload` | multipart の `file` フィールド。`{id,size,name}` を返します。 |
| `GET` | `/api/output/{id}` | 出力の全体をダウンロード。 |
| `DELETE` | `/api/upload/{id}` | アップロードしたファイルを削除。 |
| `GET` | `/api/stats` | 診断用の Go のヒープと goroutine の数値。 |

リクエストの例：

```json
{
  "jobId": "example",
  "source": { "kind": "text", "text": "hello" },
  "recipe": [{ "id": "To_Base64" }],
  "previewBytes": 262144
}
```

レスポンスの主な項目の例：

```json
{
  "ok": true,
  "outputId": "...",
  "size": 8,
  "preview": "aGVsbG8=",
  "previewB64": "YUdWc2JHOD0=",
  "previewTruncated": false,
  "inputSize": 5,
  "durationMs": 3,
  "stoppedAt": 0
}
```

ファイルを入力にする場合は、先にアップロードしてから `{"kind":"file","id":"<upload id>"}` を指定します。`/api/bake` は上限つきのプレビューだけを返すので、全体は必ず `/api/output/{id}` から取得してください。

同時に実行する処理は1つだけです。画面は古いリクエストをすぐに中止し、古い世代の応答を無視します。処理時間に上限はなく、Stop で中止できます。

## メモリの使い方

- 操作のパイプラインは `io.Reader` でつながり、32 KiB の固定バッファを使います。
- `PipeTransform` は 32 KiB のバッファ付き書き込みを加え、1バイトずつ処理する操作が毎回パイプの受け渡しで止まらないようにします。
- 出力は必ず一時ファイルに書き出します。ブラウザにはプレビューだけを渡します（既定 256 KiB、最大 1 MiB）。
- Find/Replace と正規表現の操作は、仕様上、入力全体を処理する必要があります。これらは一時ファイルに書き出してから、全体を読み込みます。
- Auto Bake は 300 ms 待ってから実行し、サーバーが示す入力上限 4 MiB を超えると一時停止します。入力全体を読む操作が有効な場合は 256 KiB を超えると停止します。理由は出力の状態欄に表示し、手動の Bake は使えます。

### 測定結果

Windows 11 Pro、Go 1.27.4、手元でビルドした `cyberchefgo.exe` で測定しました。各リクエスト中にプロセスのワーキングセットを20 msごとに記録し、Go のヒープは完了後に `/api/stats` から取得しています。1回ずつの観測値で、性能の保証や比較ベンチマークではありません。

| 条件 | 入力 / 出力 | 最大ワーキングセット | 完了後のGoヒープ | 時間 |
|---|---|---:|---:|---:|
| 64 MiB の multipart アップロード | 64 MiB を一時ファイルに保存 | 9.41 MiB | 0.98 MiB | 未記録 |
| アップロードしたファイルに `To_Base64` | 64 MiB → 85.33 MiB | 17.2 MiB | 1.55 MiB | 2,413 ms |
| `Find_/_Replace`（全体を読み込む） | 16 MiB → 16 MiB | 40.33 MiB | 28.36 MiB | 141 ms |

ストリーム処理の使用量は、入力サイズよりずっと小さく収まります。全体を読み込む条件は意図した例外で、CyberChef の置換の挙動を保つために入力全体をメモリに読みます。

## テストと CI

手元で確認した内容：

```text
gofmt -l .            出力なし
go vet ./...          PASS
go test ./...         PASS（エンジン、506操作、HTTP API とジョブ管理）
npm run check         PASS
npm test --prefix web PASS (5/5)
exe (build.ps1)       12.3 MiB。/api/health、/api/meta（508操作、506対応）、bake SGVsbG8= -> From Base64 -> To Hex = 48656c6c6f、画面の配信 (HTTP 200)
npm run build         PASS
```

`build.ps1` でビルドした Windows の `.exe` を起動して HTTP で確認し、画面は Playwright で操作しました（15/15 の確認と、対応する全操作の簡易実行で panic なし）。それ以前の通し確認では、稼働確認、メタデータ、テキストの処理、multipart アップロード、ファイル入力の処理、出力のダウンロード、統計、外部の `Host` の拒否、制御フローのエラー応答を確認しています。

GitHub Actions（このブランチ）：

- `.github/workflows/ci.yml`: gofmt、vet、Go のテスト、TypeScript の型検査、画面のテスト、画面のビルド、Windows/Linux のビルド。
- `.github/workflows/release.yml`: `v*` タグでのみ実行します。Linux と Windows の実行ファイルをビルドし、`SHA256SUMS` を作り、リポジトリ変数 `ENABLE_ATTESTATION` が `true` ならビルドの来歴証明を付けて、GitHub のリリースを公開します。

## セキュリティと上限

- 既定でループバックだけを待ち受け、ループバック以外の `-host` を拒否します。
- ループバック以外の `Host` と `Origin` ヘッダーを拒否します。
- 厳しい CSP（`default-src 'self'`）を使い、バックエンドも画面も外部と通信しません。
- アクセスログはありません。入力、鍵、レシピ、結果は記録しません。
- 入力、出力、処理時間、圧縮展開に上限はありません（レシピは 256 ステップまで）。PC のメモリやディスクを超える処理では落ちることがあります。他人のレシピやファイルを開くときは注意してください。
- 一時ファイルは本人だけが読める権限で作り、終了時や期限切れで削除します。

## 既知の制限

- 一部の操作は、範囲を明記した部分実装です（XPath、Jsonata、PGP、Magic、Parse User Agent など）。`Optical Character Recognition` には Tesseract の別途インストール（英語データ込み）が必要です。`HTTP request` と `DNS over HTTPS` は、Auto Bake では実行せず、**BAKE!** を押したときだけ実行します。JavaScript Beautify と JavaScript Parser は可能な範囲の部分実装です。OPERATIONS.md を参照してください。
- 正規表現は XRegExp ではなく Go の RE2 です。先読み・後読み、後方参照、再帰、XRegExp 独自の構文は使えません。
- `Regular expression` の出力は `offset<TAB>match` の単純な一覧で、本家のHTMLハイライトではありません。
- `Sort Object Keys` を指定した `JSON Beautify` は、Go の JSON エンコーダで組み直します。キーの順序や数値の書式が本家と異なる場合があります。
- `URL Decode` の代替処理は本家と異なります。`Gzip` のファイル名・コメントと、Zlib Inflate のバッファ調整の指定は、受け付けますが無視します。
- 複数入力のタブ、テーマ編集、構文の色分け、バイト位置の連動ハイライト、ディープリンクの完全な同期はありません。見た目も本家と完全には一致しません。
- ブラウザの自動起動は Windows のみです。他のOSでは URL を表示します。

未確認の挙動を互換とは主張しません。特定の操作に頼る前に [OPERATIONS.md](OPERATIONS.md) を確認してください。

## リポジトリの構成

```text
cmd/cyberchefgo/       実行ファイルの入口とブラウザの起動
internal/engine/       操作の登録、ストリーム、レシピ実行、一時ファイル
internal/ops/          実装済みの操作と未対応の枠
internal/catalog/      公式の操作一覧から生成したデータ
internal/server/       HTTP API とセキュリティの処理
web/src/               フレームワークなしの TypeScript の画面のソース
webassets/dist/        埋め込むビルド済みの画面
tools/                 公式の Categories.json から一覧を生成
```

## ライセンス

[Apache License 2.0](LICENSE)（本家 CyberChef と同じライセンス）です。Copyright 2026 ARTS-Night。

操作名、分類、説明文は GCHQ CyberChef（Apache-2.0、Crown Copyright）を参考にしています。公式の JavaScript、CSS、フォントは同梱していません。配布するビルドに公式の画像は含まれませんが、ソースにはテスト専用の CyberChef の QR テスト画像が2枚あります。CyberChef 由来の内容と利用ライブラリのライセンスは [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) を参照してください。
