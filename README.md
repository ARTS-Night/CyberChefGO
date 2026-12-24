# CyberChefGO

> **[GCHQ CyberChef](https://github.com/gchq/CyberChef) の非公式版です。** 個人による再実装で、GCHQ とは関係ありません。
> 本家: [アプリ](https://gchq.github.io/CyberChef/) / [ソース](https://github.com/gchq/CyberChef)

| 版 | 使い方 | ソース |
|---|---|---|
| Webページ版 | [ブラウザで開く](https://arts-night.github.io/CyberChefGO/)（サーバー不要、入力は外へ送信されません） | [`pages`](https://github.com/ARTS-Night/CyberChefGO/tree/pages) ブランチ |
| デスクトップ版（Windows / Linux） | [リリースからダウンロード](https://github.com/ARTS-Night/CyberChefGO/releases) | [`gui`](https://github.com/ARTS-Night/CyberChefGO/tree/gui) ブランチ |
| ローカルサーバー版 | ソースからビルド | [`main`](https://github.com/ARTS-Night/CyberChefGO/tree/main) ブランチ |

A local-only, single-binary, low-memory reimplementation of the core CyberChef workflow. It keeps the familiar **Operations / Recipe / Input / Output** layout but uses a small vanilla TypeScript frontend and a Go streaming backend instead of shipping the official web application.

The UI is served from an embedded filesystem; there are no runtime Node.js, Python, or browser-extension dependencies.

## Status

This is a working v0.2 implementation: nearly all official operations, but not a pixel-for-pixel CyberChef clone.

- 508 operation entries are catalogued (the official names plus a few aliases).
- 506 are implemented; 2 are not: Optical Character Recognition (placeholder only) and Snefru (OPERATIONS.md has the current, generated list). Everything is written with the Go standard library only: no third-party modules.
- `SHA256` and `SHA512` are CyberChefGO convenience aliases for fixed-size `SHA2`.
- See [OPERATIONS.md](OPERATIONS.md) for the generated status matrix (`go run ./tools/genops`) and compatibility notes.
- See [DESIGN.md](DESIGN.md) for verified upstream research, architecture, and deliberate deviations.

## Quick start

### ソースからビルド

リポジトリのルートで実行してください。必要なのは **Go 1.23以上** です。ビルド済みのフロントエンドは `webassets/dist` に含まれているため、通常のビルドにはNode.jsは不要です。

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
npm install --no-package-lock
npm run check
npm test
npm run build     # refreshes ../webassets/dist
cd ..
```

その後、上記のビルドスクリプトを実行してください。

Flags:

| Flag | Default | Meaning |
|---|---:|---|
| `-host` | `127.0.0.1` | Listen address. Non-loopback values are rejected. |
| `-port` | `8080` | Listen port. |
| `-open` | `true` | Open the default browser on Windows. Ignored elsewhere. |

Temporary files are written under a private `os.TempDir()/cyberchefgo-*` directory, removed on exit, and expired after 30 minutes if a process is left running.

## UI workflow

1. Search or browse operations in the left column, then double-click or drag one into the recipe. Press Enter in the search box to add the selected or first result.
2. Enable/disable, duplicate, reorder, or breakpoint steps in the middle column.
3. Type input or load/drop a file in the upper-right pane.
4. Press **Bake!**, enable **Auto Bake**, or use **Step** to stop after a selected operation.
5. Copy, save, or move the output back to input from the lower-right pane.

Ingredient controls are generated from the Go operation metadata; there is no per-operation frontend code.

## HTTP API

All requests must use a loopback `Host`, and an `Origin` header must also be loopback.

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/health` | Liveness and version. |
| `GET` | `/api/meta` | Operations, ingredients, categories, and limits. |
| `POST` | `/api/bake` | Execute a recipe. |
| `POST` | `/api/upload` | Multipart `file` field; returns `{id,size,name}`. |
| `GET` | `/api/output/{id}` | Download the full spooled output. |
| `DELETE` | `/api/upload/{id}` | Remove an uploaded file. |
| `GET` | `/api/stats` | Go heap/goroutine counters for diagnostics. |

Example bake request:

```json
{
  "jobId": "example",
  "source": { "kind": "text", "text": "hello" },
  "recipe": [{ "id": "To_Base64" }],
  "previewBytes": 262144
}
```

Example response fields:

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

For a file source, upload it first, then use `{"kind":"file","id":"<upload id>"}`. Only a bounded preview is returned by `/api/bake`; always use `/api/output/{id}` for the complete bytes.

Only one bake runs at a time. The frontend aborts obsolete requests immediately and ignores responses from older generations. Bakes are capped at 60 seconds.

## Memory design

- Operation pipelines are `io.Reader`-based and use a fixed 32 KiB buffer.
- `PipeTransform` adds a 32 KiB buffered writer so byte-at-a-time operations do not create one blocking pipe handoff per byte.
- Output is always spooled to a temporary file. The browser receives only a preview (default 256 KiB, maximum 1 MiB).
- Find/Replace and regex operation semantics require whole-input processing; those operations materialize to a temporary file and are capped at 32 MiB.
- Auto Bake uses a 300 ms debounce and pauses above the server-provided 4 MiB input limit. For enabled materializing operations it pauses above 256 KiB; the output status explains why and manual Bake remains available.

### Measured results

Measured on a Windows 11 Pro host with Go 1.27.4 and the locally built `cyberchefgo.exe`. Process working set was sampled every 20 ms during each request; Go heap values came from `/api/stats` after completion. These are single-run observations, not a guarantee or a benchmark comparison.

| Scenario | Input / output | Peak working set | Go heap after | Time |
|---|---|---:|---:|---:|
| 64 MiB multipart upload | 64 MiB stored to temp | 9.41 MiB | 0.98 MiB | not recorded |
| `To_Base64` on uploaded file | 64 MiB → 85.33 MiB | 17.2 MiB | 1.55 MiB | 2,413 ms |
| `Find_/_Replace` (materialize) | 16 MiB → 16 MiB | 40.33 MiB | 28.36 MiB | 141 ms |

The stream case stays far below the input size. The materialize case is the deliberate exception: it reads the whole input into memory to preserve CyberChef replacement semantics.

## Tests and CI

Verified locally:

```text
gofmt -l .            no output
go vet ./...          PASS
go test ./...         PASS (engine, 506 operations, HTTP API/job manager)
npm run check         PASS
npm test --prefix web PASS (5/5)
exe (build.ps1)        12.3 MiB; /api/health, /api/meta (508 ops, 506 supported), bake SGVsbG8= -> From Base64 -> To Hex = 48656c6c6f, UI served (HTTP 200)
npm run build         PASS
```

The Windows `.exe` built with `build.ps1` was started and checked over HTTP, and the UI was driven with Playwright (15/15 checks, plus a smoke bake of every supported operation with no panics). Earlier end-to-end coverage: health, metadata, text bake, multipart upload, file-source bake, output download, stats, foreign `Host` rejection, and a control-flow error response.

GitHub Actions (this branch):

- `.github/workflows/ci.yml`: gofmt, vet, Go tests, TypeScript check, frontend tests, UI build, and Windows/Linux builds.
- `.github/workflows/release.yml`: runs on `v*` tags only, builds Linux and Windows binaries, writes `SHA256SUMS`, optionally creates build provenance when the repository variable `ENABLE_ATTESTATION` is `true`, and publishes a GitHub release.

## Security and limits

- Listens on loopback by default and refuses non-loopback `-host` values.
- Rejects non-loopback `Host` and `Origin` headers.
- Strict CSP: `default-src 'self'`; no external network calls from the backend or UI.
- No access logs; input text, keys, recipes, and results are not logged.
- Limits: JSON request 8 MiB, upload 256 MiB, output 512 MiB, text input 8 MiB, recipe 256 steps, bake 60 seconds, decompression expansion 100× / 512 MiB.
- Temp files use private permissions and are cleaned up on exit/expiry.

## Known limitations

- A few operations are implemented as documented subsets (for example XPath, Jsonata, PGP, Magic, Parse User Agent); OCR and Snefru are not implemented; JavaScript Beautify and JavaScript Parser are best-effort subsets. See OPERATIONS.md.
- Regex uses Go RE2, not XRegExp. Lookahead, backreferences, recursion, and XRegExp-specific syntax are unsupported.
- `Regular expression` outputs a plain `offset<TAB>match` list, not official HTML highlights.
- `JSON Beautify` with `Sort Object Keys` re-encodes through Go's JSON encoder; key order and number formatting may differ from official CyberChef.
- `URL Decode` fallback behavior differs from the official operation; `Gzip` filename/comment options and Zlib Inflate buffer-tuning options are accepted but ignored.
- No multi-input tabs, theme editor, syntax highlighting, byte-highlight linkage, full deep-link synchronization, or pixel-perfect official appearance.
- Windows auto-opens the browser only on Windows; other platforms print the URL.

Unverified behavior is not claimed as compatible. Check [OPERATIONS.md](OPERATIONS.md) before relying on a specific operation.

## Repository layout

```text
cmd/cyberchefgo/      executable entry point and browser opening
internal/engine/       registry, streams, recipe executor, limits, temp store
internal/ops/          implemented operations and unsupported stubs
internal/catalog/      generated official operation snapshot
internal/server/       HTTP API and security middleware
web/src/               vanilla TypeScript UI source
webassets/dist/        embedded, built UI
tools/                 catalog generation from the official Categories.json
```

## Attribution

Operation names, categories, and descriptions were researched from GCHQ CyberChef, which is Apache-2.0 licensed Crown Copyright. No official JavaScript, CSS, or fonts are bundled, and the builds contain no official images; the source tree includes two CyberChef QR test images used only by tests. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## ライセンス

[Apache License 2.0](LICENSE)（本家 CyberChef と同じライセンス）です。Copyright 2026 ARTS-Night。
CyberChef 由来の内容と利用ライブラリのライセンスは [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) を参照してください。
