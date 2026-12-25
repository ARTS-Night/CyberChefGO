# CyberChefGO（Webページ版）

> **[GCHQ CyberChef](https://github.com/gchq/CyberChef) の非公式版です。** 個人による再実装で、GCHQ とは関係ありません。
> 本家: [アプリ](https://gchq.github.io/CyberChef/) / [ソース](https://github.com/gchq/CyberChef)

| 版 | 使い方 | ソース |
|---|---|---|
| Webページ版 | [ブラウザで開く](https://arts-night.github.io/CyberChefGO/)（サーバー不要、処理はブラウザ内で完結。通信する操作を BAKE! したときだけ外へ送ります） | [`pages`](https://github.com/ARTS-Night/CyberChefGO/tree/pages) ブランチ |
| デスクトップ版（Windows / Linux） | [リリースからダウンロード](https://github.com/ARTS-Night/CyberChefGO/releases) | [`main`](https://github.com/ARTS-Night/CyberChefGO/tree/main) ブランチ |
| ローカルサーバー版 | ソースからビルド | [`server`](https://github.com/ARTS-Night/CyberChefGO/tree/server) ブランチ |

CyberChef の基本的な使い方を、静的なWebページにしたものです。**Operations / Recipe / Input / Output** の配置、小さな TypeScript の画面、WebAssembly にコンパイルした Go のエンジンでできています。サーバーはなく、すべてブラウザの中で動きます。

## 状況

v0.2 系の実装で、実際に使えます。公式の操作はほぼそろっていますが、CyberChef を画素単位で再現したものではありません。

- 操作は508件を掲載しています（公式の名前と、いくつかの別名）。
- 508件すべてを実装しています（最新の自動生成一覧は OPERATIONS.md）。`Optical Character Recognition` 以外の操作は Go の標準ライブラリだけで書いています。OCR は本家と同じ Tesseract.js（英語のみ）で、使うときに初回だけ約16 MBを読み込みます。
- `SHA256` と `SHA512` は、長さを固定した `SHA2` の、CyberChefGO 独自の別名です。
- 対応状況の一覧と互換性の注意は [OPERATIONS.md](OPERATIONS.md)（`go run ./tools/genops` で生成）にあります。
- 本家の調査結果、設計、意図的に変えた点は [DESIGN.md](DESIGN.md) にあります。

## ビルド

Go 1.26.12以上と Node.js 20以上が必要です。

```sh
cd web
npm ci
npm run build     # ../dist/site に出力
npm test
```

`dist/site` がサイトの全体です。サブパスを含め、どの静的ホスティングにも置けます。HTTP(S) で配信する必要があり、`index.html` をファイルとして直接開いても動きません。

## 仕組み

- `web/src/api.ts` が Web Worker とやり取りするので、長い処理でも画面は固まりません。Stop で処理を中止すると、Worker を再起動します。
- `web/worker/memfs.js` は、エンジンの一時ファイル用のメモリ上のファイルシステムです。ディスクには何も書きません。
- 読み込んだファイルと直近の出力は、ページが保持します。

## セキュリティ

- 処理はブラウザの中で行います。例外は `HTTP request` と `DNS over HTTPS` で、本家と同じく指定した相手へ入力を送ります。
- この2つは Auto Bake では実行せず、**BAKE!** を押したときだけ実行します。**知らない人のレシピは、内容を確かめてから BAKE! してください。** 相手がブラウザからのアクセス（CORS）を許可していないと、応答は読めません。
- HTML の出力は、サンドボックス化したフレームに表示します。
- 静的ホスティングは通常 `X-Frame-Options` を送れないため、他のサイトがこのページを埋め込むことはできます。

## 既知の制限

- 一部の操作は、範囲を明記した部分実装です（XPath、Jsonata、PGP、Magic、Parse User Agent など）。JavaScript Beautify と JavaScript Parser は可能な範囲の部分実装です。OPERATIONS.md を参照してください。
- 正規表現は XRegExp ではなく Go の RE2 です。先読み・後読み、後方参照、再帰、XRegExp 独自の構文は使えません。
- `Regular expression` の出力は `offset<TAB>match` の単純な一覧で、本家のHTMLハイライトではありません。
- `Sort Object Keys` を指定した `JSON Beautify` は、Go の JSON エンコーダで組み直します。キーの順序や数値の書式が本家と異なる場合があります。
- `URL Decode` の代替処理は本家と異なります。`Gzip` のファイル名・コメントと、Zlib Inflate のバッファ調整の指定は、受け付けますが無視します。
- 複数入力のタブ、テーマ編集、構文の色分け、バイト位置の連動ハイライト、ディープリンクの完全な同期はありません。見た目も本家と完全には一致しません。
- 入力、出力、処理時間に上限はありません。大きいデータは時間がかかっても処理します。ただしブラウザのメモリを超える処理ではタブが落ちます。長い処理は Stop で止められます。
- 初回の読み込みで、エンジンは約21 MB（圧縮時5 MB）です。

## リポジトリの構成

```text
cmd/wasm/              ブラウザ内のエンジンの入口
internal/webbake/      1回の処理（バイト列を入れてバイト列を返す）
internal/engine/       操作の登録、ストリーム、レシピ実行、一時ファイル
internal/ops/          実装済みの操作と未対応の枠
internal/catalog/      公式の操作一覧から生成したデータ
web/src/               フレームワークなしの TypeScript の画面
web/worker/            Web Worker とメモリ上のファイルシステム
tools/                 公式の Categories.json から一覧を生成
```

## ライセンス

[Apache License 2.0](LICENSE)（本家 CyberChef と同じライセンス）です。Copyright 2026 ARTS-Night。

操作名、分類、説明文は GCHQ CyberChef（Apache-2.0、Crown Copyright）を参考にしています。公式の JavaScript、CSS、フォントは同梱していません。配布するビルドに公式の画像は含まれませんが、ソースにはテスト専用の CyberChef の QR テスト画像が2枚あります。CyberChef 由来の内容と利用ライブラリのライセンスは [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) を参照してください。
