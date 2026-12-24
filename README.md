# CyberChefGO（Webページ版）

> **[GCHQ CyberChef](https://github.com/gchq/CyberChef) の非公式版です。** 個人による再実装で、GCHQ とは関係ありません。
> 本家: [アプリ](https://gchq.github.io/CyberChef/) / [ソース](https://github.com/gchq/CyberChef)

| 版 | 使い方 | ソース |
|---|---|---|
| Webページ版 | [ブラウザで開く](https://arts-night.github.io/CyberChefGO/)（サーバー不要、入力は外へ送信されません） | [`pages`](https://github.com/ARTS-Night/CyberChefGO/tree/pages) ブランチ |
| デスクトップ版（Windows / Linux） | [リリースからダウンロード](https://github.com/ARTS-Night/CyberChefGO/releases) | [`main`](https://github.com/ARTS-Night/CyberChefGO/tree/main) ブランチ |
| ローカルサーバー版 | ソースからビルド | [`server`](https://github.com/ARTS-Night/CyberChefGO/tree/server) ブランチ |

CyberChef の基本的な使い方を、静的なWebページにしたものです。**Operations / Recipe / Input / Output** の配置、小さな TypeScript の画面、WebAssembly にコンパイルした Go のエンジンでできています。サーバーはなく、すべてブラウザの中で動きます。

## 状況

v0.2 系の実装で、実際に使えます。公式の操作はほぼそろっていますが、CyberChef を画素単位で再現したものではありません。

- 操作は508件を掲載しています（公式の名前と、いくつかの別名）。
- 506件を実装済みです。未実装の2件は Optical Character Recognition（枠だけ）と Snefru です（最新の自動生成一覧は OPERATIONS.md）。操作は Go の標準ライブラリだけで書いていて、外部モジュールはありません。
- `SHA256` と `SHA512` は、長さを固定した `SHA2` の、CyberChefGO 独自の別名です。
- 対応状況の一覧と互換性の注意は [OPERATIONS.md](OPERATIONS.md)（`go run ./tools/genops` で生成）にあります。
- 本家の調査結果、設計、意図的に変えた点は [DESIGN.md](DESIGN.md) にあります。

## ビルド

Go 1.23以上と Node.js 20以上が必要です。

```sh
cd web
npm install --no-package-lock
npm run build     # ../dist/site に出力
npm test
```

`dist/site` がサイトの全体です。サブパスを含め、どの静的ホスティングにも置けます。HTTP(S) で配信する必要があり、`index.html` をファイルとして直接開いても動きません。

## 仕組み

- `web/src/api.ts` が Web Worker とやり取りするので、長い処理でも画面は固まりません。処理を中止するか60秒を超えると、Worker を再起動します。
- `web/worker/memfs.js` は、エンジンの一時ファイル用のメモリ上のファイルシステムです。ディスクには何も書きません。
- 読み込んだファイルと直近の出力は、ページが保持します。

## セキュリティ

- ページの Content Security Policy は自分のサイトへの通信だけを許可するので、共有されたレシピのリンクからでも、入力が別の場所へ送られることはありません。**そのため、ネットワーク通信をする操作（HTTP Request など）は失敗します。**
- HTML の出力は、サンドボックス化したフレームに表示します。
- 静的ホスティングは通常 `X-Frame-Options` を送れないため、他のサイトがこのページを埋め込むことはできます。

## 既知の制限

- 一部の操作は、範囲を明記した部分実装です（XPath、Jsonata、PGP、Magic、Parse User Agent など）。OCR と Snefru は未実装です。JavaScript Beautify と JavaScript Parser は可能な範囲の部分実装です。OPERATIONS.md を参照してください。
- 正規表現は XRegExp ではなく Go の RE2 です。先読み・後読み、後方参照、再帰、XRegExp 独自の構文は使えません。
- `Regular expression` の出力は `offset<TAB>match` の単純な一覧で、本家のHTMLハイライトではありません。
- `Sort Object Keys` を指定した `JSON Beautify` は、Go の JSON エンコーダで組み直します。キーの順序や数値の書式が本家と異なる場合があります。
- `URL Decode` の代替処理は本家と異なります。`Gzip` のファイル名・コメントと、Zlib Inflate のバッファ調整の指定は、受け付けますが無視します。
- 複数入力のタブ、テーマ編集、構文の色分け、バイト位置の連動ハイライト、ディープリンクの完全な同期はありません。見た目も本家と完全には一致しません。
- 大きな入力はブラウザのメモリに制限されます。256 MiB の上限はブラウザでは未確認です。
- 初回の読み込みで、エンジンは約21 MB（圧縮時5 MB）です。

## リポジトリの構成

```text
cmd/wasm/              ブラウザ内のエンジンの入口
internal/webbake/      1回の処理（バイト列を入れてバイト列を返す）
internal/engine/       操作の登録、ストリーム、レシピ実行、上限、一時ファイル
internal/ops/          実装済みの操作と未対応の枠
internal/catalog/      公式の操作一覧から生成したデータ
web/src/               フレームワークなしの TypeScript の画面
web/worker/            Web Worker とメモリ上のファイルシステム
tools/                 公式の Categories.json から一覧を生成
```

## ライセンス

[Apache License 2.0](LICENSE)（本家 CyberChef と同じライセンス）です。Copyright 2026 ARTS-Night。

操作名、分類、説明文は GCHQ CyberChef（Apache-2.0、Crown Copyright）を参考にしています。公式の JavaScript、CSS、フォントは同梱していません。配布するビルドに公式の画像は含まれませんが、ソースにはテスト専用の CyberChef の QR テスト画像が2枚あります。CyberChef 由来の内容と利用ライブラリのライセンスは [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) を参照してください。
