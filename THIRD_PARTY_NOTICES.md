# サードパーティ告知（Third Party Notices）

## CyberChef（GCHQ）

- プロジェクト: **CyberChef** — <https://github.com/gchq/CyberChef>
- 著作権: **© Crown Copyright**
- ライセンス: **Apache License, Version 2.0（Apache-2.0）**
- 公式ライセンス文: <https://github.com/gchq/CyberChef/blob/master/LICENSE>

CyberChefGO は GCHQ CyberChef の軽量な再実装です。公式の JavaScript / CSS / 画像 / フォントなどのアセットは、実行時にもビルド時にも一切コピーしていません。UI および処理エンジンは独自に実装しています。

参考にしたのは公式リポジトリの**操作名・カテゴリ構造・引数（Ingredient）定義**のみです。`node tools/gen_catalog.mjs` で生成される `internal/catalog/official_ops.json` には、操作名とカテゴリという事実上の情報だけが含まれており、公式のソースコード、説明文、アセットは含まれていません。

`tools/data/Categories.json` は上流の `src/core/config/Categories.json` のスナップショットであり、同じ Apache-2.0 ライセンスの下で扱っています。

本プロジェクトは GCHQ による認可・推奨・支援を受けたものではありません。

## 追加の参照データ（v0.2）

- 各操作のアルゴリズムは公開されている規格・仕様書（RFC、ISO、GOST など）から Go 標準ライブラリだけで独自に実装しています。外部の Go モジュールは使用していません。
- 引数名・既定値・出力形式は、公式 CyberChef（Apache-2.0）のソースを**読み取り専用で**参照して合わせました。公式のコードはコピーしていません。
- `Streebog` の定数表（π 置換、τ、A 行列、ラウンド定数 C）は GOST R 34.11-2012 / RFC 6986 で公開されている標準の定数です。公式 CyberChef が使う依存パッケージのデータ表と照合して取り込み、規格のテストベクターで検証しています（コードは取り込んでいません）。
- `internal/ops/final_c_qr_official_testdata.png` / `.jpg` は、公式 CyberChef のテスト画像（Apache-2.0、© Crown Copyright）を QR コード読み取りの検証用に複製したものです。
