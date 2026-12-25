# CyberChefGO

> **[GCHQ CyberChef](https://github.com/gchq/CyberChef) の非公式版です。** 個人による再実装で、GCHQ とは関係ありません。
> 本家: [アプリ](https://gchq.github.io/CyberChef/) / [ソース](https://github.com/gchq/CyberChef)

| 版 | 使い方 | ソース |
|---|---|---|
| Webページ版 | [ブラウザで開く](https://arts-night.github.io/CyberChefGO/)（サーバー不要、処理はブラウザ内で完結。通信する操作を BAKE! したときだけ外へ送ります） | [`pages`](https://github.com/ARTS-Night/CyberChefGO/tree/pages) ブランチ |
| デスクトップ版（Windows / Linux） | [リリースからダウンロード](https://github.com/ARTS-Night/CyberChefGO/releases) | [`main`](https://github.com/ARTS-Night/CyberChefGO/tree/main) ブランチ |
| ローカルサーバー版 | ソースからビルド | [`server`](https://github.com/ARTS-Night/CyberChefGO/tree/server) ブランチ |

CyberChef の基本的な使い方を再実装したデスクトップアプリです。Go と [Gio](https://gioui.org) で書いています。おなじみの **Operations / Recipe / Input / Output** の配置を保っています。ブラウザ、Webサーバー、webview は使いません。

## 状況

v0.3 系の実装で、実際に使えます。公式の操作はほぼそろっていますが、CyberChef を画素単位で再現したものではありません。

- 操作は508件を掲載しています（公式の名前と、いくつかの別名）。
- 508件すべてを実装しています（最新の自動生成一覧は OPERATIONS.md）。操作は Go の標準ライブラリだけで書いていて、画面は Gio で作っています。`Optical Character Recognition` は、PCに入れた Tesseract を呼び出します。
- `SHA256` と `SHA512` は、長さを固定した `SHA2` の、CyberChefGO 独自の別名です。
- 対応状況の一覧と互換性の注意は [OPERATIONS.md](OPERATIONS.md)（`go run ./tools/genops` で生成）にあります。
- 本家の調査結果、設計、意図的に変えた点は [DESIGN.md](DESIGN.md) にあります。

## はじめ方

GitHub のリリースから実行ファイルをダウンロードし、`SHA256SUMS` で確認してください。

- **Windows**: `cyberchefgo-windows-amd64.exe` を実行します。
- **Linux**（X11 または Wayland）: `chmod +x cyberchefgo-linux-amd64 && ./cyberchefgo-linux-amd64`。一般的なデスクトップ用ライブラリが必要です（Wayland、X11、xkbcommon、EGL、Xcursor、Xfixes、Vulkan ローダー）。

### ソースからビルド

必要なのは **Go 1.26.12以上** です。成果物は `dist/` に作成されます。

```powershell
.\build.ps1                 # Windows版
```

```sh
./build.sh linux            # Linux版（Linux上で実行）
./build.sh windows          # Windows版（どのOSからでも可）
```

Linux版のビルドには開発用ライブラリが必要です（Debian/Ubuntu）：

```sh
sudo apt-get install gcc pkg-config libwayland-dev libx11-dev libx11-xcb-dev libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libffi-dev libxcursor-dev libxfixes-dev libvulkan-dev
```

## 使い方

1. 左の一覧で操作を探し、ダブルクリックかドラッグでレシピに追加します。
2. Input に入力するか、ファイルを開くか、ウィンドウにドロップします。
3. **BAKE!**（Ctrl+Enter）を押すか、**Auto Bake** をオンのままにするか、**Step** を使います。
4. 出力はコピー、保存、または入力へ戻せます。

Ctrl+F で検索、Ctrl+O で開く、Ctrl+S で保存、Esc でダイアログを閉じます。

## OCR（文字認識）

`Optical Character Recognition` は本家と同じく英語の Tesseract を使います。デスクトップ版では、Tesseract を別途インストールしてください。

- **Windows**: [UB-Mannheim の配布版](https://github.com/UB-Mannheim/tesseract/wiki)
- **Debian / Ubuntu**: `sudo apt install tesseract-ocr tesseract-ocr-eng`

エンジンモードの `Tesseract only` と `Combined` は、旧方式のデータを含む学習データが必要です。

## 通信する操作

`HTTP request` と `DNS over HTTPS` は入力を外部へ送るため、本家と同じく Auto Bake では実行しません。**BAKE!** を押したときだけ実行します。知らない人のレシピは、内容を確かめてから実行してください。

## メモリの使い方

操作のパイプラインは `io.Reader` でつながり、出力は専用の一時ディレクトリに書き出します。このディレクトリは終了時に削除します。大きなデータは、画面には先頭だけを表示します（テキストは64 KiB、Hexは16 KiB）。Save は全体を保存します。

## テスト

```sh
go vet ./...
go test ./...
```

## 既知の制限

- 入力、出力、処理時間に上限はありません。大きいデータは時間がかかっても最後まで処理します（画面には先頭だけを表示し、全体は Save で保存できます）。ただし PC のメモリを超える処理ではアプリが落ちます。長い処理は STOP で止められます。

- 一部の操作は、範囲を明記した部分実装です（XPath、Jsonata、PGP、Magic、Parse User Agent など）。JavaScript Beautify と JavaScript Parser は可能な範囲の部分実装です。OPERATIONS.md を参照してください。
- 正規表現は XRegExp ではなく Go の RE2 です。先読み・後読み、後方参照、再帰、XRegExp 独自の構文は使えません。
- `Regular expression` の出力は `offset<TAB>match` の単純な一覧で、本家のHTMLハイライトではありません。
- `Sort Object Keys` を指定した `JSON Beautify` は、Go の JSON エンコーダで組み直します。キーの順序や数値の書式が本家と異なる場合があります。
- `URL Decode` の代替処理は本家と異なります。`Gzip` のファイル名・コメントと、Zlib Inflate のバッファ調整の指定は、受け付けますが無視します。
- 複数入力のタブ、テーマ編集、構文の色分け、バイト位置の連動ハイライト、ディープリンクの完全な同期はありません。見た目も本家と完全には一致しません。
- HTML表示は簡易版です（文章、表、画像、単純なSVGグラフ）。CSS、スクリプト、PDFには対応しません。
- スクリーンリーダーには対応していません。
- Linux の X11 での日本語入力は、Gio 本体の対応が IBus のみです。Fcitx は未確認です。
- 複数のファイルをドロップした場合、開くのは最初の1つだけです。

## リポジトリの構成

```text
cmd/cyberchefgo/       画面（GUI）
internal/engine/       操作の登録、ストリーム、レシピ実行、一時ファイル
internal/ops/          実装済みの操作と未対応の枠
internal/catalog/      公式の操作一覧から生成したデータ
third_party/typesetting/ go-text/typesetting v0.3.5 に、括弧の多いコードの編集が
                       遅くなる点の修正（bidi/bracket.go）を加えたもの
third_party/gio/       Gio（本家 main の e415f053）に、X11/Wayland のファイル
                       ドロップと、描画中の再描画要求が失われる不具合の修正を追加
tools/                 公式の Categories.json から一覧を生成
```

使っている Gio は非公式の改造版です。変更点は [ARTS-Night/gio](https://github.com/ARTS-Night/gio) にまとめています（[本家との差分](https://github.com/ARTS-Night/gio/compare/main...linux-file-drop)）。

## ライセンス

[Apache License 2.0](LICENSE)（本家 CyberChef と同じライセンス）です。Copyright 2026 ARTS-Night。

操作名、分類、説明文は GCHQ CyberChef（Apache-2.0、Crown Copyright）を参考にしています。公式の JavaScript、CSS、フォントは同梱していません。配布するビルドに公式の画像は含まれませんが、ソースにはテスト専用の CyberChef の QR テスト画像が2枚あります。CyberChef 由来の内容と利用ライブラリのライセンスは [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) を参照してください。
