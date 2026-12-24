# CyberChefGO

> **[GCHQ CyberChef](https://github.com/gchq/CyberChef) の非公式版です。** 個人による再実装で、GCHQ とは関係ありません。
> 本家: [アプリ](https://gchq.github.io/CyberChef/) / [ソース](https://github.com/gchq/CyberChef)

| 版 | 使い方 | ソース |
|---|---|---|
| Webページ版 | [ブラウザで開く](https://arts-night.github.io/CyberChefGO/)（サーバー不要、入力は外へ送信されません） | [`pages`](https://github.com/ARTS-Night/CyberChefGO/tree/pages) ブランチ |
| デスクトップ版（Windows / Linux） | [リリースからダウンロード](https://github.com/ARTS-Night/CyberChefGO/releases) | [`gui`](https://github.com/ARTS-Night/CyberChefGO/tree/gui) ブランチ |
| ローカルサーバー版 | ソースからビルド | [`main`](https://github.com/ARTS-Night/CyberChefGO/tree/main) ブランチ |

A local desktop GUI reimplementation of the core CyberChef workflow, written in Go with [Gio](https://gioui.org). It keeps the familiar **Operations / Recipe / Input / Output** layout. There is no browser, web server or webview.

## Status

This is a working v0.3 implementation: nearly all official operations, but not a pixel-for-pixel CyberChef clone.

- 508 operation entries are catalogued (the official names plus a few aliases).
- 506 are implemented; 2 are not: Optical Character Recognition (placeholder only) and Snefru (OPERATIONS.md has the current, generated list). Operations use the Go standard library only; the GUI uses Gio.
- `SHA256` and `SHA512` are CyberChefGO convenience aliases for fixed-size `SHA2`.
- See [OPERATIONS.md](OPERATIONS.md) for the generated status matrix (`go run ./tools/genops`) and compatibility notes.
- See [DESIGN.md](DESIGN.md) for verified upstream research, architecture, and deliberate deviations.

## Quick start

Download a binary from the GitHub release and verify it with `SHA256SUMS`.

- **Windows**: run `cyberchefgo-windows-amd64.exe`.
- **Linux** (X11 or Wayland): `chmod +x cyberchefgo-linux-amd64 && ./cyberchefgo-linux-amd64`. It needs the usual desktop libraries (Wayland, X11, xkbcommon, EGL, Xcursor, Xfixes, Vulkan loader).

### ソースからビルド

必要なのは **Go 1.26以上** です。成果物は `dist/` に作成されます。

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

## Using it

1. Search or browse operations on the left, then double-click or drag one into the recipe.
2. Type into Input, open a file, or drop one onto the window.
3. Press **BAKE!** (Ctrl+Enter), leave **Auto Bake** on, or use **Step**.
4. Copy, save, or move the output back to input.

Ctrl+F searches, Ctrl+O opens, Ctrl+S saves, Esc closes dialogs.

## Memory design

Operation pipelines are `io.Reader`-based and output is spooled to a private temporary directory, which is removed on exit. The views show only the start of large data (64 KiB as text, 16 KiB as hex); Save writes all of it.

## Tests

```sh
go vet ./...
go test ./...
```

## Known limitations

- A few operations are implemented as documented subsets (for example XPath, Jsonata, PGP, Magic, Parse User Agent); OCR and Snefru are not implemented; JavaScript Beautify and JavaScript Parser are best-effort subsets. See OPERATIONS.md.
- Regex uses Go RE2, not XRegExp. Lookahead, backreferences, recursion, and XRegExp-specific syntax are unsupported.
- `Regular expression` outputs a plain `offset<TAB>match` list, not official HTML highlights.
- `JSON Beautify` with `Sort Object Keys` re-encodes through Go's JSON encoder; key order and number formatting may differ from official CyberChef.
- `URL Decode` fallback behavior differs from the official operation; `Gzip` filename/comment options and Zlib Inflate buffer-tuning options are accepted but ignored.
- No multi-input tabs, theme editor, syntax highlighting, byte-highlight linkage, full deep-link synchronization, or pixel-perfect official appearance.
- The HTML view is simplified: text, tables, images and simple SVG charts. No CSS, scripts or PDF.
- No screen reader support.
- Japanese input on Linux X11 is supported by upstream Gio for IBus only; Fcitx is untested.
- Only the first of several dropped files is opened.

## Repository layout

```text
cmd/cyberchefgo/       the GUI
internal/engine/       registry, streams, recipe executor, limits, temp store
internal/ops/          implemented operations and unsupported stubs
internal/catalog/      generated official operation snapshot
third_party/gio/       Gio (upstream main e415f053) plus X11/Wayland file drops
                       and a fix for redraw requests lost mid-frame
tools/                 catalog generation from the official Categories.json
```

## Attribution

Operation names, categories, and descriptions were researched from GCHQ CyberChef, which is Apache-2.0 licensed Crown Copyright. No official JavaScript, CSS, or fonts are bundled, and the builds contain no official images; the source tree includes two CyberChef QR test images used only by tests. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## ライセンス

[Apache License 2.0](LICENSE)（本家 CyberChef と同じライセンス）です。Copyright 2026 ARTS-Night。
CyberChef 由来の内容と利用ライブラリのライセンスは [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) を参照してください。
