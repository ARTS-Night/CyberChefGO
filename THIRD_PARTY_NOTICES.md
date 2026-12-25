# サードパーティ告知（Third Party Notices）

## CyberChef（GCHQ）

- プロジェクト: **CyberChef** — <https://github.com/gchq/CyberChef>
- 著作権: **© Crown Copyright**
- ライセンス: **Apache License, Version 2.0（Apache-2.0）**
- 公式ライセンス文: <https://github.com/gchq/CyberChef/blob/master/LICENSE>

CyberChefGO は GCHQ CyberChef の軽量な再実装です。公式の JavaScript / CSS / 画像 / フォントなどのアセットは、実行時にもビルド時にも一切コピーしていません。UI および処理エンジンは独自に実装しています。

参考にしたのは公式リポジトリの**操作名・カテゴリ構造・引数（Ingredient）定義**のみです。`node tools/gen_catalog.mjs` で生成される `internal/catalog/official_ops.json` には、操作名とカテゴリという事実上の情報だけが含まれており、公式のソースコード、説明文、アセットは含まれていません。

`tools/data/Categories.json` は上流の `src/core/config/Categories.json` のスナップショットであり、同じ Apache-2.0 ライセンスの下で扱っています。

画面の構成と操作の流れは、CyberChef の UI を手本にして独自に実装しています。

本プロジェクトは GCHQ による認可・推奨・支援を受けたものではありません。

## 追加の参照データ（v0.2）

- 各操作のアルゴリズムは公開されている規格・仕様書（RFC、ISO、GOST など）から Go 標準ライブラリだけで独自に実装しています。外部の Go モジュールは使用していません。
- 引数名・既定値・出力形式は、公式 CyberChef（Apache-2.0）のソースを**読み取り専用で**参照して合わせました。公式のコードはコピーしていません。
- `Streebog` の定数表（π 置換、τ、A 行列、ラウンド定数 C）は GOST R 34.11-2012 / RFC 6986 で公開されている標準の定数です。公式 CyberChef が使う依存パッケージのデータ表と照合して取り込み、規格のテストベクターで検証しています（コードは取り込んでいません）。
- `internal/ops/final_c_qr_official_testdata.png` / `.jpg` は、公式 CyberChef のテスト画像（Apache-2.0、© Crown Copyright）を QR コード読み取りの検証用に複製したものです。

## Go 標準ライブラリとランタイム

配布物に含まれる Go の標準ライブラリとランタイムのライセンスです。

```text
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

## crypto-api（Snefru）

Snefru の実装と乱数表は、本家 CyberChef が使う [crypto-api](https://github.com/nf404/crypto-api) 0.8.5 を Go に移植したものです。

```text
The MIT License (MIT)

Copyright (c) 2015 nf404

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Tesseract.js（OCR）

このサイトは OCR のために次のファイルを配布します。いずれも Apache License 2.0 です（全文は LICENSE）。

- [Tesseract.js](https://github.com/naptha/tesseract.js) 7.0.0
- [tesseract.js-core](https://github.com/naptha/tesseract.js-core) 7.0.0（[Tesseract OCR](https://github.com/tesseract-ocr/tesseract) と [Leptonica](http://www.leptonica.org/) を含みます）
- [@tesseract.js-data/eng](https://github.com/naptha/tessdata) 1.0.0（英語の学習データ）
