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
