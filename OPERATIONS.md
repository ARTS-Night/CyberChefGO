# CyberChefGO 操作対応表 (v0.2)

CyberChefGO は GCHQ CyberChef の軽量な再実装です。公式カタログ（`internal/catalog/official_ops.json`、全 506 件）を基準に、現在の対応状況をまとめました。操作名・カテゴリ・引数定義は公式リポジトリのスナップショットを参考にした事実情報のみを使用しています（詳細は `THIRD_PARTY_NOTICES.md`）。

## 状態の意味

| 状態 | 意味 |
|---|---|
| ✅ 実装済み | CyberChefGO の recipe として実行可能です。 |
| 🚧 宣言済み・意図的に未対応 | カタログには宣言されているものの、制御フローなどを意図的に未対応とし、レシピ実行時に明示的なエラーを返します。 |
| ❌ 未実装 | 現在は未実装です（OCR・Snefru など、理由は下記「互換性の注意」を参照）。 |

## 対応状況一覧

<!-- BEGIN GENERATED OPERATIONS -->

全 508 件: ✅ 実装済み 508 件 / 🚧 制御フロー未対応 0 件 / ❌ 未実装 0 件。この表は `go run ./tools/genops` が実際の登録状態から生成します（手で編集しないでください）。

| CyberChef 操作名 | recipe ID | カテゴリ | 状態 | 処理方式 | ingredients (name: type = default) |
|---|---|---|---|---|---|
| ADD | `ADD` | Arithmetic / Logic | ✅ | stream | `Key: toggleString = map[option:Hex string:]` |
| AND | `AND` | Arithmetic / Logic | ✅ | stream | `Key: toggleString = map[option:Hex string:]` |
| Bit shift left | `Bit_shift_left` | Arithmetic / Logic | ✅ | stream | `Amount: number = 1` |
| Bit shift right | `Bit_shift_right` | Arithmetic / Logic | ✅ | stream | `Amount: number = 1`, `Type: option = Logical shift` |
| Cartesian Product | `Cartesian_Product` | Arithmetic / Logic | ✅ | materialize | `Sample delimiter: binaryString = \n\n`, `Item delimiter: binaryString = ,` |
| Divide | `Divide` | Arithmetic / Logic | ✅ | materialize | `Delimiter: option = Line feed` |
| Extended GCD | `Extended_GCD` | Arithmetic / Logic | ✅ | materialize | `Value a: string = `, `Value b: string = ` |
| MOD | `MOD` | Arithmetic / Logic | ✅ | materialize | `Modulus: number = 2`, `Delimiter: option = Line feed` |
| Mean | `Mean` | Arithmetic / Logic | ✅ | materialize | `Delimiter: option = Line feed` |
| Median | `Median` | Arithmetic / Logic | ✅ | materialize | `Delimiter: option = Line feed` |
| Modular Exponentiation | `Modular_Exponentiation` | Arithmetic / Logic | ✅ | materialize | `Base: string = `, `Modulus: string = 1`, `Exponent: string = ` |
| Modular Inverse | `Modular_Inverse` | Arithmetic / Logic | ✅ | materialize | `Value (a): string = `, `Modulus (m): string = ` |
| Multiply | `Multiply` | Arithmetic / Logic | ✅ | materialize | `Delimiter: option = Line feed` |
| NOT | `NOT` | Arithmetic / Logic | ✅ | stream | — |
| OR | `OR` | Arithmetic / Logic | ✅ | stream | `Key: toggleString = map[option:Hex string:]` |
| Power Set | `Power_Set` | Arithmetic / Logic | ✅ | materialize | `Item delimiter: binaryString = ,` |
| Rotate left | `Rotate_left` | Arithmetic / Logic | ✅ | materialize | `Amount: number = 1`, `Carry through: boolean = false` |
| Rotate right | `Rotate_right` | Arithmetic / Logic | ✅ | materialize | `Amount: number = 1`, `Carry through: boolean = false` |
| SUB | `SUB` | Arithmetic / Logic | ✅ | stream | `Key: toggleString = map[option:Hex string:]` |
| Set Difference | `Set_Difference` | Arithmetic / Logic | ✅ | materialize | `Sample delimiter: binaryString = \n\n`, `Item delimiter: binaryString = ,` |
| Set Intersection | `Set_Intersection` | Arithmetic / Logic | ✅ | materialize | `Sample delimiter: binaryString = \n\n`, `Item delimiter: binaryString = ,` |
| Set Union | `Set_Union` | Arithmetic / Logic | ✅ | materialize | `Sample delimiter: binaryString = \n\n`, `Item delimiter: binaryString = ,` |
| Standard Deviation | `Standard_Deviation` | Arithmetic / Logic | ✅ | materialize | `Delimiter: option = Line feed` |
| Subtract | `Subtract` | Arithmetic / Logic | ✅ | materialize | `Delimiter: option = Line feed` |
| Sum | `Sum` | Arithmetic / Logic | ✅ | materialize | `Delimiter: option = Line feed` |
| Symmetric Difference | `Symmetric_Difference` | Arithmetic / Logic | ✅ | materialize | `Sample delimiter: binaryString = \n\n`, `Item delimiter: binaryString = ,` |
| A1Z26 Cipher Decode | `A1Z26_Cipher_Decode` | Classic ciphers | ✅ | materialize | `Delimiter: option = Space` |
| A1Z26 Cipher Encode | `A1Z26_Cipher_Encode` | Classic ciphers | ✅ | materialize | `Delimiter: option = Space` |
| Affine Cipher Decode | `Affine_Cipher_Decode` | Classic ciphers | ✅ | materialize | `a: number = 1`, `b: number = 0` |
| Affine Cipher Encode | `Affine_Cipher_Encode` | Classic ciphers | ✅ | materialize | `a: number = 1`, `b: number = 0` |
| Atbash Cipher | `Atbash_Cipher` | Classic ciphers | ✅ | materialize | — |
| Bacon Cipher Decode | `Bacon_Cipher_Decode` | Classic ciphers | ✅ | materialize | `Alphabet: option = Standard (I=J and U=V)`, `Translation: option = 0/1`, `Invert Translation: boolean = false` |
| Bacon Cipher Encode | `Bacon_Cipher_Encode` | Classic ciphers | ✅ | materialize | `Alphabet: option = Standard (I=J and U=V)`, `Translation: option = 0/1`, `Keep extra characters: boolean = false`, `Invert Translation: boolean = false` |
| Bifid Cipher Decode | `Bifid_Cipher_Decode` | Classic ciphers | ✅ | materialize | `Keyword: string = ` |
| Bifid Cipher Encode | `Bifid_Cipher_Encode` | Classic ciphers | ✅ | materialize | `Keyword: string = ` |
| Caesar Box Cipher | `Caesar_Box_Cipher` | Classic ciphers | ✅ | materialize | `Box Height: number = 1` |
| From Morse Code | `From_Morse_Code` | Classic ciphers | ✅ | materialize | `Letter delimiter: option = Space`, `Word delimiter: option = Line feed` |
| ROT13 Brute Force | `ROT13_Brute_Force` | Classic ciphers | ✅ | materialize | `Rotate lower case chars: boolean = true`, `Rotate upper case chars: boolean = true`, `Rotate numbers: boolean = false`, `Sample length: number = 100`, `Sample offset: number = 0`, `Print amount: boolean = true`, `Crib (known plaintext string): string = ` |
| ROT47 | `ROT47` | Classic ciphers | ✅ | materialize | `Amount: number = 47` |
| ROT47 Brute Force | `ROT47_Brute_Force` | Classic ciphers | ✅ | materialize | `Sample length: number = 100`, `Sample offset: number = 0`, `Print amount: boolean = true`, `Crib (known plaintext string): string = ` |
| ROT8000 | `ROT8000` | Classic ciphers | ✅ | materialize | — |
| Rail Fence Cipher Decode | `Rail_Fence_Cipher_Decode` | Classic ciphers | ✅ | materialize | `Key: number = 2`, `Offset: number = 0` |
| Rail Fence Cipher Encode | `Rail_Fence_Cipher_Encode` | Classic ciphers | ✅ | materialize | `Key: number = 2`, `Offset: number = 0` |
| Substitute | `Substitute` | Classic ciphers | ✅ | materialize | `Plaintext: binaryString = ABCDEFGHIJKLMNOPQRSTUVWX…`, `Ciphertext: binaryString = XYZABCDEFGHIJKLMNOPQRSTU…`, `Ignore case: boolean = false` |
| To Morse Code | `To_Morse_Code` | Classic ciphers | ✅ | materialize | `Format options: option = -/.`, `Letter delimiter: option = Space`, `Word delimiter: option = Line feed` |
| Vigenère Decode | `Vigenère_Decode` | Classic ciphers | ✅ | materialize | `Key: string = ` |
| Vigenère Encode | `Vigenère_Encode` | Classic ciphers | ✅ | materialize | `Key: string = ` |
| Microsoft Script Decoder | `Microsoft_Script_Decoder` | Code | ✅ | materialize | — |
| BSON deserialise | `BSON_deserialise` | Code tidy | ✅ | materialize | — |
| BSON serialise | `BSON_serialise` | Code tidy | ✅ | materialize | — |
| CSS Beautify | `CSS_Beautify` | Code tidy | ✅ | materialize | `Indent string: binaryShortString = 	` |
| CSS Minify | `CSS_Minify` | Code tidy | ✅ | materialize | `Preserve comments: boolean = false` |
| Generic Code Beautify | `Generic_Code_Beautify` | Code tidy | ✅ | materialize | — |
| JavaScript Beautify | `JavaScript_Beautify` | Code tidy | ✅ | materialize | `Indent string: binaryShortString = \t`, `Quotes: option = Auto`, `Semicolons before closing braces: boolean = true`, `Include comments: boolean = true` |
| JavaScript Minify | `JavaScript_Minify` | Code tidy | ✅ | materialize | — |
| JavaScript Parser | `JavaScript_Parser` | Code tidy | ✅ | materialize | `Location: boolean = false`, `Range: boolean = false`, `Tolerant: boolean = false`, `Source type: option = Script` |
| Jq | `Jq` | Code tidy | ✅ | materialize | `Query: string = `, `Raw: boolean = false` |
| PHP Deserialize | `PHP_Deserialize` | Code tidy | ✅ | stream | `Output valid JSON: boolean = true` |
| PHP Serialize | `PHP_Serialize` | Code tidy | ✅ | stream | — |
| Render Markdown | `Render_Markdown` | Code tidy | ✅ | materialize | `Autoconvert URLs to links: boolean = false`, `Enable syntax highlighting: boolean = true`, `Open links in new tab.: boolean = false` |
| SQL Beautify | `SQL_Beautify` | Code tidy | ✅ | materialize | `Indent string: binaryShortString = 	` |
| SQL Minify | `SQL_Minify` | Code tidy | ✅ | materialize | — |
| Syntax highlighter | `Syntax_highlighter` | Code tidy | ✅ | materialize | `Language: option = auto detect` |
| To Camel case | `To_Camel_case` | Code tidy | ✅ | stream | `Attempt to be context aware: boolean = false` |
| To Kebab case | `To_Kebab_case` | Code tidy | ✅ | stream | `Attempt to be context aware: boolean = false` |
| To Snake case | `To_Snake_case` | Code tidy | ✅ | stream | `Attempt to be context aware: boolean = false` |
| XML Beautify | `XML_Beautify` | Code tidy | ✅ | materialize | `Indent string: binaryShortString = 	` |
| XML Minify | `XML_Minify` | Code tidy | ✅ | materialize | `Preserve comments: boolean = false` |
| Bzip2 Compress | `Bzip2_Compress` | Compression | ✅ | stream | `Block size (100s of kb): number = 9`, `Work factor: number = 30` |
| Bzip2 Decompress | `Bzip2_Decompress` | Compression | ✅ | stream | `Use low-memory, slower decompression algorithm: boolean = false` |
| Gunzip | `Gunzip` | Compression | ✅ | stream | — |
| Gzip | `Gzip` | Compression | ✅ | stream | `Compression type: option = Dynamic Huffman Coding`, `Filename (optional): string = `, `Comment (optional): string = `, `Include file checksum: boolean = false` |
| LZ4 Compress | `LZ4_Compress` | Compression | ✅ | stream | — |
| LZ4 Decompress | `LZ4_Decompress` | Compression | ✅ | stream | — |
| LZMA Compress | `LZMA_Compress` | Compression | ✅ | stream | `Compression Mode: option = 7` |
| LZMA Decompress | `LZMA_Decompress` | Compression | ✅ | stream | — |
| LZNT1 Decompress | `LZNT1_Decompress` | Compression | ✅ | materialize | — |
| LZString Compress | `LZString_Compress` | Compression | ✅ | materialize | `Compression Format: option = default` |
| LZString Decompress | `LZString_Decompress` | Compression | ✅ | materialize | `Compression Format: option = default` |
| Raw Deflate | `Raw_Deflate` | Compression | ✅ | stream | `Compression type: option = Dynamic Huffman Coding` |
| Raw Inflate | `Raw_Inflate` | Compression | ✅ | stream | `Start index: number = 0`, `Initial output buffer size: number = 0`, `Buffer expansion type: option = Adaptive`, `Resize buffer after decompression: boolean = false`, `Verify result: boolean = false` |
| Tar | `Tar` | Compression | ✅ | stream | `Filename: string = file.txt` |
| Untar | `Untar` | Compression | ✅ | stream | — |
| Unzip | `Unzip` | Compression | ✅ | stream | `Password: binaryString = `, `Verify result: boolean = false` |
| XPRESS Decompress | `XPRESS_Decompress` | Compression | ✅ | materialize | — |
| XPRESS LZ77+Huffman Decompress | `XPRESS_LZ77+Huffman_Decompress` | Compression | ✅ | materialize | `Decompressed size: number = 4096` |
| Zip | `Zip` | Compression | ✅ | stream | `Filename: string = file.txt`, `Comment: string = `, `Password: binaryString = `, `Compression method: option = Deflate`, `Operating system: option = MSDOS`, `Compression type: option = Dynamic Huffman Coding` |
| Zlib Deflate | `Zlib_Deflate` | Compression | ✅ | stream | `Compression type: option = Dynamic Huffman Coding` |
| Zlib Inflate | `Zlib_Inflate` | Compression | ✅ | stream | `Start index: number = 0`, `Initial output buffer size: number = 0`, `Buffer expansion type: option = Adaptive`, `Resize buffer after decompression: boolean = false`, `Verify result: boolean = false` |
| AMF Decode | `AMF_Decode` | Data format | ✅ | — | `Format: option = AMF3` |
| AMF Encode | `AMF_Encode` | Data format | ✅ | — | `Format: option = AMF3` |
| Avro to JSON | `Avro_to_JSON` | Data format | ✅ | materialize | `Force Valid JSON: boolean = true` |
| CBOR Decode | `CBOR_Decode` | Data format | ✅ | materialize | — |
| CBOR Encode | `CBOR_Encode` | Data format | ✅ | materialize | — |
| CSV to JSON | `CSV_to_JSON` | Data format | ✅ | materialize | `Cell delimiters: binaryShortString = ,`, `Row delimiters: binaryShortString = \r\n`, `Format: option = Array of dictionaries` |
| Caret/M-decode | `Caret/M-decode` | Data format | ✅ | — | — |
| Change IP format | `Change_IP_format` | Data format | ✅ | — | `Input format: option = Dotted Decimal`, `Output format: option = Dotted Decimal` |
| Convert co-ordinate format | `Convert_co-ordinate_format` | Data format | ✅ | materialize | `Input Format: option = Auto`, `Input Delimiter: option = Auto`, `Output Format: option = Degrees Minutes Seconds`, `Output Delimiter: option = Space`, `Include Compass Directions: option = None`, `Precision: number = 3` |
| Decode text | `Decode_text` | Data format | ✅ | — | `Encoding: option = UTF-8 (65001)` |
| Encode text | `Encode_text` | Data format | ✅ | — | `Encoding: option = UTF-8 (65001)` |
| Escape Smart Characters | `Escape_Smart_Characters` | Data format | ✅ | stream | `Unmappable characters: option = Include` |
| Escape Unicode Characters | `Escape_Unicode_Characters` | Data format | ✅ | stream | `Prefix: option = \u`, `Encode all chars: boolean = false`, `Padding: number = 4`, `Uppercase hex: boolean = true` |
| From BCD | `From_BCD` | Data format | ✅ | stream | `Scheme: option = 8 4 2 1`, `Packed: boolean = true`, `Signed: boolean = false`, `Input format: option = Nibbles` |
| From Base | `From_Base` | Data format | ✅ | stream | `Radix: number = 36` |
| From Base32 | `From_Base32` | Data format | ✅ | materialize | `Alphabet: editableOption = A-Z2-7=`, `Remove non-alphabet chars: boolean = true` |
| From Base45 | `From_Base45` | Data format | ✅ | materialize | `Alphabet: string = 0-9A-Z $%*+\-./:`, `Remove non-alphabet chars: boolean = true` |
| From Base58 | `From_Base58` | Data format | ✅ | materialize | `Alphabet: editableOption = 123456789ABCDEFGHJKLMNPQ…`, `Remove non-alphabet chars: boolean = true` |
| From Base62 | `From_Base62` | Data format | ✅ | materialize | `Alphabet: string = 0-9A-Za-z` |
| From Base64 | `From_Base64` | Data format | ✅ | stream | `Alphabet: option = A-Za-z0-9+/=`, `Remove non-alphabet chars: boolean = true`, `Strict mode: boolean = false` |
| From Base85 | `From_Base85` | Data format | ✅ | stream | `Alphabet: editableOption = !-u`, `Remove non-alphabet chars: boolean = true`, `All-zero group char: binaryShortString = z` |
| From Base92 | `From_Base92` | Data format | ✅ | stream | — |
| From Bech32 | `From_Bech32` | Data format | ✅ | stream | `Encoding: option = Auto-detect`, `Output Format: option = Raw` |
| From Binary | `From_Binary` | Data format | ✅ | stream | `Delimiter: option = Space`, `Byte Length: number = 8` |
| From Braille | `From_Braille` | Data format | ✅ | stream | — |
| From COBS | `From_COBS` | Data format | ✅ | stream | — |
| From Charcode | `From_Charcode` | Data format | ✅ | stream | `Delimiter: option = Space`, `Base: number = 16` |
| From Decimal | `From_Decimal` | Data format | ✅ | stream | `Delimiter: option = Space`, `Support signed values: boolean = false` |
| From Float | `From_Float` | Data format | ✅ | stream | `Endianness: option = Big Endian`, `Size: option = Float (4 bytes)`, `Delimiter: option = Space` |
| From HTML Entity | `From_HTML_Entity` | Data format | ✅ | stream | — |
| From Hex | `From_Hex` | Data format | ✅ | stream | `Delimiter: option = Auto` |
| From Hex Content | `From_Hex_Content` | Data format | ✅ | stream | — |
| From Hexdump | `From_Hexdump` | Data format | ✅ | stream | — |
| From MessagePack | `From_MessagePack` | Data format | ✅ | materialize | — |
| From Modhex | `From_Modhex` | Data format | ✅ | stream | `Delimiter: option = Auto` |
| From Octal | `From_Octal` | Data format | ✅ | stream | `Delimiter: option = Space` |
| From Punycode | `From_Punycode` | Data format | ✅ | stream | `Internationalised domain name: boolean = false` |
| From Quoted Printable | `From_Quoted_Printable` | Data format | ✅ | stream | — |
| Hex to PEM | `Hex_to_PEM` | Data format | ✅ | — | `Header string: string = CERTIFICATE` |
| JSON to CSV | `JSON_to_CSV` | Data format | ✅ | materialize | `Cell delimiter: binaryShortString = ,`, `Row delimiter: binaryShortString = \r\n` |
| JSON to YAML | `JSON_to_YAML` | Data format | ✅ | materialize | — |
| MIME Decoding | `MIME_Decoding` | Data format | ✅ | — | — |
| Normalise Unicode | `Normalise_Unicode` | Data format | ✅ | — | `Normal Form: option = NFD` |
| PEM to Hex | `PEM_to_Hex` | Data format | ✅ | — | — |
| Parse ASN.1 hex string | `Parse_ASN.1_hex_string` | Data format | ✅ | — | `Starting index: number = 0`, `Truncate octet strings longer than: number = 32` |
| Parse TLV | `Parse_TLV` | Data format | ✅ | — | `Type/Key size: number = 1`, `Length size: number = 1`, `Use BER: boolean = false` |
| Rison Decode | `Rison_Decode` | Data format | ✅ | materialize | `Decode Option: editableOption = Decode` |
| Rison Encode | `Rison_Encode` | Data format | ✅ | materialize | `Encode Option: option = Encode` |
| Show Base64 offsets | `Show_Base64_offsets` | Data format | ✅ | — | `Alphabet: binaryString = A-Za-z0-9+/=`, `Show variable chars and padding: boolean = true`, `Input format: option = Raw` |
| Show on map | `Show_on_map` | Data format | ✅ | materialize | `Zoom Level: number = 13`, `Input Format: option = Auto`, `Input Delimiter: option = Auto` |
| Swap endianness | `Swap_endianness` | Data format | ✅ | — | `Data format: option = Hex`, `Word length (bytes): number = 4`, `Pad incomplete words: boolean = true` |
| Text Encoding Brute Force | `Text_Encoding_Brute_Force` | Data format | ✅ | — | `Mode: option = Encode` |
| Text-Integer Conversion | `Text-Integer_Conversion` | Data format | ✅ | — | `Output format: option = String` |
| To BCD | `To_BCD` | Data format | ✅ | stream | `Scheme: option = 8 4 2 1`, `Packed: boolean = true`, `Signed: boolean = false`, `Output format: option = Nibbles` |
| To Base | `To_Base` | Data format | ✅ | stream | `Radix: number = 36` |
| To Base32 | `To_Base32` | Data format | ✅ | materialize | `Alphabet: editableOption = A-Z2-7=` |
| To Base45 | `To_Base45` | Data format | ✅ | materialize | `Alphabet: string = 0-9A-Z $%*+\-./:` |
| To Base58 | `To_Base58` | Data format | ✅ | materialize | `Alphabet: editableOption = 123456789ABCDEFGHJKLMNPQ…` |
| To Base62 | `To_Base62` | Data format | ✅ | materialize | `Alphabet: string = 0-9A-Za-z` |
| To Base64 | `To_Base64` | Data format | ✅ | stream | `Alphabet: option = A-Za-z0-9+/=` |
| To Base85 | `To_Base85` | Data format | ✅ | stream | `Alphabet: editableOption = !-u`, `Include delimiter: boolean = false` |
| To Base92 | `To_Base92` | Data format | ✅ | stream | — |
| To Bech32 | `To_Bech32` | Data format | ✅ | stream | `Human-Readable Part (HRP): string = bc`, `Encoding: option = Bech32`, `Input Format: option = Raw bytes`, `Mode: option = Generic`, `Witness Version: number = 0` |
| To Binary | `To_Binary` | Data format | ✅ | stream | `Delimiter: option = Space`, `Byte Length: number = 8` |
| To Braille | `To_Braille` | Data format | ✅ | stream | — |
| To COBS | `To_COBS` | Data format | ✅ | stream | — |
| To Charcode | `To_Charcode` | Data format | ✅ | stream | `Delimiter: option = Space`, `Base: number = 16` |
| To Decimal | `To_Decimal` | Data format | ✅ | stream | `Delimiter: option = Space`, `Support signed values: boolean = false` |
| To Float | `To_Float` | Data format | ✅ | stream | `Endianness: option = Big Endian`, `Size: option = Float (4 bytes)`, `Delimiter: option = Space` |
| To HTML Entity | `To_HTML_Entity` | Data format | ✅ | stream | `Convert all characters: boolean = false`, `Convert to: option = Named entities` |
| To Hex | `To_Hex` | Data format | ✅ | stream | `Delimiter: option = None`, `Bytes per line: number = 0` |
| To Hex Content | `To_Hex_Content` | Data format | ✅ | stream | `Convert: option = Only special chars`, `Print spaces between bytes: boolean = false` |
| To Hexdump | `To_Hexdump` | Data format | ✅ | stream | `Width: number = 16`, `Upper case hex: boolean = false`, `Include final length: boolean = false`, `UNIX format: boolean = false` |
| To MessagePack | `To_MessagePack` | Data format | ✅ | materialize | — |
| To Modhex | `To_Modhex` | Data format | ✅ | stream | `Delimiter: option = Space`, `Bytes per line: number = 0` |
| To Octal | `To_Octal` | Data format | ✅ | stream | `Delimiter: option = Space` |
| To Punycode | `To_Punycode` | Data format | ✅ | stream | `Internationalised domain name: boolean = false` |
| To Quoted Printable | `To_Quoted_Printable` | Data format | ✅ | stream | — |
| URL Decode | `URL_Decode` | Data format | ✅ | stream | `Treat "+" as space: boolean = true` |
| URL Encode | `URL_Encode` | Data format | ✅ | stream | `Encode all special chars: boolean = false` |
| Unescape Unicode Characters | `Unescape_Unicode_Characters` | Data format | ✅ | stream | `Prefix: option = \u` |
| YAML to JSON | `YAML_to_JSON` | Data format | ✅ | materialize | — |
| DateTime Delta | `DateTime_Delta` | Date / Time | ✅ | materialize | `Built in formats: option = Standard date and time`, `Input format string: binaryString = DD/MM/YYYY HH:mm:ss`, `Time Operation: option = Add`, `Days: number = 0`, `Hours: number = 0`, `Minutes: number = 0`, `Seconds: number = 0` |
| From UNIX Timestamp | `From_UNIX_Timestamp` | Date / Time | ✅ | materialize | `Units: option = Seconds (s)` |
| Get Time | `Get_Time` | Date / Time | ✅ | materialize | `Granularity: option = Seconds (s)` |
| Parse DateTime | `Parse_DateTime` | Date / Time | ✅ | materialize | `Built in formats: option = Standard date and time`, `Input format string: binaryString = DD/MM/YYYY HH:mm:ss`, `Input timezone: option = UTC` |
| To UNIX Timestamp | `To_UNIX_Timestamp` | Date / Time | ✅ | materialize | `Units: option = Seconds (s)`, `Treat as UTC: boolean = true`, `Show parsed datetime: boolean = true` |
| Translate DateTime Format | `Translate_DateTime_Format` | Date / Time | ✅ | materialize | `Built in formats: option = Standard date and time`, `Input format string: binaryString = DD/MM/YYYY HH:mm:ss`, `Input timezone: option = UTC`, `Output format string: binaryString = dddd Do MMMM YYYY HH:mm:…`, `Output timezone: option = UTC` |
| UNIX Timestamp to Windows Filetime | `UNIX_Timestamp_to_Windows_Filetime` | Date / Time | ✅ | materialize | `Input units: option = Seconds (s)`, `Output format: option = Decimal` |
| Windows Filetime to UNIX Timestamp | `Windows_Filetime_to_UNIX_Timestamp` | Date / Time | ✅ | materialize | `Output units: option = Seconds (s)`, `Input format: option = Decimal` |
| Strip HTML tags | `Strip_HTML_tags` | Default | ✅ | materialize | `Remove indentation: boolean = true`, `Remove excess line breaks: boolean = true` |
| AES Decrypt | `AES_Decrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Hex`, `Output: option = Raw`, `GCM Tag: toggleString = map[option:Hex string:]`, `Additional Authenticated Data: toggleString = map[option:Hex string:]` |
| AES Encrypt | `AES_Encrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Raw`, `Output: option = Hex`, `Additional Authenticated Data: toggleString = map[option:Hex string:]` |
| AES Key Unwrap | `AES_Key_Unwrap` | Encryption / Encoding | ✅ | materialize | `Key (KEK): toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:a6…`, `Input: option = Hex`, `Output: option = Hex` |
| AES Key Wrap | `AES_Key_Wrap` | Encryption / Encoding | ✅ | materialize | `Key (KEK): toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:a6…`, `Input: option = Hex`, `Output: option = Hex` |
| Ascon Decrypt | `Ascon_Decrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `Nonce: toggleString = map[option:Hex string:]`, `Additional data: toggleString = map[option:Hex string:]`, `Variant: option = Ascon-128`, `Tag handling: option = Append`, `Tag: toggleString = map[option:Hex string:]`, `Input: option = Hex`, `Output: option = Raw` |
| Ascon Encrypt | `Ascon_Encrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `Nonce: toggleString = map[option:Hex string:]`, `Additional data: toggleString = map[option:Hex string:]`, `Variant: option = Ascon-128`, `Tag handling: option = Append`, `Tag: toggleString = map[option:Hex string:]`, `Input: option = Raw`, `Output: option = Hex` |
| Blowfish Decrypt | `Blowfish_Decrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Hex`, `Output: option = Raw` |
| Blowfish Encrypt | `Blowfish_Encrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Raw`, `Output: option = Hex` |
| Bombe | `Bombe` | Encryption / Encoding | ✅ | materialize | `Model: argSelector = 3-rotor`, `Left-most (4th) rotor: editableOption = LEYJVCNIXWPBQMDRTAKZGFUH…`, `Left-hand rotor: editableOption = EKMFLGDQVZNTOWYHXUSPAIBR…`, `Middle rotor: editableOption = AJDKSIRUXBLHWTMCQGZNPYFV…`, `Right-hand rotor: editableOption = BDFHJLCPRTXVZNYEIWGAKMUS…`, `Reflector: editableOption = AY BR CU DH EQ FS GL IP …`, `Crib: string = `, `Crib offset: number = 0`, `Use checking machine: boolean = true` |
| Cetacean Cipher Decode | `Cetacean_Cipher_Decode` | Encryption / Encoding | ✅ | materialize | — |
| Cetacean Cipher Encode | `Cetacean_Cipher_Encode` | Encryption / Encoding | ✅ | materialize | — |
| ChaCha | `ChaCha` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `Nonce: toggleString = map[option:Hex string:]`, `Counter: number = 0`, `Rounds: option = 20`, `Input: option = Hex`, `Output: option = Raw` |
| CipherSaber2 Decrypt | `CipherSaber2_Decrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `Rounds: number = 20` |
| CipherSaber2 Encrypt | `CipherSaber2_Encrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `Rounds: number = 20` |
| Citrix CTX1 Decode | `Citrix_CTX1_Decode` | Encryption / Encoding | ✅ | materialize | — |
| Citrix CTX1 Encode | `Citrix_CTX1_Encode` | Encryption / Encoding | ✅ | materialize | — |
| Colossus | `Colossus` | Encryption / Encoding | ✅ | materialize | `Input: label = `, `Pattern: option = KH Pattern`, `QBusZ: option = `, `QBusΧ: option = `, `QBusΨ: option = `, `Limitation: option = None`, `K Rack Option: argSelector = Select Program`, `Program to run: option = `, `K Rack: Conditional: label = `, `R1-Q1: editableOptionShort = `, `R1-Q2: editableOptionShort = `, `R1-Q3: editableOptionShort = `, `R1-Q4: editableOptionShort = `, `R1-Q5: editableOptionShort = `, `R1-Negate: boolean = false`, `R1-Counter: option = `, `R2-Q1: editableOptionShort = `, `R2-Q2: editableOptionShort = `, `R2-Q3: editableOptionShort = `, `R2-Q4: editableOptionShort = `, `R2-Q5: editableOptionShort = `, `R2-Negate: boolean = false`, `R2-Counter: option = `, `R3-Q1: editableOptionShort = `, `R3-Q2: editableOptionShort = `, `R3-Q3: editableOptionShort = `, `R3-Q4: editableOptionShort = `, `R3-Q5: editableOptionShort = `, `R3-Negate: boolean = false`, `R3-Counter: option = `, `Negate All: boolean = false`, `K Rack: Addition: label = `, `Add-Q1: boolean = false`, `Add-Q2: boolean = false`, `Add-Q3: boolean = false`, `Add-Q4: boolean = false`, `Add-Q5: boolean = false`, `Add-Equals: editableOptionShort = `, `Add-Counter1: boolean = false`, `Add Negate All: boolean = false`, `Total Motor: editableOptionShort = `, `Master Control Panel: label = `, `Set Total: number = 0`, `Fast Step: option = `, `Slow Step: option = `, `Start Χ1: number = 1`, `Start Χ2: number = 1`, `Start Χ3: number = 1`, `Start Χ4: number = 1`, `Start Χ5: number = 1`, `Start M61: number = 1`, `Start M37: number = 1`, `Start Ψ1: number = 1`, `Start Ψ2: number = 1`, `Start Ψ3: number = 1`, `Start Ψ4: number = 1`, `Start Ψ5: number = 1` |
| DES Decrypt | `DES_Decrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Hex`, `Output: option = Raw` |
| DES Encrypt | `DES_Encrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Raw`, `Output: option = Hex` |
| Derive EVP key | `Derive_EVP_key` | Encryption / Encoding | ✅ | materialize | `Passphrase: toggleString = map[option:UTF8 string:]`, `Key size: number = 128`, `Iterations: number = 1`, `Hashing function: option = SHA1`, `Salt: toggleString = map[option:Hex string:]` |
| Enigma | `Enigma` | Encryption / Encoding | ✅ | stream | `Model: argSelector = 3-rotor`, `Left-most (4th) rotor: editableOption = LEYJVCNIXWPBQMDRTAKZGFUH…`, `Left-most rotor ring setting: option = A`, `Left-most rotor initial value: option = A`, `Left-hand rotor: editableOption = EKMFLGDQVZNTOWYHXUSPAIBR…`, `Left-hand rotor ring setting: option = A`, `Left-hand rotor initial value: option = A`, `Middle rotor: editableOption = AJDKSIRUXBLHWTMCQGZNPYFV…`, `Middle rotor ring setting: option = A`, `Middle rotor initial value: option = A`, `Right-hand rotor: editableOption = BDFHJLCPRTXVZNYEIWGAKMUS…`, `Right-hand rotor ring setting: option = A`, `Right-hand rotor initial value: option = A`, `Reflector: editableOption = AY BR CU DH EQ FS GL IP …`, `Plugboard: string = `, `Strict output: boolean = true` |
| Fernet Decrypt | `Fernet_Decrypt` | Encryption / Encoding | ✅ | materialize | `Key: string = ` |
| Fernet Encrypt | `Fernet_Encrypt` | Encryption / Encoding | ✅ | materialize | `Key: string = ` |
| Flask Session Decode | `Flask_Session_Decode` | Encryption / Encoding | ✅ | materialize | `View TimeStamp: boolean = false` |
| Flask Session Sign | `Flask_Session_Sign` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `Salt: toggleString = map[option:UTF8 string:c…`, `Algorithm: option = sha1` |
| Flask Session Verify | `Flask_Session_Verify` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `Salt: toggleString = map[option:UTF8 string:c…`, `Algorithm: option = sha1`, `View TimeStamp: boolean = true` |
| GOST Decrypt | `GOST_Decrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Input type: option = Hex`, `Output type: option = Raw`, `Algorithm: argSelector = GOST 28147 (1989)`, `sBox: option = E-TEST`, `Block mode: option = ECB`, `Key meshing mode: option = NO`, `Padding: option = NO` |
| GOST Encrypt | `GOST_Encrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Input type: option = Raw`, `Output type: option = Hex`, `Algorithm: argSelector = GOST 28147 (1989)`, `sBox: option = E-TEST`, `Block mode: option = ECB`, `Key meshing mode: option = NO`, `Padding: option = NO` |
| GOST Key Unwrap | `GOST_Key_Unwrap` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `User Key Material: toggleString = map[option:Hex string:]`, `Input type: option = Hex`, `Output type: option = Raw`, `Algorithm: argSelector = GOST 28147 (1989)`, `sBox: option = E-TEST`, `Key wrapping: option = NO` |
| GOST Key Wrap | `GOST_Key_Wrap` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `User Key Material: toggleString = map[option:Hex string:]`, `Input type: option = Raw`, `Output type: option = Hex`, `Algorithm: argSelector = GOST 28147 (1989)`, `sBox: option = E-TEST`, `Key wrapping: option = NO` |
| GOST Sign | `GOST_Sign` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Input type: option = Raw`, `Output type: option = Hex`, `Algorithm: argSelector = GOST 28147 (1989)`, `sBox: option = E-TEST`, `MAC length: number = 32` |
| GOST Verify | `GOST_Verify` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `MAC: toggleString = map[option:Hex string:]`, `Input type: option = Raw`, `Algorithm: argSelector = GOST 28147 (1989)`, `sBox: option = E-TEST` |
| JWT Decode | `JWT_Decode` | Encryption / Encoding | ✅ | materialize | — |
| JWT Sign | `JWT_Sign` | Encryption / Encoding | ✅ | materialize | `Private/Secret Key: text = secret`, `Signing algorithm: option = HS256`, `Header: text = {}` |
| JWT Verify | `JWT_Verify` | Encryption / Encoding | ✅ | materialize | `Public/Secret Key: text = secret` |
| LS47 Decrypt | `LS47_Decrypt` | Encryption / Encoding | ✅ | materialize | `Password: string = `, `Padding: number = 10` |
| LS47 Encrypt | `LS47_Encrypt` | Encryption / Encoding | ✅ | materialize | `Password: string = `, `Padding: number = 10`, `Signature: string = ` |
| Lorenz | `Lorenz` | Encryption / Encoding | ✅ | materialize | `Model: option = SZ40`, `Wheel Pattern: argSelector = KH Pattern`, `KT-Schalter: boolean = false`, `Mode: argSelector = Send`, `Input Type: option = Plaintext`, `Output Type: option = Plaintext`, `ITA2 Format: option = 5/8/9`, `Ψ1 start (1-43): number = 1`, `Ψ2 start (1-47): number = 1`, `Ψ3 start (1-51): number = 1`, `Ψ4 start (1-53): number = 1`, `Ψ5 start (1-59): number = 1`, `Μ37 start (1-37): number = 1`, `Μ61 start (1-61): number = 1`, `Χ1 start (1-41): number = 1`, `Χ2 start (1-31): number = 1`, `Χ3 start (1-29): number = 1`, `Χ4 start (1-26): number = 1`, `Χ5 start (1-23): number = 1`, `Ψ1 lugs (43): string = .x...xx.x.x..xxx.x.x.xxx…`, `Ψ2 lugs (47): string = .xx.x.xxx..x.x.x..x.xx.x…`, `Ψ3 lugs (51): string = .x.x.x..xxx....x.x.xx.x.…`, `Ψ4 lugs (53): string = .xx...xxxxx.x.x.xx...x.x…`, `Ψ5 lugs (59): string = xx...xx.x..x.xx.x...x.x.…`, `Μ37 lugs (37): string = x.x.x.x.x.x...x.x.x...x.…`, `Μ61 lugs (61): string = .xxxx.xxxx.xxx.xxxx.xx..…`, `Χ1 lugs (41): string = .x...xxx.x.xxxx.x...x.x.…`, `Χ2 lugs (31): string = x..xxx...x.xxxx..xx..x..…`, `Χ3 lugs (29): string = ..xx..x.xxx...xx...xx..x…`, `Χ4 lugs (26): string = xx..x..xxxx..xx.xxx....x…`, `Χ5 lugs (23): string = xx..xx....xxxx.x..x.x..` |
| Multiple Bombe | `Multiple_Bombe` | Encryption / Encoding | ✅ | materialize | `Standard Enigmas: populateMultiOption = German Service Enigma (F…`, `Main rotors: text = `, `4th rotor: text = `, `Reflectors: text = `, `Crib: string = `, `Crib offset: number = 0`, `Use checking machine: boolean = true` |
| PRESENT Decrypt | `PRESENT_Decrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Hex`, `Output: option = Raw` |
| PRESENT Encrypt | `PRESENT_Encrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Raw`, `Output: option = Hex` |
| Pseudo-Random Number Generator | `Pseudo-Random_Number_Generator` | Encryption / Encoding | ✅ | materialize | `Number of bytes: number = 32`, `Output as: option = Hex` |
| RC2 Decrypt | `RC2_Decrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Input: option = Hex`, `Output: option = Raw` |
| RC2 Encrypt | `RC2_Encrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Input: option = Raw`, `Output: option = Hex` |
| RC4 | `RC4` | Encryption / Encoding | ✅ | materialize | `Passphrase: toggleString = map[option:UTF8 string:]`, `Input format: option = Latin1`, `Output format: option = Latin1` |
| RC4 Drop | `RC4_Drop` | Encryption / Encoding | ✅ | materialize | `Passphrase: toggleString = map[option:UTF8 string:]`, `Input format: option = Latin1`, `Output format: option = Latin1`, `Number of dwords to drop: number = 192` |
| RC6 Decrypt | `RC6_Decrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Hex`, `Output: option = Raw`, `Padding: option = PKCS5`, `Word Size: number = 32`, `Rounds: number = 20` |
| RC6 Encrypt | `RC6_Encrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Raw`, `Output: option = Hex`, `Padding: option = PKCS5`, `Word Size: number = 32`, `Rounds: number = 20` |
| Rabbit | `Rabbit` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Endianness: option = Big`, `Input: option = Raw`, `Output: option = Raw` |
| SIGABA | `SIGABA` | Encryption / Encoding | ✅ | stream | `1st (left-hand) cipher rotor: editableOption = SRGWANHPJZFXVIDQCEUKBYOL…`, `1st cipher rotor reversed: boolean = false`, `1st cipher rotor initial value: option = A`, `2nd cipher rotor: editableOption = SRGWANHPJZFXVIDQCEUKBYOL…`, `2nd cipher rotor reversed: boolean = false`, `2nd cipher rotor initial value: option = A`, `3rd (middle) cipher rotor: editableOption = SRGWANHPJZFXVIDQCEUKBYOL…`, `3rd cipher rotor reversed: boolean = false`, `3rd cipher rotor initial value: option = A`, `4th cipher rotor: editableOption = SRGWANHPJZFXVIDQCEUKBYOL…`, `4th cipher rotor reversed: boolean = false`, `4th cipher rotor initial value: option = A`, `5th (right-hand) cipher rotor: editableOption = SRGWANHPJZFXVIDQCEUKBYOL…`, `5th cipher rotor reversed: boolean = false`, `5th cipher rotor initial value: option = A`, `1st (left-hand) control rotor: editableOption = SRGWANHPJZFXVIDQCEUKBYOL…`, `1st control rotor reversed: boolean = false`, `1st control rotor initial value: option = A`, `2nd control rotor: editableOption = SRGWANHPJZFXVIDQCEUKBYOL…`, `2nd control rotor reversed: boolean = false`, `2nd control rotor initial value: option = A`, `3rd (middle) control rotor: editableOption = SRGWANHPJZFXVIDQCEUKBYOL…`, `3rd control rotor reversed: boolean = false`, `3rd control rotor initial value: option = A`, `4th control rotor: editableOption = SRGWANHPJZFXVIDQCEUKBYOL…`, `4th control rotor reversed: boolean = false`, `4th control rotor initial value: option = A`, `5th (right-hand) control rotor: editableOption = SRGWANHPJZFXVIDQCEUKBYOL…`, `5th control rotor reversed: boolean = false`, `5th control rotor initial value: option = A`, `1st (left-hand) index rotor: editableOption = 6201348957`, `1st index rotor initial value: option = 0`, `2nd index rotor: editableOption = 6201348957`, `2nd index rotor initial value: option = 0`, `3rd (middle) index rotor: editableOption = 6201348957`, `3rd index rotor initial value: option = 0`, `4th index rotor: editableOption = 6201348957`, `4th index rotor initial value: option = 0`, `5th (right-hand) index rotor: editableOption = 6201348957`, `5th index rotor initial value: option = 0`, `SIGABA mode: option = Encrypt` |
| SM4 Decrypt | `SM4_Decrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Raw`, `Output: option = Hex` |
| SM4 Encrypt | `SM4_Encrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Raw`, `Output: option = Hex` |
| Salsa20 | `Salsa20` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `Nonce: toggleString = map[option:Hex string:]`, `Counter: number = 0`, `Rounds: option = 20`, `Input: option = Hex`, `Output: option = Raw` |
| Scrypt | `Scrypt` | Encryption / Encoding | ✅ | materialize | `Salt: toggleString = map[option:Hex string:]`, `Iterations (N): number = 16384`, `Memory factor (r): number = 8`, `Parallelization factor (p): number = 1`, `Key length: number = 64` |
| TEA Decrypt | `TEA_Decrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]` |
| TEA Encrypt | `TEA_Encrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]` |
| Triple DES Decrypt | `Triple_DES_Decrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Hex`, `Output: option = Raw` |
| Triple DES Encrypt | `Triple_DES_Encrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Raw`, `Output: option = Hex` |
| Twofish Decrypt | `Twofish_Decrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Hex`, `Output: option = Raw` |
| Twofish Encrypt | `Twofish_Encrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `IV: toggleString = map[option:Hex string:]`, `Mode: option = CBC`, `Input: option = Raw`, `Output: option = Hex` |
| Typex | `Typex` | Encryption / Encoding | ✅ | stream | `1st (left-hand) rotor: editableOption = MCYLPQUVRXGSAOWNBJEZDTFK…`, `1st rotor reversed: boolean = false`, `1st rotor ring setting: option = A`, `1st rotor initial value: option = A`, `2nd rotor: editableOption = KHWENRCBISXJQGOFMAPVYZDL…`, `2nd rotor reversed: boolean = false`, `2nd rotor ring setting: option = A`, `2nd rotor initial value: option = A`, `3rd (middle) rotor: editableOption = BYPDZMGIKQCUSATREHOJNLFW…`, `3rd rotor reversed: boolean = false`, `3rd rotor ring setting: option = A`, `3rd rotor initial value: option = A`, `4th (static) rotor: editableOption = ZANJCGDLVHIXOBRPMSWQUKFY…`, `4th rotor reversed: boolean = false`, `4th rotor ring setting: option = A`, `4th rotor initial value: option = A`, `5th (right-hand, static) rotor: editableOption = QXBGUTOVFCZPJIHSWERYNDAM…`, `5th rotor reversed: boolean = false`, `5th rotor ring setting: option = A`, `5th rotor initial value: option = A`, `Reflector: editableOption = AN BC FG IE KD LU MH OR …`, `Plugboard: string = `, `Typex keyboard emulation: option = None`, `Strict output: boolean = true` |
| XOR Brute Force | `XOR_Brute_Force` | Encryption / Encoding | ✅ | materialize | `Key length: number = 1`, `Sample length: number = 100`, `Sample offset: number = 0`, `Scheme: option = Standard`, `Null preserving: boolean = false`, `Print key: boolean = true`, `Output as hex: boolean = false`, `Crib (known plaintext string): binaryString = ` |
| XSalsa20 | `XSalsa20` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `Nonce: toggleString = map[option:Hex string:]`, `Counter: number = 0`, `Rounds: option = 20`, `Input: option = Hex`, `Output: option = Raw` |
| XTEA Decrypt | `XTEA_Decrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]` |
| XTEA Encrypt | `XTEA_Encrypt` | Encryption / Encoding | ✅ | stream | `Key: toggleString = map[option:Hex string:]` |
| XXTEA Decrypt | `XXTEA_Decrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]` |
| XXTEA Encrypt | `XXTEA_Encrypt` | Encryption / Encoding | ✅ | materialize | `Key: toggleString = map[option:Hex string:]` |
| ROT13 | `ROT13` | Encryption / Logic | ✅ | stream | `Rotate lower case chars: boolean = true`, `Rotate upper case chars: boolean = true`, `Rotate numbers: boolean = false`, `Amount: number = 13` |
| XOR | `XOR` | Encryption / Logic | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `Scheme: option = Standard`, `Null preserving: boolean = false` |
| CSS selector | `CSS_selector` | Extractors | ✅ | materialize | `CSS selector: string = `, `Delimiter: string = \n` |
| Extract EXIF | `Extract_EXIF` | Extractors | ✅ | materialize | — |
| Extract ID3 | `Extract_ID3` | Extractors | ✅ | materialize | — |
| Extract IP addresses | `Extract_IP_addresses` | Extractors | ✅ | materialize | `IPv4: boolean = true`, `IPv6: boolean = false`, `Remove local IPv4 addresses: boolean = false`, `Display total: boolean = false`, `Sort: boolean = false`, `Unique: boolean = false` |
| Extract MAC addresses | `Extract_MAC_addresses` | Extractors | ✅ | materialize | `Display total: boolean = false`, `Sort: boolean = false`, `Unique: boolean = false` |
| Extract URLs | `Extract_URLs` | Extractors | ✅ | materialize | `Display total: boolean = false`, `Sort: boolean = false`, `Unique: boolean = false` |
| Extract dates | `Extract_dates` | Extractors | ✅ | materialize | `Display total: boolean = false` |
| Extract domains | `Extract_domains` | Extractors | ✅ | materialize | `Display total: boolean = false`, `Sort: boolean = false`, `Unique: boolean = false`, `Underscore (DMARC, DKIM, etc): boolean = false` |
| Extract email addresses | `Extract_email_addresses` | Extractors | ✅ | materialize | `Display total: boolean = false`, `Sort: boolean = false`, `Unique: boolean = false` |
| Extract file paths | `Extract_file_paths` | Extractors | ✅ | materialize | `Windows: boolean = true`, `UNIX: boolean = true`, `Display total: boolean = false`, `Sort: boolean = false`, `Unique: boolean = false` |
| Extract hashes | `Extract_hashes` | Extractors | ✅ | materialize | `Hash character length: number = 40`, `All hashes: boolean = false`, `Display Total: boolean = false` |
| JPath expression | `JPath_expression` | Extractors | ✅ | materialize | `Query: string = `, `Result delimiter: string = \n` |
| Jsonata Query | `Jsonata_Query` | Extractors | ✅ | materialize | `Query: text = string` |
| RAKE | `RAKE` | Extractors | ✅ | materialize | `Word Delimiter (Regex): text = \s`, `Sentence Delimiter (Regex): text = \.\s\|\n`, `Stop Words: text = i,me,my,myself,we,our,ou…` |
| Strings | `Strings` | Extractors | ✅ | materialize | `Encoding: option = Single byte`, `Minimum length: number = 4`, `Match: option = [ASCII]`, `Display total: boolean = false`, `Sort: boolean = false`, `Unique: boolean = false` |
| Template | `Template` | Extractors | ✅ | materialize | `Template definition (.handlebars): text = ` |
| XPath expression | `XPath_expression` | Extractors | ✅ | materialize | `XPath: string = `, `Result delimiter: string = \n` |
| Comment | `Comment` | Flow control | ✅ | stream | `: text = ` |
| Conditional Jump | `Conditional_Jump` | Flow control | ✅ | stream | `Match (regex): string = `, `Invert match: boolean = false`, `Label name: shortString = `, `Maximum jumps (if jumping backwards): number = 10` |
| Fork | `Fork` | Flow control | ✅ | stream | `Split delimiter: binaryShortString = \n`, `Merge delimiter: binaryShortString = \n`, `Ignore errors: boolean = false` |
| Jump | `Jump` | Flow control | ✅ | stream | `Label name: string = `, `Maximum jumps (if jumping backwards): number = 10` |
| Label | `Label` | Flow control | ✅ | stream | `Name: shortString = ` |
| Magic | `Magic` | Flow control | ✅ | materialize | `Depth: number = 3`, `Intensive mode: boolean = false`, `Extensive language support: boolean = false`, `Crib (known plaintext string or regex): string = ` |
| Merge | `Merge` | Flow control | ✅ | stream | `Merge All: boolean = true` |
| Register | `Register` | Flow control | ✅ | stream | `Extractor: binaryString = ([\s\S]*)`, `Case insensitive: boolean = true`, `Multiline matching: boolean = false`, `Dot matches all: boolean = false` |
| Return | `Return` | Flow control | ✅ | stream | — |
| Subsection | `Subsection` | Flow control | ✅ | stream | `Section (regex): string = `, `Case sensitive matching: boolean = true`, `Global matching: boolean = true`, `Ignore errors: boolean = false` |
| Detect File Type | `Detect_File_Type` | Forensics | ✅ | materialize | `Images: boolean = true`, `Video: boolean = true`, `Audio: boolean = true`, `Documents: boolean = true`, `Applications: boolean = true`, `Archives: boolean = true`, `Miscellaneous: boolean = true` |
| ELF Info | `ELF_Info` | Forensics | ✅ | materialize | — |
| Extract Audio Metadata | `Extract_Audio_Metadata` | Forensics | ✅ | buffer | `Filename (optional): string = `, `Max embedded text bytes (iXML/axml/etc): number = 524288` |
| Extract Files | `Extract_Files` | Forensics | ✅ | buffer | `Images: boolean = true`, `Video: boolean = true`, `Audio: boolean = true`, `Documents: boolean = true`, `Applications: boolean = true`, `Archives: boolean = true`, `Miscellaneous: boolean = false`, `Ignore failed extractions: boolean = true`, `Minimum File Size: number = 100` |
| Extract LSB | `Extract_LSB` | Forensics | ✅ | materialize | `Colour Pattern #1: option = R`, `Colour Pattern #2: option = `, `Colour Pattern #3: option = `, `Colour Pattern #4: option = `, `Pixel Order: option = Row`, `Bit: number = 0` |
| Extract RGBA | `Extract_RGBA` | Forensics | ✅ | materialize | `Delimiter: editableOption = ,`, `Include Alpha: boolean = true` |
| Randomize Colour Palette | `Randomize_Colour_Palette` | Forensics | ✅ | materialize | `Seed: string = ` |
| Remove EXIF | `Remove_EXIF` | Forensics | ✅ | materialize | — |
| Scan for Embedded Files | `Scan_for_Embedded_Files` | Forensics | ✅ | materialize | `Images: boolean = true`, `Video: boolean = true`, `Audio: boolean = true`, `Documents: boolean = true`, `Applications: boolean = true`, `Archives: boolean = true`, `Miscellaneous: boolean = false` |
| View Bit Plane | `View_Bit_Plane` | Forensics | ✅ | materialize | `Colour: option = Red`, `Bit: number = 0` |
| YARA Rules | `YARA_Rules` | Forensics | ✅ | materialize | `Rules: text = `, `Show strings: boolean = false`, `Show string lengths: boolean = false`, `Show metadata: boolean = false`, `Show counts: boolean = true`, `Show rule warnings: boolean = true`, `Show console module messages: boolean = true` |
| Adler-32 Checksum | `Adler-32_Checksum` | Hashing | ✅ | stream | — |
| Analyse hash | `Analyse_hash` | Hashing | ✅ | materialize | — |
| Argon2 | `Argon2` | Hashing | ✅ | materialize | `Salt: toggleString = map[option:UTF8 string:s…`, `Iterations: number = 3`, `Memory (KiB): number = 4096`, `Parallelism: number = 1`, `Hash length (bytes): number = 32`, `Type: option = Argon2i`, `Output format: option = Encoded hash` |
| Argon2 compare | `Argon2_compare` | Hashing | ✅ | materialize | `Encoded hash: string = ` |
| Ascon Hash | `Ascon_Hash` | Hashing | ✅ | materialize | — |
| Ascon MAC | `Ascon_MAC` | Hashing | ✅ | materialize | `Key: toggleString = map[option:Hex string:]` |
| BLAKE2b | `BLAKE2b` | Hashing | ✅ | stream | `Size: option = 512`, `Output Encoding: option = Hex`, `Key: toggleString = map[option:UTF8 string:]` |
| BLAKE2s | `BLAKE2s` | Hashing | ✅ | stream | `Size: option = 256`, `Output Encoding: option = Hex`, `Key: toggleString = map[option:UTF8 string:]` |
| BLAKE3 | `BLAKE3` | Hashing | ✅ | materialize | `Size (bytes): number = 32`, `Key: string = ` |
| Bcrypt | `Bcrypt` | Hashing | ✅ | stream | `Rounds: number = 10` |
| Bcrypt compare | `Bcrypt_compare` | Hashing | ✅ | materialize | `Hash: string = ` |
| Bcrypt parse | `Bcrypt_parse` | Hashing | ✅ | materialize | — |
| CMAC | `CMAC` | Hashing | ✅ | materialize | `Key: toggleString = map[option:Hex string:]`, `Encryption algorithm: option = AES` |
| CRC Checksum | `CRC_Checksum` | Hashing | ✅ | stream | `Algorithm: option = Custom`, `Width (bits): toggleString = map[option:Decimal strin…`, `Polynomial: toggleString = map[option:Hex string:0]`, `Initialization: toggleString = map[option:Hex string:0]`, `Reflect input: option = True`, `Reflect output: option = True`, `Xor Output: toggleString = map[option:Hex string:0]` |
| CTPH | `CTPH` | Hashing | ✅ | materialize | — |
| Compare CTPH hashes | `Compare_CTPH_hashes` | Hashing | ✅ | materialize | `Delimiter: option = Line feed` |
| Compare SSDEEP hashes | `Compare_SSDEEP_hashes` | Hashing | ✅ | materialize | `Delimiter: option = Line feed` |
| Fletcher-16 Checksum | `Fletcher-16_Checksum` | Hashing | ✅ | stream | — |
| Fletcher-32 Checksum | `Fletcher-32_Checksum` | Hashing | ✅ | stream | — |
| Fletcher-64 Checksum | `Fletcher-64_Checksum` | Hashing | ✅ | stream | — |
| Fletcher-8 Checksum | `Fletcher-8_Checksum` | Hashing | ✅ | stream | — |
| GOST Hash | `GOST_Hash` | Hashing | ✅ | stream | `Algorithm: argSelector = GOST 28147 (1994)`, `Digest length: option = 256`, `sBox: option = E-TEST` |
| Generate all checksums | `Generate_all_checksums` | Hashing | ✅ | stream | `Length (bits): option = All`, `Include names: boolean = true` |
| Generate all hashes | `Generate_all_hashes` | Hashing | ✅ | materialize | `Length (bits): option = All`, `Include names: boolean = true` |
| HAS-160 | `HAS-160` | Hashing | ✅ | stream | `Rounds: number = 80` |
| HMAC | `HMAC` | Hashing | ✅ | stream | `Key: toggleString = map[option:Hex string:]`, `Hashing function: option = SHA256` |
| Keccak | `Keccak` | Hashing | ✅ | stream | `Size: option = 512` |
| LM Hash | `LM_Hash` | Hashing | ✅ | materialize | — |
| Luhn Checksum | `Luhn_Checksum` | Hashing | ✅ | materialize | `Radix: number = 10` |
| MD2 | `MD2` | Hashing | ✅ | stream | `Rounds: number = 18` |
| MD4 | `MD4` | Hashing | ✅ | stream | — |
| MD5 | `MD5` | Hashing | ✅ | stream | — |
| MD6 | `MD6` | Hashing | ✅ | materialize | `Size: number = 256`, `Levels: number = 64`, `Key: string = ` |
| MurmurHash3 | `MurmurHash3` | Hashing | ✅ | materialize | `Seed: number = 0`, `Convert to Signed: boolean = false` |
| NT Hash | `NT_Hash` | Hashing | ✅ | materialize | — |
| Parity Bit | `Parity_Bit` | Hashing | ✅ | materialize | `Mode: option = Even Parity`, `Postion: option = Start`, `Encode or Decode: option = Encode`, `Delimiter: shortString = ` |
| RIPEMD | `RIPEMD` | Hashing | ✅ | stream | `Size: option = 320` |
| ROR13 | `ROR13` | Hashing | ✅ | stream | — |
| SHA-256 | `SHA256` | Hashing | ✅ | stream | — |
| SHA-512 | `SHA512` | Hashing | ✅ | stream | — |
| SHA0 | `SHA0` | Hashing | ✅ | stream | `Rounds: number = 80` |
| SHA1 | `SHA1` | Hashing | ✅ | stream | — |
| SHA2 | `SHA2` | Hashing | ✅ | stream | `Size: option = 512`, `Rounds (SHA-256): number = 64`, `Rounds (SHA-512): number = 160` |
| SHA3 | `SHA3` | Hashing | ✅ | stream | `Size: option = 512` |
| SM3 | `SM3` | Hashing | ✅ | stream | `Length: number = 256`, `Rounds: number = 64` |
| SSDEEP | `SSDEEP` | Hashing | ✅ | materialize | — |
| Shake | `Shake` | Hashing | ✅ | stream | `Capacity: option = 256`, `Size: number = 512` |
| Snefru | `Snefru` | Hashing | ✅ | stream | `Size: number = 128`, `Rounds: option = 8` |
| Streebog | `Streebog` | Hashing | ✅ | stream | `Digest length: option = 256` |
| TCP/IP Checksum | `TCP/IP_Checksum` | Hashing | ✅ | stream | — |
| Whirlpool | `Whirlpool` | Hashing | ✅ | stream | `Variant: option = Whirlpool`, `Rounds: number = 10` |
| XOR Checksum | `XOR_Checksum` | Hashing | ✅ | stream | `Blocksize: number = 4` |
| Generate QR Code | `Generate_QR_Code` | Image | ✅ | buffer | `Image Format: option = PNG`, `Module size (px): number = 5`, `Margin (num modules): number = 4`, `Error correction: option = Medium` |
| Parse QR Code | `Parse_QR_Code` | Image | ✅ | buffer | `Normalise image: boolean = false` |
| Derive HKDF key | `Derive_HKDF_key` | Key derivation | ✅ | materialize | `Salt: toggleString = map[option:Hex string:]`, `Info: toggleString = map[option:Hex string:]`, `Hashing function: option = SHA256`, `Extract mode: option = with salt`, `L (number of output octets): number = 16` |
| Derive PBKDF2 key | `Derive_PBKDF2_key` | Key derivation | ✅ | materialize | `Passphrase: toggleString = map[option:UTF8 string:]`, `Key size: number = 128`, `Iterations: number = 1`, `Hashing function: option = SHA1`, `Salt: toggleString = map[option:Hex string:]` |
| Remove Diacritics | `Remove_Diacritics` | Language | ✅ | materialize | — |
| Unicode Text Format | `Unicode_Text_Format` | Language | ✅ | materialize | `Underline: boolean = false`, `Strikethrough: boolean = false` |
| Pseudo-Random Prime Generator | `Pseudo-Random_Prime_Generator` | Maths | ✅ | stream | `Number of primes: number = 1`, `Size in bits: number = 128`, `Output format: option = Decimal` |
| Add Text To Image | `Add_Text_To_Image` | Multimedia | ✅ | materialize | `Text: string = `, `Horizontal align: option = None`, `Vertical align: option = None`, `X position: number = 0`, `Y position: number = 0`, `Size: number = 32`, `Font face: option = Roboto`, `Red: number = 255`, `Green: number = 255`, `Blue: number = 255`, `Alpha: number = 255` |
| Blur Image | `Blur_Image` | Multimedia | ✅ | materialize | `Amount: number = 5`, `Type: option = Fast` |
| Contain Image | `Contain_Image` | Multimedia | ✅ | materialize | `Width: number = 100`, `Height: number = 100`, `Horizontal align: option = Center`, `Vertical align: option = Middle`, `Resizing algorithm: option = Bilinear`, `Opaque background: boolean = true` |
| Convert Image Format | `Convert_Image_Format` | Multimedia | ✅ | materialize | `Output Format: option = JPEG`, `JPEG Quality: number = 80`, `PNG Filter Type: option = Auto`, `PNG Deflate Level: number = 9` |
| Cover Image | `Cover_Image` | Multimedia | ✅ | materialize | `Width: number = 100`, `Height: number = 100`, `Horizontal align: option = Center`, `Vertical align: option = Middle`, `Resizing algorithm: option = Bilinear` |
| Crop Image | `Crop_Image` | Multimedia | ✅ | materialize | `X Position: number = 0`, `Y Position: number = 0`, `Width: number = 10`, `Height: number = 10`, `Autocrop: boolean = false`, `Autocrop tolerance (%): number = 0.02`, `Only autocrop frames: boolean = true`, `Symmetric autocrop: boolean = false`, `Autocrop keep border (px): number = 0` |
| Dither Image | `Dither_Image` | Multimedia | ✅ | materialize | — |
| Flip Image | `Flip_Image` | Multimedia | ✅ | materialize | `Axis: option = Horizontal` |
| Generate Image | `Generate_Image` | Multimedia | ✅ | materialize | `Mode: option = Greyscale`, `Pixel Scale Factor: number = 8`, `Pixels per row: number = 64` |
| Heatmap chart | `Heatmap_chart` | Multimedia | ✅ | materialize | `Record delimiter: option = Line feed`, `Field delimiter: option = Space`, `Number of vertical bins: number = 25`, `Number of horizontal bins: number = 25`, `Use column headers as labels: boolean = true`, `X label: string = `, `Y label: string = `, `Draw bin edges: boolean = false`, `Min colour value: string = white`, `Max colour value: string = black` |
| Hex Density chart | `Hex_Density_chart` | Multimedia | ✅ | materialize | `Record delimiter: option = Line feed`, `Field delimiter: option = Space`, `Pack radius: number = 25`, `Draw radius: number = 15`, `Use column headers as labels: boolean = true`, `X label: string = `, `Y label: string = `, `Draw hexagon edges: boolean = false`, `Min colour value: string = white`, `Max colour value: string = black`, `Draw empty hexagons within data boundaries: boolean = false` |
| Image Brightness / Contrast | `Image_Brightness_/_Contrast` | Multimedia | ✅ | materialize | `Brightness: number = 0`, `Contrast: number = 0` |
| Image Filter | `Image_Filter` | Multimedia | ✅ | materialize | `Filter type: option = Greyscale` |
| Image Hue/Saturation/Lightness | `Image_Hue/Saturation/Lightness` | Multimedia | ✅ | materialize | `Hue: number = 0`, `Saturation: number = 0`, `Lightness: number = 0` |
| Image Opacity | `Image_Opacity` | Multimedia | ✅ | materialize | `Opacity (%): number = 100` |
| Invert Image | `Invert_Image` | Multimedia | ✅ | materialize | — |
| Normalise Image | `Normalise_Image` | Multimedia | ✅ | materialize | — |
| Optical Character Recognition | `Optical_Character_Recognition` | Multimedia | ✅ | materialize | `Show confidence: boolean = true`, `OCR Engine Mode: option = LSTM only` |
| Play Media | `Play_Media` | Multimedia | ✅ | materialize | `Input format: option = Raw` |
| Render Image | `Render_Image` | Multimedia | ✅ | materialize | `Input format: option = Raw` |
| Render PDF | `Render_PDF` | Multimedia | ✅ | materialize | — |
| Resize Image | `Resize_Image` | Multimedia | ✅ | materialize | `Width: number = 100`, `Height: number = 100`, `Unit type: option = Pixels`, `Maintain aspect ratio: boolean = false`, `Resizing algorithm: option = Bilinear` |
| Rotate Image | `Rotate_Image` | Multimedia | ✅ | materialize | `Rotation amount (degrees): number = 90` |
| Scatter chart | `Scatter_chart` | Multimedia | ✅ | materialize | `Record delimiter: option = Line feed`, `Field delimiter: option = Space`, `Use column headers as labels: boolean = true`, `X label: string = `, `Y label: string = `, `Colour: string = black`, `Point radius: number = 10`, `Use colour from third column: boolean = false` |
| Series chart | `Series_chart` | Multimedia | ✅ | materialize | `Record delimiter: option = Line feed`, `Field delimiter: option = Space`, `X label: string = `, `Point radius: number = 1`, `Series colours: string = mediumseagreen, dodgerbl…` |
| Sharpen Image | `Sharpen_Image` | Multimedia | ✅ | materialize | `Radius: number = 2`, `Amount: number = 1`, `Threshold: number = 10` |
| Split Colour Channels | `Split_Colour_Channels` | Multimedia | ✅ | materialize | — |
| DNS over HTTPS | `DNS_over_HTTPS` | Networking | ✅ | materialize | `Resolver: editableOption = https://dns.google.com/r…`, `Request Type: option = A`, `Answer Data Only: boolean = false`, `Disable DNSSEC validation: boolean = false` |
| Dechunk HTTP response | `Dechunk_HTTP_response` | Networking | ✅ | materialize | — |
| Decode NetBIOS Name | `Decode_NetBIOS_Name` | Networking | ✅ | materialize | `Offset: number = 65` |
| Defang IP Addresses | `Defang_IP_Addresses` | Networking | ✅ | materialize | — |
| Defang URL | `Defang_URL` | Networking | ✅ | materialize | `Escape dots: boolean = true`, `Escape http: boolean = true`, `Escape ://: boolean = true`, `Process: option = Valid domains and full U…` |
| Encode NetBIOS Name | `Encode_NetBIOS_Name` | Networking | ✅ | materialize | `Offset: number = 65` |
| Fang URL | `Fang_URL` | Networking | ✅ | materialize | `Restore [.]: boolean = true`, `Restore hxxp: boolean = true`, `Restore ://: boolean = true` |
| Format MAC addresses | `Format_MAC_addresses` | Networking | ✅ | materialize | `Output case: option = Both`, `No delimiter: boolean = true`, `Dash delimiter: boolean = true`, `Colon delimiter: boolean = true`, `Cisco style: boolean = false`, `IPv6 interface ID: boolean = false` |
| Group IP addresses | `Group_IP_addresses` | Networking | ✅ | materialize | `Delimiter: option = Line feed`, `Subnet (CIDR): number = 24`, `Only show the subnets: boolean = false` |
| HASSH Client Fingerprint | `HASSH_Client_Fingerprint` | Networking | ✅ | materialize | `Input format: option = Hex`, `Output format: option = Hash digest` |
| HASSH Server Fingerprint | `HASSH_Server_Fingerprint` | Networking | ✅ | materialize | `Input format: option = Hex`, `Output format: option = Hash digest` |
| HTTP request | `HTTP_request` | Networking | ✅ | materialize | `Method: option = GET`, `URL: string = `, `Headers: text = `, `Mode: option = Cross-Origin Resource Sh…`, `Show response metadata: boolean = false` |
| IPv6 Transition Addresses | `IPv6_Transition_Addresses` | Networking | ✅ | materialize | `Ignore ranges: boolean = true`, `Remove headers: boolean = false` |
| JA3 Fingerprint | `JA3_Fingerprint` | Networking | ✅ | materialize | `Input format: option = Hex`, `Output format: option = Hash digest` |
| JA3S Fingerprint | `JA3S_Fingerprint` | Networking | ✅ | materialize | `Input format: option = Hex`, `Output format: option = Hash digest` |
| JA4 Fingerprint | `JA4_Fingerprint` | Networking | ✅ | materialize | `Input format: option = Hex`, `Output format: option = JA4` |
| JA4Server Fingerprint | `JA4Server_Fingerprint` | Networking | ✅ | materialize | `Input format: option = Hex`, `Output format: option = JA4S` |
| Parse Ethernet frame | `Parse_Ethernet_frame` | Networking | ✅ | materialize | `Input type: option = Raw`, `Return type: option = Text output` |
| Parse IP range | `Parse_IP_range` | Networking | ✅ | materialize | `Include network info: boolean = true`, `Enumerate IP addresses: boolean = true`, `Allow large queries: boolean = false` |
| Parse IPv4 header | `Parse_IPv4_header` | Networking | ✅ | materialize | `Input format: option = Hex`, `Output format: option = Table` |
| Parse IPv6 address | `Parse_IPv6_address` | Networking | ✅ | materialize | — |
| Parse TCP | `Parse_TCP` | Networking | ✅ | materialize | `Input format: option = Hex` |
| Parse TLS record | `Parse_TLS_record` | Networking | ✅ | materialize | — |
| Parse UDP | `Parse_UDP` | Networking | ✅ | materialize | `Input format: option = Hex` |
| Parse URI | `Parse_URI` | Networking | ✅ | materialize | — |
| Parse User Agent | `Parse_User_Agent` | Networking | ✅ | materialize | — |
| Protobuf Decode | `Protobuf_Decode` | Networking | ✅ | materialize | `Schema (.proto text): text = `, `Show Unknown Fields: boolean = false`, `Show Types: boolean = false` |
| Protobuf Encode | `Protobuf_Encode` | Networking | ✅ | materialize | `Schema (.proto text): text = ` |
| Strip HTTP headers | `Strip_HTTP_headers` | Networking | ✅ | materialize | — |
| Strip IPv4 header | `Strip_IPv4_header` | Networking | ✅ | materialize | — |
| Strip TCP header | `Strip_TCP_header` | Networking | ✅ | materialize | — |
| Strip UDP header | `Strip_UDP_header` | Networking | ✅ | materialize | — |
| VarInt Decode | `VarInt_Decode` | Networking | ✅ | materialize | — |
| VarInt Encode | `VarInt_Encode` | Networking | ✅ | materialize | — |
| Analyse UUID | `Analyse_UUID` | Other | ✅ | materialize | `Include Metadata: boolean = true` |
| Automated Validation Test Op | `Automated_Validation_Test_Op` | Other | ✅ | materialize | `Integer Number: number = 5`, `Real Number: number = 1.5`, `Non Empty String: string = hello`, `Empty Allowed String: string = `, `Non Empty Toggle String: toggleString = map[option:Option A stri…`, `Option Ingredient: option = Option 1`, `Arg Selector Ingredient: option = Option 1` |
| Chi Square | `Chi_Square` | Other | ✅ | materialize | — |
| Disassemble ARM | `Disassemble_ARM` | Other | ✅ | materialize | `Architecture: option = ARM (32-bit)`, `Mode: option = ARM`, `Endianness: option = Little Endian`, `Starting address (hex): number = 0`, `Show instruction hex: boolean = true`, `Show instruction position: boolean = true` |
| Disassemble x86 | `Disassemble_x86` | Other | ✅ | materialize | `Bit mode: option = 64`, `Compatibility: option = Full x86 architecture`, `Code Segment (CS): number = 16`, `Offset (IP): number = 0`, `Show instruction hex: boolean = true`, `Show instruction position: boolean = true` |
| Entropy | `Entropy` | Other | ✅ | materialize | `Visualisation: option = Shannon scale` |
| Frequency distribution | `Frequency_distribution` | Other | ✅ | materialize | `Show 0%s: boolean = true`, `Show ASCII: boolean = true` |
| Generate De Bruijn Sequence | `Generate_De_Bruijn_Sequence` | Other | ✅ | materialize | `Alphabet size (k): number = 2`, `Key length (n): number = 3` |
| Generate HOTP | `Generate_HOTP` | Other | ✅ | materialize | `Name: string = `, `Code length: number = 6`, `Counter: number = 0` |
| Generate Lorem Ipsum | `Generate_Lorem_Ipsum` | Other | ✅ | materialize | `Length: number = 3`, `Length in: option = Paragraphs` |
| Generate TOTP | `Generate_TOTP` | Other | ✅ | materialize | `Name: string = `, `Code length: number = 6`, `Epoch offset (T0): number = 0`, `Interval (T1): number = 30` |
| Generate UUID | `Generate_UUID` | Other | ✅ | materialize | `Version: option = v4`, `Namespace: string = 1b671a64-40d5-491e-99b0-…` |
| HTML To Text | `HTML_To_Text` | Other | ✅ | materialize | — |
| Haversine distance | `Haversine_distance` | Other | ✅ | materialize | — |
| Index of Coincidence | `Index_of_Coincidence` | Other | ✅ | materialize | — |
| Numberwang | `Numberwang` | Other | ✅ | materialize | — |
| P-list Viewer | `P-list_Viewer` | Other | ✅ | materialize | — |
| Pseudo-Random Integer Generator | `Pseudo-Random_Integer_Generator` | Other | ✅ | materialize | `Number of Integers: number = 1`, `Min Value: number = 0`, `Max Value: number = 99`, `Delimiter: option = Space`, `Output: option = Raw` |
| XKCD Random Number | `XKCD_Random_Number` | Other | ✅ | materialize | — |
| ECDSA Sign | `ECDSA_Sign` | Public Key | ✅ | materialize | `ECDSA Private Key (PEM): text = -----BEGIN EC PRIVATE KE…`, `Message Digest Algorithm: option = SHA-256`, `Output Format: option = ASN.1 HEX` |
| ECDSA Signature Conversion | `ECDSA_Signature_Conversion` | Public Key | ✅ | materialize | `Input Format: option = Auto`, `Output Format: option = ASN.1 HEX` |
| ECDSA Verify | `ECDSA_Verify` | Public Key | ✅ | materialize | `Input Format: option = Auto`, `Message Digest Algorithm: option = SHA-256`, `ECDSA Public Key (PEM): text = -----BEGIN PUBLIC KEY---…`, `Message: text = `, `Message format: option = Raw` |
| Generate ECDSA Key Pair | `Generate_ECDSA_Key_Pair` | Public Key | ✅ | materialize | `Elliptic Curve: option = P-256`, `Output Format: option = PEM` |
| Generate PGP Key Pair | `Generate_PGP_Key_Pair` | Public Key | ✅ | memory | `Key type: option = RSA-1024`, `Password (optional): string = `, `Name (optional): string = `, `Email (optional): string = ` |
| Generate RSA Key Pair | `Generate_RSA_Key_Pair` | Public Key | ✅ | materialize | `RSA Key Length: option = 1024`, `Output Format: option = PEM` |
| Hex to Object Identifier | `Hex_to_Object_Identifier` | Public Key | ✅ | materialize | — |
| JWK to PEM | `JWK_to_PEM` | Public Key | ✅ | memory | — |
| Object Identifier to Hex | `Object_Identifier_to_Hex` | Public Key | ✅ | materialize | — |
| PEM to JWK | `PEM_to_JWK` | Public Key | ✅ | memory | — |
| PGP Decrypt | `PGP_Decrypt` | Public Key | ✅ | memory | `Private key of recipient: text = `, `Private key passphrase: string = ` |
| PGP Decrypt and Verify | `PGP_Decrypt_and_Verify` | Public Key | ✅ | memory | `Public key of signer: text = `, `Private key of recipient: text = `, `Private key password: string = ` |
| PGP Encrypt | `PGP_Encrypt` | Public Key | ✅ | memory | `Public key of recipient: text = ` |
| PGP Encrypt and Sign | `PGP_Encrypt_and_Sign` | Public Key | ✅ | memory | `Private key of signer: text = `, `Private key passphrase: string = `, `Public key of recipient: text = ` |
| PGP Sign | `PGP_Sign` | Public Key | ✅ | memory | `Private key of signer: text = `, `Private key passphrase: string = ` |
| PGP Verify | `PGP_Verify` | Public Key | ✅ | memory | `Public key of signer: text = ` |
| Parse CSR | `Parse_CSR` | Public Key | ✅ | memory | `Input format: option = PEM` |
| Parse PGP Key | `Parse_PGP_Key` | Public Key | ✅ | memory | — |
| Parse SSH Host Key | `Parse_SSH_Host_Key` | Public Key | ✅ | memory | `Input Format: option = Auto` |
| Parse X.509 CRL | `Parse_X.509_CRL` | Public Key | ✅ | memory | `Input format: option = PEM` |
| Parse X.509 certificate | `Parse_X.509_certificate` | Public Key | ✅ | memory | `Input format: option = PEM` |
| Parse X.509 certificate bundles | `Parse_X.509_certificate_bundles` | Public Key | ✅ | memory | — |
| Public Key from Certificate | `Public_Key_from_Certificate` | Public Key | ✅ | materialize | — |
| Public Key from Private Key | `Public_Key_from_Private_Key` | Public Key | ✅ | materialize | — |
| RSA Decrypt | `RSA_Decrypt` | Public Key | ✅ | materialize | `RSA Private Key (PEM): text = -----BEGIN RSA PRIVATE K…`, `Key Password: text = `, `Encryption Scheme: option = RSA-OAEP`, `Message Digest Algorithm: option = SHA-1` |
| RSA Encrypt | `RSA_Encrypt` | Public Key | ✅ | materialize | `RSA Public Key (PEM): text = -----BEGIN RSA PUBLIC KE…`, `Encryption Scheme: option = RSA-OAEP`, `Message Digest Algorithm: option = SHA-1` |
| RSA Sign | `RSA_Sign` | Public Key | ✅ | materialize | `RSA Private Key (PEM): text = -----BEGIN RSA PRIVATE K…`, `Key Password: text = `, `Message Digest Algorithm: option = SHA-1` |
| RSA Verify | `RSA_Verify` | Public Key | ✅ | materialize | `RSA Public Key (PEM): text = -----BEGIN RSA PUBLIC KE…`, `Message: text = `, `Message format: option = Raw`, `Message Digest Algorithm: option = SHA-1` |
| SM2 Decrypt | `SM2_Decrypt` | Public Key | ✅ | memory | `Private Key: string = DEADBEEF`, `Input Format: option = C1C3C2`, `Curve: option = sm2p256v1` |
| SM2 Encrypt | `SM2_Encrypt` | Public Key | ✅ | memory | `Public Key X: string = DEADBEEF`, `Public Key Y: string = DEADBEEF`, `Output Format: option = C1C3C2`, `Curve: option = sm2p256v1` |
| Add line numbers | `Add_line_numbers` | Text / Data | ✅ | materialize | `Offset: number = 0` |
| Alternating Caps | `Alternating_Caps` | Text / Data | ✅ | materialize | — |
| Convert Leet Speak | `Convert_Leet_Speak` | Text / Data | ✅ | materialize | `Direction: option = To Leet Speak` |
| Convert to NATO alphabet | `Convert_to_NATO_alphabet` | Text / Data | ✅ | materialize | — |
| Drop nth bytes | `Drop_nth_bytes` | Text / Data | ✅ | materialize | `Drop every: number = 4`, `Starting at: number = 0`, `Apply to each line: boolean = false` |
| Filter | `Filter` | Text / Data | ✅ | materialize | `Delimiter: option = Line feed`, `Regex: string = `, `Invert condition: boolean = false` |
| Find / Replace | `Find_/_Replace` | Text / Data | ✅ | materialize | `Find: toggleString = map[option:Regex string:…`, `Replace: binaryString = `, `Global match: boolean = true`, `Case insensitive: boolean = false`, `Multiline matching: boolean = true`, `Dot matches all: boolean = false` |
| Head | `Head` | Text / Data | ✅ | materialize | `Delimiter: option = Line feed`, `Number: number = 10` |
| JSON Beautify | `JSON_Beautify` | Text / Data | ✅ | materialize | `Indent string: string =     `, `Sort Object Keys: boolean = false`, `Formatted: boolean = true` |
| JSON Minify | `JSON_Minify` | Text / Data | ✅ | materialize | — |
| Regular expression | `Regular_expression` | Text / Data | ✅ | materialize | `Built in regexes: option = `, `Regex: text = `, `Case insensitive: boolean = true`, `^ and $ match at newlines: boolean = true`, `Dot matches all: boolean = false`, `Unicode support: boolean = false`, `Astral support: boolean = false`, `Display total: boolean = false`, `Output format: option = Match list` |
| Remove line numbers | `Remove_line_numbers` | Text / Data | ✅ | materialize | — |
| Remove null bytes | `Remove_null_bytes` | Text / Data | ✅ | materialize | — |
| Remove whitespace | `Remove_whitespace` | Text / Data | ✅ | materialize | `Spaces: boolean = true`, `Carriage returns (\r): boolean = true`, `Line feeds (\n): boolean = true`, `Tabs: boolean = true`, `Form feeds (\f): boolean = true`, `Full stops: boolean = false` |
| Reverse | `Reverse` | Text / Data | ✅ | materialize | `By: option = Character` |
| Swap case | `Swap_case` | Text / Data | ✅ | materialize | — |
| Tail | `Tail` | Text / Data | ✅ | materialize | `Delimiter: option = Line feed`, `Number: number = 10` |
| Take nth bytes | `Take_nth_bytes` | Text / Data | ✅ | materialize | `Take every: number = 4`, `Starting at: number = 0`, `Apply to each line: boolean = false` |
| To Lower case | `To_Lower_case` | Text / Data | ✅ | materialize | — |
| To Upper case | `To_Upper_case` | Text / Data | ✅ | materialize | — |
| Unescape string | `Unescape_string` | Text / Data | ✅ | materialize | — |
| Unique | `Unique` | Text / Data | ✅ | materialize | `Delimiter: option = Line feed`, `Display count: boolean = false` |
| Convert area | `Convert_area` | Utils | ✅ | materialize | `Input units: option = [Metric]`, `Output units: option = [Metric]` |
| Convert data units | `Convert_data_units` | Utils | ✅ | materialize | `Input units: option = Bits (b)`, `Output units: option = Bits (b)` |
| Convert distance | `Convert_distance` | Utils | ✅ | materialize | `Input units: option = [Metric]`, `Output units: option = [Metric]` |
| Convert mass | `Convert_mass` | Utils | ✅ | materialize | `Input units: option = [Metric]`, `Output units: option = [Metric]` |
| Convert speed | `Convert_speed` | Utils | ✅ | materialize | `Input units: option = [Metric]`, `Output units: option = [Metric]` |
| Count occurrences | `Count_occurrences` | Utils | ✅ | materialize | `Search string: toggleString = map[option:Simple string…` |
| Diff | `Diff` | Utils | ✅ | materialize | `Sample delimiter: binaryString = \n\n`, `Diff by: option = Character`, `Show added: boolean = true`, `Show removed: boolean = true`, `Show subtraction: boolean = false`, `Ignore whitespace: boolean = false` |
| Drop bytes | `Drop_bytes` | Utils | ✅ | materialize | `Start: number = 0`, `Length: number = 5`, `Apply to each line: boolean = false` |
| Escape string | `Escape_string` | Utils | ✅ | materialize | `Escape level: option = Special chars`, `Escape quote: option = Single`, `JSON compatible: boolean = false`, `ES6 compatible: boolean = true`, `Uppercase hex: boolean = false` |
| Expand alphabet range | `Expand_alphabet_range` | Utils | ✅ | materialize | `Delimiter: binaryString = ` |
| File Tree | `File_Tree` | Utils | ✅ | materialize | `File Path Delimiter: binaryString = /`, `Delimiter: option = Line feed` |
| From Case Insensitive Regex | `From_Case_Insensitive_Regex` | Utils | ✅ | materialize | — |
| Fuzzy Match | `Fuzzy_Match` | Utils | ✅ | materialize | `Search: binaryString = `, `Sequential bonus: number = 15`, `Separator bonus: number = 30`, `Camel bonus: number = 30`, `First letter bonus: number = 15`, `Leading letter penalty: number = -5`, `Max leading letter penalty: number = -15`, `Unmatched letter penalty: number = -1` |
| Get All Casings | `Get_All_Casings` | Utils | ✅ | materialize | — |
| Hamming Distance | `Hamming_Distance` | Utils | ✅ | materialize | `Delimiter: binaryString = \n\n`, `Unit: option = Byte`, `Input type: option = Raw string` |
| Levenshtein Distance | `Levenshtein_Distance` | Utils | ✅ | materialize | `Sample delimiter: binaryString = \n`, `Insertion cost: number = 1`, `Deletion cost: number = 1`, `Substitution cost: number = 1` |
| Offset checker | `Offset_checker` | Utils | ✅ | materialize | `Sample delimiter: binaryString = \n\n` |
| Pad lines | `Pad_lines` | Utils | ✅ | materialize | `Position: option = Start`, `Length: number = 5`, `Character: binaryString =  ` |
| Parse ObjectID timestamp | `Parse_ObjectID_timestamp` | Utils | ✅ | materialize | — |
| Parse UNIX file permissions | `Parse_UNIX_file_permissions` | Utils | ✅ | materialize | — |
| Parse colour code | `Parse_colour_code` | Utils | ✅ | materialize | — |
| Remove ANSI Escape Codes | `Remove_ANSI_Escape_Codes` | Utils | ✅ | materialize | — |
| Shuffle | `Shuffle` | Utils | ✅ | materialize | `Delimiter: option = Line feed` |
| Sleep | `Sleep` | Utils | ✅ | materialize | `Time (ms): number = 1000` |
| Sort | `Sort` | Utils | ✅ | materialize | `Delimiter: option = Line feed`, `Reverse: boolean = false`, `Order: option = Alphabetical (case sensi…` |
| Split | `Split` | Utils | ✅ | materialize | `Split delimiter: editableOptionShort = Comma`, `Join delimiter: editableOptionShort = Line feed` |
| Take bytes | `Take_bytes` | Utils | ✅ | materialize | `Start: number = 0`, `Length: number = 5`, `Apply to each line: boolean = false` |
| To Case Insensitive Regex | `To_Case_Insensitive_Regex` | Utils | ✅ | materialize | — |
| To Table | `To_Table` | Utils | ✅ | materialize | `Cell delimiters: binaryString = ,`, `Row delimiters: binaryString = \r\n`, `Make first row header: boolean = false`, `Format: option = ASCII` |
| Wrap | `Wrap` | Utils | ✅ | materialize | `Line Width: number = 64` |

<!-- END GENERATED OPERATIONS -->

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

- **未対応**: `Optical Character Recognition` は枠だけ用意しています（実行すると明示エラー）。実用的な精度には学習済みモデルが必要で、依存なし・低メモリという方針に合わないためです。
- **未対応**: `Snefru`。S-box の定数表を独立に検証できていないため登録していません。
- **一部対応**: `GOST Sign` / `GOST Verify` は公式と同じくブロック暗号 MAC です。GOST 28147-89 と Magma に対応し、Kuznyechik と一部の S-box セットは未対応（選ぶと明示エラー）です。
- **サブセット**: `XPath expression` / `JPath expression` / `CSS selector` / `Jsonata Query` / `Template` / `Jq` / `Render Markdown` / `Syntax highlighter` / `Parse User Agent` / `Parse IP range` / `Parse IPv6 address` / `Parse TLS record` は標準ライブラリだけで実装した実用的なサブセットで、各操作の Description に対応範囲を書いています。公式と同一の出力は保証しません。
- **サブセット**: `Convert co-ordinate format` は 10 進度・度分秒・度分・geohash に対応し、UTM / MGRS / OSNG / ECEF は未対応です。`Show on map` は地図の URL と座標を出力するだけで、通信はしません。
- **サブセット**: `Extract Files` は主要なファイル署名を ZIP にまとめて出力します。`Parse QR Code` は正面から撮った（遠近補正の要らない）QR コードが対象です。
- **サブセット**: PGP 系の操作は標準ライブラリだけで書いた RFC 4880 のサブセット（RSA 鍵）です。他の鍵種別や古い形式は読めない場合があります。
- **サブセット**: `Magic` は主要なエンコード（Base64 / Hex / URL / gzip / ROT13 など）を深さ制限つきで試す簡易版です。言語検出は行いません。
- **表示**: `Play Media` / `Render PDF` / `Render Image` は HTML を返し、画面側でスクリプトも通信も許可しないサンドボックスの `iframe` に表示します（Text / HTML 切り替え）。埋め込めるデータの大きさには上限があります。
- **セキュリティ上の挙動**: `JWT Verify` は `alg: none`（大文字小文字を問わず）を常に拒否し、HMAC 系で PEM 鍵を共有鍵として使うことも拒否します。ハッシュのラウンド数・出力長などユーザー指定のパラメーターには上限があります。演算内の panic はエンジンが捕まえてエラーに変換します。
- **メモリ**: 処理方式（Stream / Materialize）と上限は下記「Memory behaviour」を参照してください。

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

- **サブセット**: `JavaScript Beautify` は標準ライブラリだけで書いたヒューリスティックな整形で、js-beautify と出力が異なる場合があります。`JavaScript Parser` は主要な ES 構文を扱う簡易パーサーで、Esprima と完全には一致しません（入力 16 MiB・ネスト深さに上限あり）。
