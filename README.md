# CyberChefGO (web page)

> **[GCHQ CyberChef](https://github.com/gchq/CyberChef) の非公式版です。** 個人による再実装で、GCHQ とは関係ありません。
> 本家: [アプリ](https://gchq.github.io/CyberChef/) / [ソース](https://github.com/gchq/CyberChef)

| 版 | 使い方 | ソース |
|---|---|---|
| Webページ版 | [ブラウザで開く](https://arts-night.github.io/CyberChefGO/)（サーバー不要、入力は外へ送信されません） | [`pages`](https://github.com/ARTS-Night/CyberChefGO/tree/pages) ブランチ |
| デスクトップ版（Windows / Linux） | [リリースからダウンロード](https://github.com/ARTS-Night/CyberChefGO/releases) | [`gui`](https://github.com/ARTS-Night/CyberChefGO/tree/gui) ブランチ |
| ローカルサーバー版 | ソースからビルド | [`main`](https://github.com/ARTS-Night/CyberChefGO/tree/main) ブランチ |

The core CyberChef workflow as a static web page: the **Operations / Recipe / Input / Output** layout, a small TypeScript frontend, and a Go engine compiled to WebAssembly. There is no server; everything runs in your browser.

## Status

This is a working v0.2 implementation: nearly all official operations, but not a pixel-for-pixel CyberChef clone.

- 508 operation entries are catalogued (the official names plus a few aliases).
- 506 are implemented; 2 are not: Optical Character Recognition (placeholder only) and Snefru (OPERATIONS.md has the current, generated list). The operations are written with the Go standard library only: no third-party modules.
- `SHA256` and `SHA512` are CyberChefGO convenience aliases for fixed-size `SHA2`.
- See [OPERATIONS.md](OPERATIONS.md) for the generated status matrix (`go run ./tools/genops`) and compatibility notes.
- See [DESIGN.md](DESIGN.md) for verified upstream research, architecture, and deliberate deviations.

## Build

Needs Go 1.23 or later and Node.js 20 or later.

```sh
cd web
npm install --no-package-lock
npm run build     # writes ../dist/site
npm test
```

`dist/site` is the whole site: put it on any static host, including under a sub-path. It must be served over HTTP(S); opening `index.html` as a file does not work.

## How it works

- `web/src/api.ts` talks to a Web Worker, so a long bake does not freeze the page. Cancelling a bake, or passing 60 seconds, restarts the worker.
- `web/worker/memfs.js` is an in-memory file system for the engine's temporary files. Nothing is written to disk.
- Loaded files and the latest output are held by the page.

## Security

- The page's Content Security Policy only allows requests to its own site, so your input cannot be sent elsewhere, even by a shared recipe link. **Operations that make network requests (such as HTTP Request) therefore fail.**
- Rendered HTML output is shown in a sandboxed frame.
- A static host usually cannot send `X-Frame-Options`, so other sites can embed the page.

## Known limitations

- A few operations are implemented as documented subsets (for example XPath, Jsonata, PGP, Magic, Parse User Agent); OCR and Snefru are not implemented; JavaScript Beautify and JavaScript Parser are best-effort subsets. See OPERATIONS.md.
- Regex uses Go RE2, not XRegExp. Lookahead, backreferences, recursion, and XRegExp-specific syntax are unsupported.
- `Regular expression` outputs a plain `offset<TAB>match` list, not official HTML highlights.
- `JSON Beautify` with `Sort Object Keys` re-encodes through Go's JSON encoder; key order and number formatting may differ from official CyberChef.
- `URL Decode` fallback behavior differs from the official operation; `Gzip` filename/comment options and Zlib Inflate buffer-tuning options are accepted but ignored.
- No multi-input tabs, theme editor, syntax highlighting, byte-highlight linkage, full deep-link synchronization, or pixel-perfect official appearance.
- Large inputs are limited by browser memory; the 256 MiB limit has not been tested in a browser.
- The engine is about 21 MB (5 MB compressed) on first load.

## Repository layout

```text
cmd/wasm/              the engine's entry point in the browser
internal/webbake/      one bake: bytes in, bytes out
internal/engine/       registry, streams, recipe executor, limits, temp store
internal/ops/          implemented operations and unsupported stubs
internal/catalog/      generated official operation snapshot
web/src/               vanilla TypeScript UI
web/worker/            Web Worker and in-memory file system
tools/                 catalog generation from the official Categories.json
```

## Attribution

Operation names, categories, and descriptions were researched from GCHQ CyberChef, which is Apache-2.0 licensed Crown Copyright. No official JavaScript, CSS, or fonts are bundled, and the builds contain no official images; the source tree includes two CyberChef QR test images used only by tests. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## ライセンス

[Apache License 2.0](LICENSE)（本家 CyberChef と同じライセンス）です。Copyright 2026 ARTS-Night。
CyberChef 由来の内容と利用ライブラリのライセンスは [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) を参照してください。
