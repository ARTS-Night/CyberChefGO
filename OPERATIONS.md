# CyberChefGO 操作対応表 (v0.1)

CyberChefGO は GCHQ CyberChef の軽量な再実装です。公式カタログ（`internal/catalog/official_ops.json`、全 506 件）を基準に、v0.1 の対応状況をまとめました。操作名・カテゴリ・引数定義は公式リポジトリのスナップショットを参考にした事実情報のみを使用しています（詳細は `THIRD_PARTY_NOTICES.md`）。

## 状態の意味

| 状態 | 意味 |
|---|---|
| ✅ 実装済み | CyberChefGO の recipe として実行可能です。 |
| 🚧 宣言済み・意図的に未対応 | カタログには宣言されているものの、制御フローなどを意図的に未対応とし、レシピ実行時に明示的なエラーを返します。 |
| ❌ 未実装 | v0.1 では未実装です（将来拡充）。 |

## 実装済み

下表の 25 件が v0.1 の実装対象です。

| CyberChef 操作名 | CyberChefGO の recipe ID | カテゴリ | ingredients (name: type = default) | 処理方式 | 互換性メモ |
|---|---|---|---|---|---|
| To Base64 | `To_Base64` | Data format | `Alphabet: editableOption = A-Za-z0-9+/=` | Stream（Buffer: 残余 4 文字） | 公式の既定値に準拠。 |
| From Base64 | `From_Base64` | Data format | `Alphabet: editableOption = A-Za-z0-9+/=`, `Remove non-alphabet chars: boolean = true`, `Strict mode: boolean = false` | Stream（Buffer: 残余 4 文字） | 公式の既定値に準拠。 |
| To Hex | `To_Hex` | Data format | `Delimiter: option = Space`, `Bytes per line: number = 0` | Stream（Buffer: 残余 1 文字） | 公式の既定値に準拠。 |
| From Hex | `From_Hex` | Data format | `Delimiter: option = Auto` | Stream（Buffer: 残余 1 文字） | 公式の既定値に準拠。 |
| To Binary | `To_Binary` | Data format | `Delimiter: option = Space`, `Byte Length: number = 8` | Stream（Buffer: 残余ビット） | 公式の既定値に準拠。 |
| From Binary | `From_Binary` | Data format | `Delimiter: option = Space`, `Byte Length: number = 8` | Stream（Buffer: 残余ビット） | 公式の既定値に準拠。 |
| URL Encode | `URL_Encode` | Data format | `Encode all special chars: boolean = false` | Stream | 公式の既定値に準拠。 |
| URL Decode | `URL_Decode` | Data format | `Treat "+" as space: boolean = true` | Stream | パーセントデコード＋`+`→空白が既定。詳細は「互換性の注意」。 |
| To HTML Entity | `To_HTML_Entity` | Data format | `Convert all characters: boolean = false`, `Convert to: option = Named entities` | Stream | 公式の既定値に準拠。 |
| From HTML Entity | `From_HTML_Entity` | Data format | —（引数なし） | Stream | 公式の既定値に準拠。 |
| XOR | `XOR` | Encryption / Encoding | `Key: toggleString = "" (option: Hex)`, `Scheme: option = Standard`, `Null preserving: boolean = false` | Stream | 公式の既定値に準拠。 |
| ROT13 | `ROT13` | Encryption / Encoding | `Rotate lower case chars: boolean = true`, `Rotate upper case chars: boolean = true`, `Rotate numbers: boolean = false`, `Amount: number = 13` | Stream | 公式の既定値に準拠。 |
| MD5 | `MD5` | Hashing | —（引数なし） | Stream | 公式の既定値に準拠。 |
| SHA1 | `SHA1` | Hashing | `Rounds: number = 80` | Stream | 公式の既定値に準拠。 |
| SHA2 | `SHA2` | Hashing | `Size: argSelector = 512`, `Rounds (SHA256 系): number = 64`, `Rounds (SHA512 系): number = 160` | Stream | 公式の既定値に準拠。 |
| SHA2 (Size=256) | `SHA256` | Hashing（独自別名） | —（SHA2 の `Size = 256` 固定、引数なし） | Stream（SHA2 と同一） | 公式カタログに存在しない独自の便利別名。 |
| SHA2 (Size=512) | `SHA512` | Hashing（独自別名） | —（SHA2 の `Size = 512` 固定、引数なし） | Stream（SHA2 と同一） | 公式カタログに存在しない独自の便利別名。 |
| Gzip | `Gzip` | Compression | `Compression type: option = Dynamic Huffman Coding`, `Filename (optional): string = ""`, `Comment (optional): string = ""`, `Include file checksum: boolean = false` | Stream | 公式名は `Gzip`。gzip ヘッダの filename/comment オプションは無視（詳細は「互換性の注意」）。 |
| Gunzip | `Gunzip` | Compression | —（引数なし） | Stream | 公式名は `Gunzip`。 |
| Zlib Deflate | `Zlib_Deflate` | Compression | `Compression type: option = Dynamic Huffman Coding` | Stream | 公式名 `Zlib Deflate` に対応。 |
| Zlib Inflate | `Zlib_Inflate` | Compression | `Start index: number = 0`, `Initial output buffer size: number = 0`, `Buffer expansion type: option = Adaptive`, `Resize buffer after decompression: boolean = false`, `Verify result: boolean = false` | Stream | 公式名 `Zlib Inflate` に対応。バッファ調整オプションは無視（詳細は「互換性の注意」）。 |
| Find / Replace | `Find_/_Replace` | Utils | `Find: toggleString = "" (option: Regex)`, `Replace: binaryString = ""`, `Global match: boolean = true`, `Case insensitive: boolean = false`, `Multiline matching: boolean = true`, `Dot matches all: boolean = false` | Buffer（Regex モードは Materialize） | RE2 ベースのため先読み・後方参照は不可。置換文字列は JavaScript 形式の `$1` / `$&` を解釈。 |
| Regular expression | `Regular_expression` | Utils | `Built in regexes: populateOption = User defined`, `Regex: text = ""`, `Case insensitive: boolean = true`, `^ and $ match at newlines: boolean = true`, `Dot matches all: boolean = false`, `Unicode support: boolean = false`, `Astral support: boolean = false`, `Display total: boolean = false`, `Output format: option = Highlight matches` | Materialize | 公式の HTML ハイライトではなく `offset<TAB>一致文字列` 行を出力（非互換）。 |
| JSON Beautify | `JSON_Beautify` | Code tidy | `Indent string: binaryShortString = "    " (半角スペース4つ)`, `Sort Object Keys: boolean = false`, `Formatted: boolean = true` | Materialize | `Sort Object Keys` は materialize して再エンコードすることで対応（キー順は Go の `json.Marshal` 準拠）。 |
| JSON Minify | `JSON_Minify` | Code tidy | —（引数なし） | Stream | 公式の既定値に準拠。 |

> `SHA256` / `SHA512` は `SHA2` のサイズを固定した CyberChefGO 独自の便利別名です。公式カタログには存在しないため、後述の「対応状況一覧（全506件）」には行がありません。また、`Gzip` / `Gunzip` は公式名そのもの、`Zlib_Deflate` / `Zlib_Inflate` は公式の `Zlib Deflate` / `Zlib Inflate` に対応します。

## 対応状況一覧（全506件）

`internal/catalog/official_ops.json` の全 506 件をカテゴリ別に記載しています。ID は公式名の空白を `_` に置き換えたものです（例: `Find / Replace` → `Find_/_Replace`）。

### Data format

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| To Hexdump | `To_Hexdump` | ❌ | 未実装 (将来拡充) |
| From Hexdump | `From_Hexdump` | ❌ | 未実装 (将来拡充) |
| To Hex | `To_Hex` | ✅ | 初期実装 |
| From Hex | `From_Hex` | ✅ | 初期実装 |
| To Charcode | `To_Charcode` | ❌ | 未実装 (将来拡充) |
| From Charcode | `From_Charcode` | ❌ | 未実装 (将来拡充) |
| To Decimal | `To_Decimal` | ❌ | 未実装 (将来拡充) |
| From Decimal | `From_Decimal` | ❌ | 未実装 (将来拡充) |
| To Float | `To_Float` | ❌ | 未実装 (将来拡充) |
| From Float | `From_Float` | ❌ | 未実装 (将来拡充) |
| To Binary | `To_Binary` | ✅ | 初期実装 |
| From Binary | `From_Binary` | ✅ | 初期実装 |
| To Octal | `To_Octal` | ❌ | 未実装 (将来拡充) |
| From Octal | `From_Octal` | ❌ | 未実装 (将来拡充) |
| To Base32 | `To_Base32` | ❌ | 未実装 (将来拡充) |
| From Base32 | `From_Base32` | ❌ | 未実装 (将来拡充) |
| To Base45 | `To_Base45` | ❌ | 未実装 (将来拡充) |
| From Base45 | `From_Base45` | ❌ | 未実装 (将来拡充) |
| To Base58 | `To_Base58` | ❌ | 未実装 (将来拡充) |
| From Base58 | `From_Base58` | ❌ | 未実装 (将来拡充) |
| To Bech32 | `To_Bech32` | ❌ | 未実装 (将来拡充) |
| From Bech32 | `From_Bech32` | ❌ | 未実装 (将来拡充) |
| To Base62 | `To_Base62` | ❌ | 未実装 (将来拡充) |
| From Base62 | `From_Base62` | ❌ | 未実装 (将来拡充) |
| To Base64 | `To_Base64` | ✅ | 初期実装 |
| From Base64 | `From_Base64` | ✅ | 初期実装 |
| Show Base64 offsets | `Show_Base64_offsets` | ❌ | 未実装 (将来拡充) |
| To Base92 | `To_Base92` | ❌ | 未実装 (将来拡充) |
| From Base92 | `From_Base92` | ❌ | 未実装 (将来拡充) |
| To Base85 | `To_Base85` | ❌ | 未実装 (将来拡充) |
| From Base85 | `From_Base85` | ❌ | 未実装 (将来拡充) |
| To Base | `To_Base` | ❌ | 未実装 (将来拡充) |
| From Base | `From_Base` | ❌ | 未実装 (将来拡充) |
| To BCD | `To_BCD` | ❌ | 未実装 (将来拡充) |
| From BCD | `From_BCD` | ❌ | 未実装 (将来拡充) |
| Text-Integer Conversion | `Text-Integer_Conversion` | ❌ | 未実装 (将来拡充) |
| To HTML Entity | `To_HTML_Entity` | ✅ | 初期実装 |
| From HTML Entity | `From_HTML_Entity` | ✅ | 初期実装 |
| URL Encode | `URL_Encode` | ✅ | 初期実装 |
| URL Decode | `URL_Decode` | ✅ | 初期実装 |
| Escape Unicode Characters | `Escape_Unicode_Characters` | ❌ | 未実装 (将来拡充) |
| Unescape Unicode Characters | `Unescape_Unicode_Characters` | ❌ | 未実装 (将来拡充) |
| Normalise Unicode | `Normalise_Unicode` | ❌ | 未実装 (将来拡充) |
| Escape Smart Characters | `Escape_Smart_Characters` | ❌ | 未実装 (将来拡充) |
| To Quoted Printable | `To_Quoted_Printable` | ❌ | 未実装 (将来拡充) |
| From Quoted Printable | `From_Quoted_Printable` | ❌ | 未実装 (将来拡充) |
| To Punycode | `To_Punycode` | ❌ | 未実装 (将来拡充) |
| From Punycode | `From_Punycode` | ❌ | 未実装 (将来拡充) |
| AMF Encode | `AMF_Encode` | ❌ | 未実装 (将来拡充) |
| AMF Decode | `AMF_Decode` | ❌ | 未実装 (将来拡充) |
| To Hex Content | `To_Hex_Content` | ❌ | 未実装 (将来拡充) |
| From Hex Content | `From_Hex_Content` | ❌ | 未実装 (将来拡充) |
| PEM to Hex | `PEM_to_Hex` | ❌ | 未実装 (将来拡充) |
| Hex to PEM | `Hex_to_PEM` | ❌ | 未実装 (将来拡充) |
| Parse ASN.1 hex string | `Parse_ASN.1_hex_string` | ❌ | 未実装 (将来拡充) |
| Change IP format | `Change_IP_format` | ❌ | 未実装 (将来拡充) |
| Encode text | `Encode_text` | ❌ | 未実装 (将来拡充) |
| Decode text | `Decode_text` | ❌ | 未実装 (将来拡充) |
| Text Encoding Brute Force | `Text_Encoding_Brute_Force` | ❌ | 未実装 (将来拡充) |
| Swap endianness | `Swap_endianness` | ❌ | 未実装 (将来拡充) |
| To MessagePack | `To_MessagePack` | ❌ | 未実装 (将来拡充) |
| From MessagePack | `From_MessagePack` | ❌ | 未実装 (将来拡充) |
| To Braille | `To_Braille` | ❌ | 未実装 (将来拡充) |
| From Braille | `From_Braille` | ❌ | 未実装 (将来拡充) |
| Parse TLV | `Parse_TLV` | ❌ | 未実装 (将来拡充) |
| CSV to JSON | `CSV_to_JSON` | ❌ | 未実装 (将来拡充) |
| JSON to CSV | `JSON_to_CSV` | ❌ | 未実装 (将来拡充) |
| Avro to JSON | `Avro_to_JSON` | ❌ | 未実装 (将来拡充) |
| CBOR Encode | `CBOR_Encode` | ❌ | 未実装 (将来拡充) |
| CBOR Decode | `CBOR_Decode` | ❌ | 未実装 (将来拡充) |
| YAML to JSON | `YAML_to_JSON` | ❌ | 未実装 (将来拡充) |
| JSON to YAML | `JSON_to_YAML` | ❌ | 未実装 (将来拡充) |
| Caret/M-decode | `Caret/M-decode` | ❌ | 未実装 (将来拡充) |
| Rison Encode | `Rison_Encode` | ❌ | 未実装 (将来拡充) |
| Rison Decode | `Rison_Decode` | ❌ | 未実装 (将来拡充) |
| To Modhex | `To_Modhex` | ❌ | 未実装 (将来拡充) |
| From Modhex | `From_Modhex` | ❌ | 未実装 (将来拡充) |
| MIME Decoding | `MIME_Decoding` | ❌ | 未実装 (将来拡充) |
| To COBS | `To_COBS` | ❌ | 未実装 (将来拡充) |
| From COBS | `From_COBS` | ❌ | 未実装 (将来拡充) |

### Encryption / Encoding

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| AES Encrypt | `AES_Encrypt` | ❌ | 未実装 (将来拡充) |
| AES Decrypt | `AES_Decrypt` | ❌ | 未実装 (将来拡充) |
| Blowfish Encrypt | `Blowfish_Encrypt` | ❌ | 未実装 (将来拡充) |
| Blowfish Decrypt | `Blowfish_Decrypt` | ❌ | 未実装 (将来拡充) |
| DES Encrypt | `DES_Encrypt` | ❌ | 未実装 (将来拡充) |
| DES Decrypt | `DES_Decrypt` | ❌ | 未実装 (将来拡充) |
| Triple DES Encrypt | `Triple_DES_Encrypt` | ❌ | 未実装 (将来拡充) |
| Triple DES Decrypt | `Triple_DES_Decrypt` | ❌ | 未実装 (将来拡充) |
| Fernet Encrypt | `Fernet_Encrypt` | ❌ | 未実装 (将来拡充) |
| Fernet Decrypt | `Fernet_Decrypt` | ❌ | 未実装 (将来拡充) |
| LS47 Encrypt | `LS47_Encrypt` | ❌ | 未実装 (将来拡充) |
| LS47 Decrypt | `LS47_Decrypt` | ❌ | 未実装 (将来拡充) |
| RC2 Encrypt | `RC2_Encrypt` | ❌ | 未実装 (将来拡充) |
| RC2 Decrypt | `RC2_Decrypt` | ❌ | 未実装 (将来拡充) |
| RC4 | `RC4` | ❌ | 未実装 (将来拡充) |
| RC4 Drop | `RC4_Drop` | ❌ | 未実装 (将来拡充) |
| ChaCha | `ChaCha` | ❌ | 未実装 (将来拡充) |
| Salsa20 | `Salsa20` | ❌ | 未実装 (将来拡充) |
| XSalsa20 | `XSalsa20` | ❌ | 未実装 (将来拡充) |
| Rabbit | `Rabbit` | ❌ | 未実装 (将来拡充) |
| SM4 Encrypt | `SM4_Encrypt` | ❌ | 未実装 (将来拡充) |
| SM4 Decrypt | `SM4_Decrypt` | ❌ | 未実装 (将来拡充) |
| RC6 Encrypt | `RC6_Encrypt` | ❌ | 未実装 (将来拡充) |
| RC6 Decrypt | `RC6_Decrypt` | ❌ | 未実装 (将来拡充) |
| Ascon Encrypt | `Ascon_Encrypt` | ❌ | 未実装 (将来拡充) |
| Ascon Decrypt | `Ascon_Decrypt` | ❌ | 未実装 (将来拡充) |
| PRESENT Encrypt | `PRESENT_Encrypt` | ❌ | 未実装 (将来拡充) |
| PRESENT Decrypt | `PRESENT_Decrypt` | ❌ | 未実装 (将来拡充) |
| Twofish Encrypt | `Twofish_Encrypt` | ❌ | 未実装 (将来拡充) |
| Twofish Decrypt | `Twofish_Decrypt` | ❌ | 未実装 (将来拡充) |
| GOST Encrypt | `GOST_Encrypt` | ❌ | 未実装 (将来拡充) |
| GOST Decrypt | `GOST_Decrypt` | ❌ | 未実装 (将来拡充) |
| GOST Sign | `GOST_Sign` | ❌ | 未実装 (将来拡充) |
| GOST Verify | `GOST_Verify` | ❌ | 未実装 (将来拡充) |
| GOST Key Wrap | `GOST_Key_Wrap` | ❌ | 未実装 (将来拡充) |
| GOST Key Unwrap | `GOST_Key_Unwrap` | ❌ | 未実装 (将来拡充) |
| ROR13 | `ROR13` | ❌ | 未実装 (将来拡充) |
| ROT13 | `ROT13` | ✅ | 初期実装 |
| ROT13 Brute Force | `ROT13_Brute_Force` | ❌ | 未実装 (将来拡充) |
| ROT47 | `ROT47` | ❌ | 未実装 (将来拡充) |
| ROT47 Brute Force | `ROT47_Brute_Force` | ❌ | 未実装 (将来拡充) |
| ROT8000 | `ROT8000` | ❌ | 未実装 (将来拡充) |
| XOR | `XOR` | ✅ | 初期実装 |
| XOR Brute Force | `XOR_Brute_Force` | ❌ | 未実装 (将来拡充) |
| Vigenère Encode | `Vigenère_Encode` | ❌ | 未実装 (将来拡充) |
| Vigenère Decode | `Vigenère_Decode` | ❌ | 未実装 (将来拡充) |
| TEA Encrypt | `TEA_Encrypt` | ❌ | 未実装 (将来拡充) |
| TEA Decrypt | `TEA_Decrypt` | ❌ | 未実装 (将来拡充) |
| XTEA Encrypt | `XTEA_Encrypt` | ❌ | 未実装 (将来拡充) |
| XTEA Decrypt | `XTEA_Decrypt` | ❌ | 未実装 (将来拡充) |
| XXTEA Encrypt | `XXTEA_Encrypt` | ❌ | 未実装 (将来拡充) |
| XXTEA Decrypt | `XXTEA_Decrypt` | ❌ | 未実装 (将来拡充) |
| To Morse Code | `To_Morse_Code` | ❌ | 未実装 (将来拡充) |
| From Morse Code | `From_Morse_Code` | ❌ | 未実装 (将来拡充) |
| Bacon Cipher Encode | `Bacon_Cipher_Encode` | ❌ | 未実装 (将来拡充) |
| Bacon Cipher Decode | `Bacon_Cipher_Decode` | ❌ | 未実装 (将来拡充) |
| Bifid Cipher Encode | `Bifid_Cipher_Encode` | ❌ | 未実装 (将来拡充) |
| Bifid Cipher Decode | `Bifid_Cipher_Decode` | ❌ | 未実装 (将来拡充) |
| Caesar Box Cipher | `Caesar_Box_Cipher` | ❌ | 未実装 (将来拡充) |
| Affine Cipher Encode | `Affine_Cipher_Encode` | ❌ | 未実装 (将来拡充) |
| Affine Cipher Decode | `Affine_Cipher_Decode` | ❌ | 未実装 (将来拡充) |
| A1Z26 Cipher Encode | `A1Z26_Cipher_Encode` | ❌ | 未実装 (将来拡充) |
| A1Z26 Cipher Decode | `A1Z26_Cipher_Decode` | ❌ | 未実装 (将来拡充) |
| Rail Fence Cipher Encode | `Rail_Fence_Cipher_Encode` | ❌ | 未実装 (将来拡充) |
| Rail Fence Cipher Decode | `Rail_Fence_Cipher_Decode` | ❌ | 未実装 (将来拡充) |
| Atbash Cipher | `Atbash_Cipher` | ❌ | 未実装 (将来拡充) |
| CipherSaber2 Encrypt | `CipherSaber2_Encrypt` | ❌ | 未実装 (将来拡充) |
| CipherSaber2 Decrypt | `CipherSaber2_Decrypt` | ❌ | 未実装 (将来拡充) |
| Cetacean Cipher Encode | `Cetacean_Cipher_Encode` | ❌ | 未実装 (将来拡充) |
| Cetacean Cipher Decode | `Cetacean_Cipher_Decode` | ❌ | 未実装 (将来拡充) |
| Substitute | `Substitute` | ❌ | 未実装 (将来拡充) |
| Derive PBKDF2 key | `Derive_PBKDF2_key` | ❌ | 未実装 (将来拡充) |
| Derive EVP key | `Derive_EVP_key` | ❌ | 未実装 (将来拡充) |
| Derive HKDF key | `Derive_HKDF_key` | ❌ | 未実装 (将来拡充) |
| Bcrypt | `Bcrypt` | ❌ | 未実装 (将来拡充) |
| Scrypt | `Scrypt` | ❌ | 未実装 (将来拡充) |
| JWT Sign | `JWT_Sign` | ❌ | 未実装 (将来拡充) |
| JWT Verify | `JWT_Verify` | ❌ | 未実装 (将来拡充) |
| JWT Decode | `JWT_Decode` | ❌ | 未実装 (将来拡充) |
| Citrix CTX1 Encode | `Citrix_CTX1_Encode` | ❌ | 未実装 (将来拡充) |
| Citrix CTX1 Decode | `Citrix_CTX1_Decode` | ❌ | 未実装 (将来拡充) |
| AES Key Wrap | `AES_Key_Wrap` | ❌ | 未実装 (将来拡充) |
| AES Key Unwrap | `AES_Key_Unwrap` | ❌ | 未実装 (将来拡充) |
| Pseudo-Random Number Generator | `Pseudo-Random_Number_Generator` | ❌ | 未実装 (将来拡充) |
| Pseudo-Random Prime Generator | `Pseudo-Random_Prime_Generator` | ❌ | 未実装 (将来拡充) |
| Enigma | `Enigma` | ❌ | 未実装 (将来拡充) |
| Bombe | `Bombe` | ❌ | 未実装 (将来拡充) |
| Multiple Bombe | `Multiple_Bombe` | ❌ | 未実装 (将来拡充) |
| Typex | `Typex` | ❌ | 未実装 (将来拡充) |
| Lorenz | `Lorenz` | ❌ | 未実装 (将来拡充) |
| Colossus | `Colossus` | ❌ | 未実装 (将来拡充) |
| SIGABA | `SIGABA` | ❌ | 未実装 (将来拡充) |
| Flask Session Decode | `Flask_Session_Decode` | ❌ | 未実装 (将来拡充) |
| Flask Session Sign | `Flask_Session_Sign` | ❌ | 未実装 (将来拡充) |
| Flask Session Verify | `Flask_Session_Verify` | ❌ | 未実装 (将来拡充) |

### Public Key

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Parse X.509 certificate | `Parse_X.509_certificate` | ❌ | 未実装 (将来拡充) |
| Parse X.509 certificate bundles | `Parse_X.509_certificate_bundles` | ❌ | 未実装 (将来拡充) |
| Parse X.509 CRL | `Parse_X.509_CRL` | ❌ | 未実装 (将来拡充) |
| Hex to Object Identifier | `Hex_to_Object_Identifier` | ❌ | 未実装 (将来拡充) |
| Object Identifier to Hex | `Object_Identifier_to_Hex` | ❌ | 未実装 (将来拡充) |
| PEM to JWK | `PEM_to_JWK` | ❌ | 未実装 (将来拡充) |
| JWK to PEM | `JWK_to_PEM` | ❌ | 未実装 (将来拡充) |
| Generate PGP Key Pair | `Generate_PGP_Key_Pair` | ❌ | 未実装 (将来拡充) |
| PGP Encrypt | `PGP_Encrypt` | ❌ | 未実装 (将来拡充) |
| PGP Decrypt | `PGP_Decrypt` | ❌ | 未実装 (将来拡充) |
| PGP Sign | `PGP_Sign` | ❌ | 未実装 (将来拡充) |
| PGP Verify | `PGP_Verify` | ❌ | 未実装 (将来拡充) |
| PGP Encrypt and Sign | `PGP_Encrypt_and_Sign` | ❌ | 未実装 (将来拡充) |
| PGP Decrypt and Verify | `PGP_Decrypt_and_Verify` | ❌ | 未実装 (将来拡充) |
| Parse PGP Key | `Parse_PGP_Key` | ❌ | 未実装 (将来拡充) |
| Generate RSA Key Pair | `Generate_RSA_Key_Pair` | ❌ | 未実装 (将来拡充) |
| RSA Sign | `RSA_Sign` | ❌ | 未実装 (将来拡充) |
| RSA Verify | `RSA_Verify` | ❌ | 未実装 (将来拡充) |
| RSA Encrypt | `RSA_Encrypt` | ❌ | 未実装 (将来拡充) |
| RSA Decrypt | `RSA_Decrypt` | ❌ | 未実装 (将来拡充) |
| Generate ECDSA Key Pair | `Generate_ECDSA_Key_Pair` | ❌ | 未実装 (将来拡充) |
| ECDSA Signature Conversion | `ECDSA_Signature_Conversion` | ❌ | 未実装 (将来拡充) |
| ECDSA Sign | `ECDSA_Sign` | ❌ | 未実装 (将来拡充) |
| ECDSA Verify | `ECDSA_Verify` | ❌ | 未実装 (将来拡充) |
| Parse SSH Host Key | `Parse_SSH_Host_Key` | ❌ | 未実装 (将来拡充) |
| Parse CSR | `Parse_CSR` | ❌ | 未実装 (将来拡充) |
| Public Key from Certificate | `Public_Key_from_Certificate` | ❌ | 未実装 (将来拡充) |
| Public Key from Private Key | `Public_Key_from_Private_Key` | ❌ | 未実装 (将来拡充) |
| SM2 Encrypt | `SM2_Encrypt` | ❌ | 未実装 (将来拡充) |
| SM2 Decrypt | `SM2_Decrypt` | ❌ | 未実装 (将来拡充) |

### Arithmetic / Logic

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Set Union | `Set_Union` | ❌ | 未実装 (将来拡充) |
| Set Intersection | `Set_Intersection` | ❌ | 未実装 (将来拡充) |
| Set Difference | `Set_Difference` | ❌ | 未実装 (将来拡充) |
| Symmetric Difference | `Symmetric_Difference` | ❌ | 未実装 (将来拡充) |
| Cartesian Product | `Cartesian_Product` | ❌ | 未実装 (将来拡充) |
| Power Set | `Power_Set` | ❌ | 未実装 (将来拡充) |
| OR | `OR` | ❌ | 未実装 (将来拡充) |
| NOT | `NOT` | ❌ | 未実装 (将来拡充) |
| AND | `AND` | ❌ | 未実装 (将来拡充) |
| ADD | `ADD` | ❌ | 未実装 (将来拡充) |
| SUB | `SUB` | ❌ | 未実装 (将来拡充) |
| Sum | `Sum` | ❌ | 未実装 (将来拡充) |
| Subtract | `Subtract` | ❌ | 未実装 (将来拡充) |
| Multiply | `Multiply` | ❌ | 未実装 (将来拡充) |
| Divide | `Divide` | ❌ | 未実装 (将来拡充) |
| MOD | `MOD` | ❌ | 未実装 (将来拡充) |
| Extended GCD | `Extended_GCD` | ❌ | 未実装 (将来拡充) |
| Modular Exponentiation | `Modular_Exponentiation` | ❌ | 未実装 (将来拡充) |
| Modular Inverse | `Modular_Inverse` | ❌ | 未実装 (将来拡充) |
| Mean | `Mean` | ❌ | 未実装 (将来拡充) |
| Median | `Median` | ❌ | 未実装 (将来拡充) |
| Standard Deviation | `Standard_Deviation` | ❌ | 未実装 (将来拡充) |
| Bit shift left | `Bit_shift_left` | ❌ | 未実装 (将来拡充) |
| Bit shift right | `Bit_shift_right` | ❌ | 未実装 (将来拡充) |
| Rotate left | `Rotate_left` | ❌ | 未実装 (将来拡充) |
| Rotate right | `Rotate_right` | ❌ | 未実装 (将来拡充) |

### Networking

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| HTTP request | `HTTP_request` | ❌ | 未実装 (将来拡充) |
| DNS over HTTPS | `DNS_over_HTTPS` | ❌ | 未実装 (将来拡充) |
| Strip HTTP headers | `Strip_HTTP_headers` | ❌ | 未実装 (将来拡充) |
| Dechunk HTTP response | `Dechunk_HTTP_response` | ❌ | 未実装 (将来拡充) |
| Parse Ethernet frame | `Parse_Ethernet_frame` | ❌ | 未実装 (将来拡充) |
| Parse User Agent | `Parse_User_Agent` | ❌ | 未実装 (将来拡充) |
| Parse IP range | `Parse_IP_range` | ❌ | 未実装 (将来拡充) |
| Parse IPv6 address | `Parse_IPv6_address` | ❌ | 未実装 (将来拡充) |
| IPv6 Transition Addresses | `IPv6_Transition_Addresses` | ❌ | 未実装 (将来拡充) |
| Parse IPv4 header | `Parse_IPv4_header` | ❌ | 未実装 (将来拡充) |
| Strip IPv4 header | `Strip_IPv4_header` | ❌ | 未実装 (将来拡充) |
| Parse TCP | `Parse_TCP` | ❌ | 未実装 (将来拡充) |
| Strip TCP header | `Strip_TCP_header` | ❌ | 未実装 (将来拡充) |
| Parse TLS record | `Parse_TLS_record` | ❌ | 未実装 (将来拡充) |
| Parse UDP | `Parse_UDP` | ❌ | 未実装 (将来拡充) |
| Strip UDP header | `Strip_UDP_header` | ❌ | 未実装 (将来拡充) |
| Parse URI | `Parse_URI` | ❌ | 未実装 (将来拡充) |
| Protobuf Decode | `Protobuf_Decode` | ❌ | 未実装 (将来拡充) |
| Protobuf Encode | `Protobuf_Encode` | ❌ | 未実装 (将来拡充) |
| VarInt Encode | `VarInt_Encode` | ❌ | 未実装 (将来拡充) |
| VarInt Decode | `VarInt_Decode` | ❌ | 未実装 (将来拡充) |
| JA3 Fingerprint | `JA3_Fingerprint` | ❌ | 未実装 (将来拡充) |
| JA3S Fingerprint | `JA3S_Fingerprint` | ❌ | 未実装 (将来拡充) |
| JA4 Fingerprint | `JA4_Fingerprint` | ❌ | 未実装 (将来拡充) |
| JA4Server Fingerprint | `JA4Server_Fingerprint` | ❌ | 未実装 (将来拡充) |
| HASSH Client Fingerprint | `HASSH_Client_Fingerprint` | ❌ | 未実装 (将来拡充) |
| HASSH Server Fingerprint | `HASSH_Server_Fingerprint` | ❌ | 未実装 (将来拡充) |
| Format MAC addresses | `Format_MAC_addresses` | ❌ | 未実装 (将来拡充) |
| Group IP addresses | `Group_IP_addresses` | ❌ | 未実装 (将来拡充) |
| Encode NetBIOS Name | `Encode_NetBIOS_Name` | ❌ | 未実装 (将来拡充) |
| Decode NetBIOS Name | `Decode_NetBIOS_Name` | ❌ | 未実装 (将来拡充) |
| Defang URL | `Defang_URL` | ❌ | 未実装 (将来拡充) |
| Fang URL | `Fang_URL` | ❌ | 未実装 (将来拡充) |
| Defang IP Addresses | `Defang_IP_Addresses` | ❌ | 未実装 (将来拡充) |

### Language

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Unicode Text Format | `Unicode_Text_Format` | ❌ | 未実装 (将来拡充) |
| Remove Diacritics | `Remove_Diacritics` | ❌ | 未実装 (将来拡充) |
| Convert to NATO alphabet | `Convert_to_NATO_alphabet` | ❌ | 未実装 (将来拡充) |
| Convert Leet Speak | `Convert_Leet_Speak` | ❌ | 未実装 (将来拡充) |

### Utils

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Diff | `Diff` | ❌ | 未実装 (将来拡充) |
| Remove whitespace | `Remove_whitespace` | ❌ | 未実装 (将来拡充) |
| Remove null bytes | `Remove_null_bytes` | ❌ | 未実装 (将来拡充) |
| Remove ANSI Escape Codes | `Remove_ANSI_Escape_Codes` | ❌ | 未実装 (将来拡充) |
| To Upper case | `To_Upper_case` | ❌ | 未実装 (将来拡充) |
| To Lower case | `To_Lower_case` | ❌ | 未実装 (将来拡充) |
| Swap case | `Swap_case` | ❌ | 未実装 (将来拡充) |
| Alternating Caps | `Alternating_Caps` | ❌ | 未実装 (将来拡充) |
| To Case Insensitive Regex | `To_Case_Insensitive_Regex` | ❌ | 未実装 (将来拡充) |
| From Case Insensitive Regex | `From_Case_Insensitive_Regex` | ❌ | 未実装 (将来拡充) |
| Add line numbers | `Add_line_numbers` | ❌ | 未実装 (将来拡充) |
| Remove line numbers | `Remove_line_numbers` | ❌ | 未実装 (将来拡充) |
| Get All Casings | `Get_All_Casings` | ❌ | 未実装 (将来拡充) |
| To Table | `To_Table` | ❌ | 未実装 (将来拡充) |
| Reverse | `Reverse` | ❌ | 未実装 (将来拡充) |
| Sort | `Sort` | ❌ | 未実装 (将来拡充) |
| Shuffle | `Shuffle` | ❌ | 未実装 (将来拡充) |
| Unique | `Unique` | ❌ | 未実装 (将来拡充) |
| Split | `Split` | ❌ | 未実装 (将来拡充) |
| Filter | `Filter` | ❌ | 未実装 (将来拡充) |
| Head | `Head` | ❌ | 未実装 (将来拡充) |
| Tail | `Tail` | ❌ | 未実装 (将来拡充) |
| Count occurrences | `Count_occurrences` | ❌ | 未実装 (将来拡充) |
| Expand alphabet range | `Expand_alphabet_range` | ❌ | 未実装 (将来拡充) |
| Drop bytes | `Drop_bytes` | ❌ | 未実装 (将来拡充) |
| Take bytes | `Take_bytes` | ❌ | 未実装 (将来拡充) |
| Pad lines | `Pad_lines` | ❌ | 未実装 (将来拡充) |
| Find / Replace | `Find_/_Replace` | ✅ | 初期実装 |
| Regular expression | `Regular_expression` | ✅ | 初期実装 |
| Fuzzy Match | `Fuzzy_Match` | ❌ | 未実装 (将来拡充) |
| Offset checker | `Offset_checker` | ❌ | 未実装 (将来拡充) |
| Hamming Distance | `Hamming_Distance` | ❌ | 未実装 (将来拡充) |
| Levenshtein Distance | `Levenshtein_Distance` | ❌ | 未実装 (将来拡充) |
| Convert distance | `Convert_distance` | ❌ | 未実装 (将来拡充) |
| Convert area | `Convert_area` | ❌ | 未実装 (将来拡充) |
| Convert mass | `Convert_mass` | ❌ | 未実装 (将来拡充) |
| Convert speed | `Convert_speed` | ❌ | 未実装 (将来拡充) |
| Convert data units | `Convert_data_units` | ❌ | 未実装 (将来拡充) |
| Convert co-ordinate format | `Convert_co-ordinate_format` | ❌ | 未実装 (将来拡充) |
| Show on map | `Show_on_map` | ❌ | 未実装 (将来拡充) |
| Parse UNIX file permissions | `Parse_UNIX_file_permissions` | ❌ | 未実装 (将来拡充) |
| Parse ObjectID timestamp | `Parse_ObjectID_timestamp` | ❌ | 未実装 (将来拡充) |
| Parse colour code | `Parse_colour_code` | ❌ | 未実装 (将来拡充) |
| Escape string | `Escape_string` | ❌ | 未実装 (将来拡充) |
| Unescape string | `Unescape_string` | ❌ | 未実装 (将来拡充) |
| Sleep | `Sleep` | ❌ | 未実装 (将来拡充) |
| File Tree | `File_Tree` | ❌ | 未実装 (将来拡充) |
| Wrap | `Wrap` | ❌ | 未実装 (将来拡充) |
| Take nth bytes | `Take_nth_bytes` | ❌ | 未実装 (将来拡充) |
| Drop nth bytes | `Drop_nth_bytes` | ❌ | 未実装 (将来拡充) |

### Date / Time

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Parse DateTime | `Parse_DateTime` | ❌ | 未実装 (将来拡充) |
| Translate DateTime Format | `Translate_DateTime_Format` | ❌ | 未実装 (将来拡充) |
| From UNIX Timestamp | `From_UNIX_Timestamp` | ❌ | 未実装 (将来拡充) |
| To UNIX Timestamp | `To_UNIX_Timestamp` | ❌ | 未実装 (将来拡充) |
| Windows Filetime to UNIX Timestamp | `Windows_Filetime_to_UNIX_Timestamp` | ❌ | 未実装 (将来拡充) |
| UNIX Timestamp to Windows Filetime | `UNIX_Timestamp_to_Windows_Filetime` | ❌ | 未実装 (将来拡充) |
| DateTime Delta | `DateTime_Delta` | ❌ | 未実装 (将来拡充) |
| Extract dates | `Extract_dates` | ❌ | 未実装 (将来拡充) |
| Get Time | `Get_Time` | ❌ | 未実装 (将来拡充) |

### Extractors

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Strings | `Strings` | ❌ | 未実装 (将来拡充) |
| Extract IP addresses | `Extract_IP_addresses` | ❌ | 未実装 (将来拡充) |
| Extract email addresses | `Extract_email_addresses` | ❌ | 未実装 (将来拡充) |
| Extract MAC addresses | `Extract_MAC_addresses` | ❌ | 未実装 (将来拡充) |
| Extract URLs | `Extract_URLs` | ❌ | 未実装 (将来拡充) |
| Extract domains | `Extract_domains` | ❌ | 未実装 (将来拡充) |
| Extract file paths | `Extract_file_paths` | ❌ | 未実装 (将来拡充) |
| Extract hashes | `Extract_hashes` | ❌ | 未実装 (将来拡充) |
| XPath expression | `XPath_expression` | ❌ | 未実装 (将来拡充) |
| JPath expression | `JPath_expression` | ❌ | 未実装 (将来拡充) |
| Jsonata Query | `Jsonata_Query` | ❌ | 未実装 (将来拡充) |
| CSS selector | `CSS_selector` | ❌ | 未実装 (将来拡充) |
| Extract EXIF | `Extract_EXIF` | ❌ | 未実装 (将来拡充) |
| Extract ID3 | `Extract_ID3` | ❌ | 未実装 (将来拡充) |
| Extract Audio Metadata | `Extract_Audio_Metadata` | ❌ | 未実装 (将来拡充) |
| Extract Files | `Extract_Files` | ❌ | 未実装 (将来拡充) |
| RAKE | `RAKE` | ❌ | 未実装 (将来拡充) |
| Template | `Template` | ❌ | 未実装 (将来拡充) |

### Compression

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Raw Deflate | `Raw_Deflate` | ❌ | 未実装 (将来拡充) |
| Raw Inflate | `Raw_Inflate` | ❌ | 未実装 (将来拡充) |
| Zlib Deflate | `Zlib_Deflate` | ✅ | 初期実装 |
| Zlib Inflate | `Zlib_Inflate` | ✅ | 初期実装 |
| Gzip | `Gzip` | ✅ | 初期実装 |
| Gunzip | `Gunzip` | ✅ | 初期実装 |
| Zip | `Zip` | ❌ | 未実装 (将来拡充) |
| Unzip | `Unzip` | ❌ | 未実装 (将来拡充) |
| Bzip2 Decompress | `Bzip2_Decompress` | ❌ | 未実装 (将来拡充) |
| Bzip2 Compress | `Bzip2_Compress` | ❌ | 未実装 (将来拡充) |
| Tar | `Tar` | ❌ | 未実装 (将来拡充) |
| Untar | `Untar` | ❌ | 未実装 (将来拡充) |
| LZString Decompress | `LZString_Decompress` | ❌ | 未実装 (将来拡充) |
| LZString Compress | `LZString_Compress` | ❌ | 未実装 (将来拡充) |
| LZMA Decompress | `LZMA_Decompress` | ❌ | 未実装 (将来拡充) |
| LZMA Compress | `LZMA_Compress` | ❌ | 未実装 (将来拡充) |
| LZ4 Decompress | `LZ4_Decompress` | ❌ | 未実装 (将来拡充) |
| LZ4 Compress | `LZ4_Compress` | ❌ | 未実装 (将来拡充) |
| LZNT1 Decompress | `LZNT1_Decompress` | ❌ | 未実装 (将来拡充) |
| XPRESS Decompress | `XPRESS_Decompress` | ❌ | 未実装 (将来拡充) |
| XPRESS LZ77+Huffman Decompress | `XPRESS_LZ77+Huffman_Decompress` | ❌ | 未実装 (将来拡充) |

### Hashing

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Analyse hash | `Analyse_hash` | ❌ | 未実装 (将来拡充) |
| Generate all checksums | `Generate_all_checksums` | ❌ | 未実装 (将来拡充) |
| Generate all hashes | `Generate_all_hashes` | ❌ | 未実装 (将来拡充) |
| MD2 | `MD2` | ❌ | 未実装 (将来拡充) |
| MD4 | `MD4` | ❌ | 未実装 (将来拡充) |
| MD5 | `MD5` | ✅ | 初期実装 |
| MD6 | `MD6` | ❌ | 未実装 (将来拡充) |
| SHA0 | `SHA0` | ❌ | 未実装 (将来拡充) |
| SHA1 | `SHA1` | ✅ | 初期実装 |
| SHA2 | `SHA2` | ✅ | 初期実装 |
| SHA3 | `SHA3` | ❌ | 未実装 (将来拡充) |
| SM3 | `SM3` | ❌ | 未実装 (将来拡充) |
| Keccak | `Keccak` | ❌ | 未実装 (将来拡充) |
| Shake | `Shake` | ❌ | 未実装 (将来拡充) |
| RIPEMD | `RIPEMD` | ❌ | 未実装 (将来拡充) |
| HAS-160 | `HAS-160` | ❌ | 未実装 (将来拡充) |
| Whirlpool | `Whirlpool` | ❌ | 未実装 (将来拡充) |
| Snefru | `Snefru` | ❌ | 未実装 (将来拡充) |
| BLAKE2b | `BLAKE2b` | ❌ | 未実装 (将来拡充) |
| BLAKE2s | `BLAKE2s` | ❌ | 未実装 (将来拡充) |
| BLAKE3 | `BLAKE3` | ❌ | 未実装 (将来拡充) |
| Ascon Hash | `Ascon_Hash` | ❌ | 未実装 (将来拡充) |
| Ascon MAC | `Ascon_MAC` | ❌ | 未実装 (将来拡充) |
| GOST Hash | `GOST_Hash` | ❌ | 未実装 (将来拡充) |
| Streebog | `Streebog` | ❌ | 未実装 (将来拡充) |
| SSDEEP | `SSDEEP` | ❌ | 未実装 (将来拡充) |
| CTPH | `CTPH` | ❌ | 未実装 (将来拡充) |
| Compare SSDEEP hashes | `Compare_SSDEEP_hashes` | ❌ | 未実装 (将来拡充) |
| Compare CTPH hashes | `Compare_CTPH_hashes` | ❌ | 未実装 (将来拡充) |
| HMAC | `HMAC` | ❌ | 未実装 (将来拡充) |
| CMAC | `CMAC` | ❌ | 未実装 (将来拡充) |
| Bcrypt compare | `Bcrypt_compare` | ❌ | 未実装 (将来拡充) |
| Bcrypt parse | `Bcrypt_parse` | ❌ | 未実装 (将来拡充) |
| Argon2 | `Argon2` | ❌ | 未実装 (将来拡充) |
| Argon2 compare | `Argon2_compare` | ❌ | 未実装 (将来拡充) |
| NT Hash | `NT_Hash` | ❌ | 未実装 (将来拡充) |
| LM Hash | `LM_Hash` | ❌ | 未実装 (将来拡充) |
| MurmurHash3 | `MurmurHash3` | ❌ | 未実装 (将来拡充) |
| Fletcher-8 Checksum | `Fletcher-8_Checksum` | ❌ | 未実装 (将来拡充) |
| Fletcher-16 Checksum | `Fletcher-16_Checksum` | ❌ | 未実装 (将来拡充) |
| Fletcher-32 Checksum | `Fletcher-32_Checksum` | ❌ | 未実装 (将来拡充) |
| Fletcher-64 Checksum | `Fletcher-64_Checksum` | ❌ | 未実装 (将来拡充) |
| Adler-32 Checksum | `Adler-32_Checksum` | ❌ | 未実装 (将来拡充) |
| Luhn Checksum | `Luhn_Checksum` | ❌ | 未実装 (将来拡充) |
| CRC Checksum | `CRC_Checksum` | ❌ | 未実装 (将来拡充) |
| TCP/IP Checksum | `TCP/IP_Checksum` | ❌ | 未実装 (将来拡充) |
| XOR Checksum | `XOR_Checksum` | ❌ | 未実装 (将来拡充) |
| Parity Bit | `Parity_Bit` | ❌ | 未実装 (将来拡充) |

### Code tidy

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Syntax highlighter | `Syntax_highlighter` | ❌ | 未実装 (将来拡充) |
| Generic Code Beautify | `Generic_Code_Beautify` | ❌ | 未実装 (将来拡充) |
| JavaScript Parser | `JavaScript_Parser` | ❌ | 未実装 (将来拡充) |
| JavaScript Beautify | `JavaScript_Beautify` | ❌ | 未実装 (将来拡充) |
| JavaScript Minify | `JavaScript_Minify` | ❌ | 未実装 (将来拡充) |
| JSON Beautify | `JSON_Beautify` | ✅ | 初期実装 |
| JSON Minify | `JSON_Minify` | ✅ | 初期実装 |
| XML Beautify | `XML_Beautify` | ❌ | 未実装 (将来拡充) |
| XML Minify | `XML_Minify` | ❌ | 未実装 (将来拡充) |
| SQL Beautify | `SQL_Beautify` | ❌ | 未実装 (将来拡充) |
| SQL Minify | `SQL_Minify` | ❌ | 未実装 (将来拡充) |
| CSS Beautify | `CSS_Beautify` | ❌ | 未実装 (将来拡充) |
| CSS Minify | `CSS_Minify` | ❌ | 未実装 (将来拡充) |
| Jq | `Jq` | ❌ | 未実装 (将来拡充) |
| PHP Deserialize | `PHP_Deserialize` | ❌ | 未実装 (将来拡充) |
| PHP Serialize | `PHP_Serialize` | ❌ | 未実装 (将来拡充) |
| Microsoft Script Decoder | `Microsoft_Script_Decoder` | ❌ | 未実装 (将来拡充) |
| Strip HTML tags | `Strip_HTML_tags` | ❌ | 未実装 (将来拡充) |
| To Snake case | `To_Snake_case` | ❌ | 未実装 (将来拡充) |
| To Camel case | `To_Camel_case` | ❌ | 未実装 (将来拡充) |
| To Kebab case | `To_Kebab_case` | ❌ | 未実装 (将来拡充) |
| BSON serialise | `BSON_serialise` | ❌ | 未実装 (将来拡充) |
| BSON deserialise | `BSON_deserialise` | ❌ | 未実装 (将来拡充) |
| Render Markdown | `Render_Markdown` | ❌ | 未実装 (将来拡充) |

### Forensics

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Detect File Type | `Detect_File_Type` | ❌ | 未実装 (将来拡充) |
| Scan for Embedded Files | `Scan_for_Embedded_Files` | ❌ | 未実装 (将来拡充) |
| YARA Rules | `YARA_Rules` | ❌ | 未実装 (将来拡充) |
| Remove EXIF | `Remove_EXIF` | ❌ | 未実装 (将来拡充) |
| Extract RGBA | `Extract_RGBA` | ❌ | 未実装 (将来拡充) |
| View Bit Plane | `View_Bit_Plane` | ❌ | 未実装 (将来拡充) |
| Randomize Colour Palette | `Randomize_Colour_Palette` | ❌ | 未実装 (将来拡充) |
| Extract LSB | `Extract_LSB` | ❌ | 未実装 (将来拡充) |
| ELF Info | `ELF_Info` | ❌ | 未実装 (将来拡充) |

### Multimedia

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Render Image | `Render_Image` | ❌ | 未実装 (将来拡充) |
| Play Media | `Play_Media` | ❌ | 未実装 (将来拡充) |
| Generate Image | `Generate_Image` | ❌ | 未実装 (将来拡充) |
| Optical Character Recognition | `Optical_Character_Recognition` | ❌ | 未実装 (将来拡充) |
| Split Colour Channels | `Split_Colour_Channels` | ❌ | 未実装 (将来拡充) |
| Rotate Image | `Rotate_Image` | ❌ | 未実装 (将来拡充) |
| Resize Image | `Resize_Image` | ❌ | 未実装 (将来拡充) |
| Blur Image | `Blur_Image` | ❌ | 未実装 (将来拡充) |
| Dither Image | `Dither_Image` | ❌ | 未実装 (将来拡充) |
| Invert Image | `Invert_Image` | ❌ | 未実装 (将来拡充) |
| Flip Image | `Flip_Image` | ❌ | 未実装 (将来拡充) |
| Crop Image | `Crop_Image` | ❌ | 未実装 (将来拡充) |
| Image Brightness / Contrast | `Image_Brightness_/_Contrast` | ❌ | 未実装 (将来拡充) |
| Image Opacity | `Image_Opacity` | ❌ | 未実装 (将来拡充) |
| Image Filter | `Image_Filter` | ❌ | 未実装 (将来拡充) |
| Contain Image | `Contain_Image` | ❌ | 未実装 (将来拡充) |
| Cover Image | `Cover_Image` | ❌ | 未実装 (将来拡充) |
| Image Hue/Saturation/Lightness | `Image_Hue/Saturation/Lightness` | ❌ | 未実装 (将来拡充) |
| Sharpen Image | `Sharpen_Image` | ❌ | 未実装 (将来拡充) |
| Normalise Image | `Normalise_Image` | ❌ | 未実装 (将来拡充) |
| Convert Image Format | `Convert_Image_Format` | ❌ | 未実装 (将来拡充) |
| Add Text To Image | `Add_Text_To_Image` | ❌ | 未実装 (将来拡充) |
| Hex Density chart | `Hex_Density_chart` | ❌ | 未実装 (将来拡充) |
| Scatter chart | `Scatter_chart` | ❌ | 未実装 (将来拡充) |
| Series chart | `Series_chart` | ❌ | 未実装 (将来拡充) |
| Heatmap chart | `Heatmap_chart` | ❌ | 未実装 (将来拡充) |
| Render PDF | `Render_PDF` | ❌ | 未実装 (将来拡充) |

### Other

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Entropy | `Entropy` | ❌ | 未実装 (将来拡充) |
| Frequency distribution | `Frequency_distribution` | ❌ | 未実装 (将来拡充) |
| Index of Coincidence | `Index_of_Coincidence` | ❌ | 未実装 (将来拡充) |
| Chi Square | `Chi_Square` | ❌ | 未実装 (将来拡充) |
| P-list Viewer | `P-list_Viewer` | ❌ | 未実装 (将来拡充) |
| Disassemble x86 | `Disassemble_x86` | ❌ | 未実装 (将来拡充) |
| Disassemble ARM | `Disassemble_ARM` | ❌ | 未実装 (将来拡充) |
| Pseudo-Random Integer Generator | `Pseudo-Random_Integer_Generator` | ❌ | 未実装 (将来拡充) |
| Generate De Bruijn Sequence | `Generate_De_Bruijn_Sequence` | ❌ | 未実装 (将来拡充) |
| Generate UUID | `Generate_UUID` | ❌ | 未実装 (将来拡充) |
| Analyse UUID | `Analyse_UUID` | ❌ | 未実装 (将来拡充) |
| Generate TOTP | `Generate_TOTP` | ❌ | 未実装 (将来拡充) |
| Generate HOTP | `Generate_HOTP` | ❌ | 未実装 (将来拡充) |
| Generate QR Code | `Generate_QR_Code` | ❌ | 未実装 (将来拡充) |
| Parse QR Code | `Parse_QR_Code` | ❌ | 未実装 (将来拡充) |
| Haversine distance | `Haversine_distance` | ❌ | 未実装 (将来拡充) |
| HTML To Text | `HTML_To_Text` | ❌ | 未実装 (将来拡充) |
| Generate Lorem Ipsum | `Generate_Lorem_Ipsum` | ❌ | 未実装 (将来拡充) |
| Numberwang | `Numberwang` | ❌ | 未実装 (将来拡充) |
| XKCD Random Number | `XKCD_Random_Number` | ❌ | 未実装 (将来拡充) |
| Automated Validation Test Op | `Automated_Validation_Test_Op` | ❌ | 未実装 (将来拡充) |

### Flow control

| 公式名 | CyberChefGO ID | 状態 | 備考 |
|---|---|---|---|
| Magic | `Magic` | 🚧 | 制御フローは未実装、実行時に明示エラー |
| Fork | `Fork` | 🚧 | 制御フローは未実装、実行時に明示エラー |
| Subsection | `Subsection` | 🚧 | 制御フローは未実装、実行時に明示エラー |
| Merge | `Merge` | 🚧 | 制御フローは未実装、実行時に明示エラー |
| Register | `Register` | 🚧 | 制御フローは未実装、実行時に明示エラー |
| Label | `Label` | 🚧 | 制御フローは未実装、実行時に明示エラー |
| Jump | `Jump` | 🚧 | 制御フローは未実装、実行時に明示エラー |
| Conditional Jump | `Conditional_Jump` | 🚧 | 制御フローは未実装、実行時に明示エラー |
| Return | `Return` | 🚧 | 制御フローは未実装、実行時に明示エラー |
| Comment | `Comment` | 🚧 | 制御フローは未実装、実行時に明示エラー |

## 互換性の注意

以下は公式 CyberChef との差分・未対応項目です。実装済みであることを意味しません。

- **非互換 / 未対応**: 正規表現エンジンは公式の XRegExp ではなく Go の RE2 です。先読み・後方参照・再帰マッチなどの非バックトラッキング構文は使用できず、該当パターンはエラーになります。XRegExp 独自拡張構文にも未対応です。
- **非互換**: `Regular expression` の出力は公式の HTML ハイライト（`<span>` + `title` 属性）ではなく、素の `offset<TAB>一致文字列` 行リストです。キャプチャグループ一覧や「Total found」表示なども公式と同一ではありません。
- **仕様差**: `JSON Beautify` の `Sort Object Keys` は実装済みです（一度 materialize し、Go の `json.Marshal` / `MarshalIndent` で再エンコード）。公式のキー順序・数値表現と完全に同一とは限りません。`Formatted` による構文ハイライト表示も公式の HTML 表現とは異なります。
- **独自拡張**: `SHA256` / `SHA512` は公式に存在しない、`SHA2` のサイズを固定した便利別名です。公式の `SHA2` の引数（Size / Rounds の 2 系統）を完全に再現するものではありません。
- **未対応**: Deep link（`#recipe=...&input=...`）は簡易的な読み込みのみ対応し、公式の双方向同期や完全な形式互換はありません。
- **未対応**: `Gzip` の gzip ヘッダのオプション（`Filename (optional)` / `Comment (optional)`）は無視します。ヘッダにファイル名・コメントは書き込まれません。
- **未対応**: `Zlib Inflate` のバッファ調整オプション（`Start index` / `Initial output buffer size` / `Buffer expansion type` / `Resize buffer after decompression` / `Verify result`）は無視します。
- **仕様差**: `URL Decode` はパーセントデコードを行い、既定で `+` を空白に置き換えます（`Treat "+" as space = true`）。公式のフォールバック動作（`unescape`）とは同一ではありません。

## カタログの再生成・更新

公式のカテゴリ・操作名スナップショットは `tools/data/Categories.json` に保存しています。カタログを再生成するには、リポジトリルートで次を実行します。

```sh
node tools/gen_catalog.mjs
```

このコマンドは `tools/data/Categories.json` を読み込み、`Favourites` を除外し、重複を除いた操作名とカテゴリを `internal/catalog/official_ops.json` に書き出します。スナップショットを更新した場合は、このコマンドを再実行して本表の「対応状況一覧（全506件）」も更新してください。

## Memory behaviour

The following operations process input incrementally with bounded working memory: MD2, MD4, SHA0, SM3, HAS-160 and the other streaming hash runners; CRC Checksum and Generate all checksums (the latter updates all selected CRC, Adler and Fletcher states in one pass); To/From Hex, To/From Base64, Gzip and XOR. AES, DES and Triple DES stream ECB, CBC, CTR, CFB and OFB; Blowfish, RC2, PRESENT, Twofish and SM4 stream their supported block modes. RC6 streams CTR, CFB, OFB and CBC/ECB with PKCS5 or no padding. TEA and XTEA stream complete blocks. ChaCha, Salsa20, XSalsa20, Rabbit and CipherSaber2 stream; RC4 and RC4 Drop stream with UTF8 or Latin1 input and Hex, Base64 or Latin1 output.

Whole-input implementations have operation-specific limits. AES-GCM, other non-streaming symmetric operations, remaining RC4 format combinations, RC6 ZERO/BIT/RANDOM padding, classic ciphers, Base32/45/58/62 conversion, Generate all hashes and password-hash inputs are limited to 8 MiB. Base58 and Base62 convert the entire value as an integer. MD6, BLAKE3, many structured and text parsers, and code-tidy operations have a 32 MiB input limit. Ascon Hash, Ascon MAC and CMAC currently buffer up to 64 MiB. Image operations limit compressed input to 64 MiB and decoded/generated images to 16 million pixels; charts limit input to 8 MiB. Argon2 memory cost is capped at 65536 KiB for both hashing and verification.

This inventory remains incomplete: some buffering implementations, including non-streaming cipher modes and formats, need conversion or closer cap and mode review. Some code still uses limited in-memory reads rather than the common materialization helper. Do not assume every operation marked `stream` has bounded memory until that audit is complete.
