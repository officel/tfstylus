# tfstylus 概要

- tfstylus は terraform のスタイルを統一することを目的としたツールです
- 鉄筆やけがき針のような硬質な素材で線を引くように、スタイルを揃えたいという願いが込められています
- 主に terraform のスタイルガイドを参考にスタイルをチェックして整えます
- [Style Guide - Configuration Language | Terraform | HashiCorp Developer](https://developer.hashicorp.com/terraform/language/style)
- [Standard Module Structure | Terraform | HashiCorp Developer](https://developer.hashicorp.com/terraform/language/modules/develop/structure)
- ユーザープラクティスに基づいた恣意的なスタイル設定を取り込むことで、prettier 同様にスタイルに対する論争を終わらせます

## 判断の優先順位

```text
Terraform の意味を壊さない
  > コメントの意味・所属を壊さない
  > 変更量を小さくする
  > すべてを完全にソートする
```

完全な整列よりも、不確実な領域を変更しないことを優先します。
「候補」「未決定」と記載した仕様は、対象機能の実装前に合意します。
実装済み・意図的な対象外・保留・未決定の現状一覧は[機能の実装状況](docs/feature-status.md)を参照してください。

## 入力前提と責務

`terraform fmt` と `terraform validate` が済んだユーザーコードを入力として期待します。
実行履歴は確認せず、CLI から Terraform の実行、provider 取得、ネットワークアクセスを行いません。
HCL の構文解析に失敗した入力は、従来どおり変更しません。

Terraform が担うのは、許可要素、ラベル、必須性、排他、型・値などの妥当性です。
tfstylus が担うのは、配置規則、元ソースとコメント所属の保持、非破壊性と冪等性です。
入力が有効でも並べ替えが安全とは限らないため、変換候補の保持検証は継続します。
tfstylus 自身の設定ファイルや CLI オプションの検証は、この責務整理の対象外です。

# 動作に関する期待

## デフォルトの挙動

- 引数なしで実行された場合、ヘルプおよびバージョン情報を出力して終了します
- `--help` / `-h` は Usage を出力して終了します
- `version` サブコマンドはバージョン情報を出力して終了します
- 旧 `--version` は未知のオプションとして拒否します
- `-v` / `--verbose` は詳細ログを stderr に追加します。1 回は info、2 回は debug、3 回以上は trace です。`-vv` や混在・反復指定を加算し、コマンドの前後に指定できます。値は取りません
- 詳細ログはレベル付きで処理開始・終了・対象件数、debug では採用設定と対象ファイル、trace では探索・検証段階を表示します。ソース本文・設定値は表示しません。ヘルプはログを追加しません
- 通常出力・diff・既存の警告とエラー・終了コードは verbose によらず保持します

## 未知のコマンド

- 未知のコマンドを指定した場合、標準エラーへ `unknown command: <command>` を出力し、終了コード 1 で終了します
- `init`、`plan`、`apply`、`version` は既知のコマンドとして扱います
- 旧 `check` / `run` は未知のコマンドとして拒否し、互換エイリアスは残しません

## -c/--config 引数（全サブコマンドで有効）

- `-c/--config string` 引数を渡した場合、`string` をHCL形式の設定ファイルとして読み込みます。`init` では作成先として扱います
- 設定引数はサブコマンドの前後どちらにも指定できます。値の欠落と複数指定はエラーです
- 空の設定ファイルを有効とし、未定義の属性・ブロックをエラーにします
- 明示したファイルの読み込みまたは解析に失敗した場合、エラーで終了し、自動探索へ切り替えません
- デフォルトの設定ファイル名は `.tfstylus.hcl` とし、以下の順序で検索して最初に見つかったものを使用します

  - `./.tfstylus.hcl` カレントディレクトリ
  - `./.config/.tfstylus.hcl` .config ディレクトリ
  - 見つかるまでこの順序で上位のディレクトリを検索します
- ファイルシステムのルートまで見つからない場合は、ユーザーホームディレクトリで同じ順序の候補を確認します。ホームでも見つからない場合は設定なしとして続行します
- 候補の検査ではシンボリックリンクを追跡し、リンク先が通常ファイルなら使用します
- 不在以外の候補検査エラー、通常ファイルでない候補、発見した設定の読み込み・解析エラーは返し、親の候補へフォールバックしません

## 対象ファイルの探索

- `plan` / `apply` は、指定がなければカレントディレクトリ直下を対象にします。引数なしのヘルプ・バージョン表示は変更しません
- `--chdir DIR` / `--chdir=DIR` で探索の起点を指定します。相対指定は実行開始時のカレントディレクトリを基準に解決します
- `-r` / `--recursive` は `plan` / `apply` 共通で、起点と配下の各ディレクトリを探索します。`--chdir` と併用できます。`--recursive=true` / `--recursive=false`（`-r=true` / `-r=false`）も指定できます
- オプションはサブコマンドの前後に指定できます。`--chdir` の空値・欠落・複数指定、無効な真偽値、未知のオプション、追加の位置引数はエラーです
- 再帰では隠しディレクトリ（`.terraform`、`.git` など）とディレクトリへのシンボリックリンクを辿りません。通常の子ディレクトリはモジュール参照の有無によらず探索し、`module` の source は解析・追跡しません
- 再帰の起点が `.` の場合、隠し名のカレントディレクトリも含めます。明示した隠し名の起点とディレクトリリンクの起点は再帰ではスキップします。非再帰では明示先の直下を読みます
- 小文字の `.tf` / `.tf.json` / `.tfquery.hcl` を列挙します。`override.tf`、`*_override.tf` と JSON 版も対象です。`.tfquery.hcl` には list block の整列だけを適用します。命名規則からの除外は探索からの除外ではありません
- `.` で始まるファイル、末尾が `~` のファイル、先頭と末尾が `#` のファイルを除外します。`.tfvars`、`.tfvars.json`、その他の拡張子は対象外です
- 通常ファイルへのシンボリックリンクはリンク側のパスで列挙します。ディレクトリ・特殊ファイルは対象外です。壊れた候補リンクや候補の検査失敗はエラーです
- ディレクトリごとに直下のファイルをまとめ、ディレクトリとファイルを辞書順で列挙します。子のファイルを親の処理単位へ混ぜず、内部のパスは絶対パスに揃えます
- 空ディレクトリも探索結果に含め、対象ファイルがないこと自体はエラーにしません。起点不在、起点が非ディレクトリ、読込・検査失敗では部分結果を使用しません
- 設定の自動探索は各対象ディレクトリを起点に、既存の親・ホーム探索順で解決します。`plan` / `apply` の相対 `-c` / `--config` は実行時のカレントディレクトリ基準で、`-r` や `--chdir` の影響を受けません。明示指定は相対・絶対ともに全対象で共通ファイルとして使用します。対象ファイルがないディレクトリでも設定を検査します
- プロセスのカレントディレクトリは変更しません。ヘルプ・バージョン表示時は対象と設定の探索を行いません
- `plan` は列挙したファイルを変更しません。`apply` は事前検証後に変更対象だけを書き換えます。JSON の整形と通常の一覧出力は行いません

## init サブコマンド

- 全設定を明示的に `false` にした設定ファイルを作成します。テンプレートは `internal/app/init.hcl` にまとめ、実行ファイルへ埋め込みます
- 通常は起点直下の `.tfstylus.hcl`、`.config/.tfstylus.hcl` の順に存在を確認し、どちらかがあればその旨を表示して終了コード `0` で終了します。親・ホームは探索しません
- 既存設定がなければ起点直下の `.tfstylus.hcl` を作成します。`-c` / `--config` 指定時は指定先だけを確認・作成します
- `--chdir` は確認・作成と相対 `--config` の基準になります。再帰探索や Terraform ファイルの読み込みは行いません
- 既存のディレクトリやリンク（壊れたリンクを含む）も既存として扱い、上書きしません。同時実行でも排他的に新規作成します
- 親ディレクトリは自動作成しません。作成成功はメッセージを表示して終了コード `0`、検査・書き込み失敗は終了コード `2` です

## plan サブコマンド

- ファイルは変更しない
- 変更されるファイルと変更箇所をリストし、元入力上の行・列とルール名・理由を表示します
- 元構想の dry-run に相当する非破壊の事前確認を、このサブコマンドが担当します
- 通常の変更報告に unified diff を常時追加します。`-d` / `--diff` は受け付けません
- 終了コードは変更なし `0`、変更予定あり `1`、探索・設定・解析・安全性・出力等のエラー `2` です。スキップは警告として表示します
- 全対象の検証が正常に終わり変更がない場合は、`No changes.` と改行を1回だけ表示します。対象なし・全ルール無効も含みます。エラーや安全スキップ時には表示しません

## apply サブコマンド

- ファイルをチェックして変更します
- 現在の入力と設定から変換候補を再計算し、確認待ちなしで適用します。保存済み plan の読み込みや適用は行いません
- 書き込みはこのサブコマンドの明示指定時だけ行い、`plan` と同じ変換候補を使用します
- 書き込みを始める前に、全対象の入力と変換候補を解析・検証します。失敗があれば一切書き込みません
- 変更対象は通常ファイルに限り、シンボリックリンクは拒否します。置換後もpermission modeを維持します
- 元ファイルと同じディレクトリの一時ファイルへ候補を書き、書き込み・同期・close後にatomic renameで置換します。失敗時は一時ファイルを削除し、対象ファイルを保持します
- 読み込み後の外部変更は、置換直前にfile identityと内容を再確認して検出した場合に中止します。再確認からrenameまでの競合は完全には防げません
- 複数ファイルは順次置換します。各置換はatomicですが複数ファイルの一括更新ではなく、途中のI/O失敗で先行ファイルが更新済みの場合があります
- `-r` / `--recursive` は `plan` / `apply` 共通で、コマンドの前後に指定できます。`-d` / `--diff` は `apply` 専用で、前後どちらにも指定できます。値は取らず、その他のコマンドでは拒否します
- `apply -d` / `apply --diff` は全対象の適用成功後に元入力と適用内容の unified diff を表示します。rename は `plan` と同じ git 形式です。dry-run ではなく、通常どおりファイルを変更します
- 事前検証・適用失敗時は差分を表示しません。適用後に差分出力が失敗した場合は終了コード2とし、適用済みの変更は戻しません
- 差分未指定時、または変更がない場合は無出力です。成功時は終了コード0、探索・設定・解析・安全性・I/Oエラーは詳細を出力して終了コード2です
- 元構想の `--dry-run` / `--check` / `--write` / `--in-place` は別名として追加しません

# 処理に関する期待

## 設定ファイル

- すべての変換処理は設定によりオンオフを可能にします
- 設定名は処理の種類を prefix とし、`replace_*`、`rename_*`、`order_*` に統一します。Go の設定フィールドも `Replace*`、`Rename*`、`Order*` とします
- 設定の宣言・既定値・スキーマ・値の検証・一覧・初期設定は名前のアルファベット順に揃えます。設定関連の関数宣言も可能な範囲で名前順にしますが、設定探索と変換の実行順序は依存関係を優先します。詳細は[設定項目の並び順](docs/config.md#設定項目の並び順)を参照してください
- 次回リリースの BREAKING CHANGE として旧 postfix 名を廃止し、互換エイリアスは残しません。旧名を含む設定はエラー、ignore 指定内の旧名は未知のルールとして扱います。混在を解消する理由と全設定の移行表は[設定名の移行](docs/config.md#breaking-change-設定名の-prefix-統一)を参照してください

### required_version の明示置換（実装済み）

歴史のあるコードの `required_version` を、利用者が選んだ制約へ更新する機能です。
使用機能から必要な Terraform バージョンを推論したり、制約を自動修復したりはしません。
背景は [required_version に関する記事](https://zenn.dev/terraform_jp/articles/2026-06-10_terraform_required_version)を参照してください。

```hcl
# 既定値。省略時も置換しません。
replace_required_version = false
```

有効にする場合は、通常の引用文字列で Terraform のバージョン制約を指定します。
次の例では、既存の `required_version` の値を `">= 1.7.0"` に置換します。

```hcl
replace_required_version = ">= 1.7.0"
```

- 設定は `false` または静的な引用文字列のみを受け入れ、型を暗黙変換しません。
  空文字・空白だけ・不正な制約・`true`・`null`・数値・参照・補間・heredoc は設定エラーです。
- 制約の構文は [Terraform の公式文法](https://developer.hashicorp.com/terraform/language/expressions/version-constraints)に従います。
  現在の実行版、リリースの実在、制約の充足可能性、使用機能との適合は検証しません。
- 対象は既存探索で選ばれた `.tf` 内の、全トップレベル `terraform` ブロックの既存属性です。
  override 系の `.tf` も含めます。`.tf.json` と `.tfquery.hcl` は置換しません。
  属性やブロックがなければ追加せず、警告も出しません。
- 元値が通常の静的な引用文字列の場合だけ置換します。元制約の新旧や妥当性は判定しません。
  参照・補間・heredoc・式内コメント・境界を確定できない式は保持して警告します。
  無効時は、この置換ルールによる変更・警告を行いません。
- 指定値はデコードした文字列をそのまま HCL の引用文字列として出力します。
  元値のデコード結果が指定値と一致すれば、表記も保持して変更しません。
  制約の論理同値性の比較や正規化は行いません。
- `order_required_version` とは独立し、配置ルールが無効でも置換できます。
  ディレクトリごとの設定解決と、他の有効な整列・rename の範囲は変更しません。
- この明示設定による対象式の置換だけを、Terraform の意味・式・文字列を保持する方針の例外とします。
  属性名・等号・前後空白・改行・前置／末尾コメント・他の式は元の byte 列を保持します。
  コメント本文が旧制約を説明していても、自動では書き換えません。
  他の独立した整列ルールによる元チャンクの移動は、従来の保持検証に従います。
- `plan` は元入力の位置・ルール・理由と unified diff を表示し、入力を変更しません。
  `apply` は同じ候補を全件事前検証し、既存の atomic 置換で書き込みます。
  変更なし `0`、`plan` の変更予定あり `1`、設定エラー・安全スキップ `2` の既存仕様に従います。
- 候補の再解析に加え、対象式が指定値になったこと、非対象 byte とコメント所属の保持を検証します。
  長さの変化は対象式に限って許可し、共通の保持検証を無条件に緩めません。
  同じ設定で再実行した候補が byte 単位で同一であることを確認します。

ルール名は `terraform/replace-required-version`、制約 parser は `github.com/hashicorp/go-version` です。
既存整列の候補検証を終えた後に置換し、その中間入力に対して専用の保持検証を行います。
変更位置は元入力の同じトップレベルブロックの属性へ対応付けます。

### required_providers の version 制約置換（実装済み）

指定した provider source address ごとに、既存の version 制約を更新します。source ごとに設定できる制約は1つです。

```hcl
# 省略または空 map の場合は置換しません。
replace_provider_versions = {
  "hashicorp/aws"    = "~> 6.0"
  "hashicorp/random" = ">= 4.0, < 5.0"
}
```

- 値は静的な HCL object/map constructor とし、キーは空白のない静的 source address、各値は静的な引用文字列の制約に限ります。source address の照合と重複判定は大文字小文字を区別しません。空文字・不正な制約・case-insensitive に重複する source・参照・補間・heredoc などは設定エラーです。
- 制約の構文は [Terraform の公式文法](https://developer.hashicorp.com/terraform/language/expressions/version-constraints)に従い、`github.com/hashicorp/go-version` で検証します。provider source の存在、リリースの実在、制約充足性は検証しません。
- 対象は既存探索で選ばれた `.tf` 内の全トップレベル `terraform` block の `required_providers` にある object 形式の要求です。`source` の静的引用文字列が設定キーと大文字小文字を区別せず一致した場合、その object の既存 `version` だけを置換します。同じ source を使う複数の provider 名にも同じ制約を適用します。`.tf.json` と `.tfquery.hcl` は対象外です。
- 要求 object・`source`・`version` がない場合は何も追加しません。source が設定にない要求や従来の文字列形式は保持します。設定対象の source に対応する `version` が静的な引用文字列でない場合は保持して警告します。
- source / version の重複キー、動的 object key、object でも従来の文字列形式でもない要求は、安全に対象を特定できないため保持して警告します。静的でない source は設定 source と照合できないため変更しません。
- `order_required_providers` とは独立して置換できます。コメント ignore rule は `replace_provider_versions` です。
- 指定した version 式だけを HCL の引用文字列として置換し、source の元表記、属性名、区切り、空白、コメントおよび他の byte は保持します。候補の再解析、設定値との一致、非対象 byte の保持を専用検証し、同じ設定での byte 単位の冪等性を確認します。
- `plan` は元入力上の位置と `terraform/replace-provider-version` の rule 名で報告し、入力を変更しません。`apply` は同じ候補を事前検証してから既存の atomic 置換で書き込みます。

## ファイルの命名規則

- 公式のスタイルガイドは、通常用とモジュール用の2つのドキュメントがあります
- 通常用は若干初心者向け、モジュール用は高度な使い方として terraform module のリポジトリ用になっています
- tfstylus ではこれらを組み合わせた命名規則およびファイル名を採用します

  - `locals.tf`
  - `main.tf`
  - `outputs.tf`
  - `terraform.tf`
  - `variables.tf`
  - `backend.tf`、`providers.tf`、`versions.tf` は通常の標準名として使わない方針です。ただし、同一ディレクトリに `terraform.tf` がない場合は、トップレベルの `terraform` ブロックを含む最初の候補ファイルを `terraform.tf` へ rename します
  - `override.tf` は設計思想によるものなので命名規則としては無視します（あってもなくてもよい）

### locals.tf への rename（実装済み）

ファイル名と内容の対応は強制しません。例外として、`local.tf` を `locals.tf`、`output.tf` を `outputs.tf`、`variable.tf` を `variables.tf` へ rename します。

- 対象は `.tf` のみで、`.tf.json`・`.tfquery.hcl`・override 系は対象外です。判定はディレクトリ単位で、親子をまたぎません。
- 同一ディレクトリで `local.tf` にトップレベルの `locals` ブロックがあり（HCL 解析で判定）、`locals.tf` が存在しない場合だけ rename します。
- `locals.tf` のみ、`local.tf` に `locals` ブロックなし、両方存在の場合は、何もせず警告もしません。
- 構文解析に失敗した `local.tf` は既存どおりエラー（終了コード 2）です。`local.tf` がシンボリックリンクなら拒否します。`locals.tf` は壊れたリンクでも存在とみなします。
- ルール名は `file-name/locals`、設定キーは `rename_locals_file` です。既定は有効で、`false` で無効にできます。
- `apply` は全対象を検証し、内容置換を全件完了してから rename します。rename 直前に `local.tf` が通常ファイルで、内容が処理済みの候補と一致することを再確認します。
- 宛先の上書きを避けるため `os.Link` と `os.Remove` で rename します。`os.Link` は既存の宛先があると失敗し、`local.tf` を残します。ハードリンクを使えない環境（FAT/exFAT、一部のネットワークファイルシステムなど）は対象外で、エラー（終了コード 2）として `local.tf` を残します。
- どの失敗でも有効な内容が `local.tf` か `locals.tf` に残ります。再実行は rename だけを再開し、衝突時は「両方存在」として何もしません。
- `plan` の通常出力は `path: rename to path [file-name/locals] reason` で、行・列は付けません。
- `plan` は git 形式（`diff --git`、`similarity index N%`、`rename from`、`rename to`）で、類似度を常に表示します。内容変更があれば続けて内容差分を出します。
- 終了コードは変更予定ありが `1`、判定不能が `2` です。2 回目の実行は `local.tf` がなく、変更されません。

### outputs.tf への rename（実装済み）

- 同一ディレクトリで `output.tf` にトップレベルの `output` ブロックがあり（HCL 解析で判定）、`outputs.tf` が存在しない場合だけ rename します。混在ファイルも対象で、ブロック移動・統合は行いません。
- ルール名は `file-name/outputs`、設定キーは `rename_outputs_file` です。既定は有効で、`false` で無効にできます。`order_output` とは独立です。
- 対象拡張子、非対象時の無処理、衝突・リンクの判定、`plan` と diff、`apply` の処理順・上書き防止・内容保持、終了コード、冪等性は locals と同じです。通常報告には outputs 用のルール名と理由を使います。
- 壊れた宛先リンクは rename 判定では既存とみなします。ただし CLI の探索で先に検査エラー（終了コード 2）になる場合があり、書き込みは行いません。

### variables.tf への rename（実装済み）

- 同一ディレクトリで `variable.tf` にトップレベルの `variable` ブロックがあり（HCL 解析で判定）、`variables.tf` が存在しない場合だけ rename します。混在ファイルも対象で、ブロック移動・統合は行いません。
- ルール名は `file-name/variables`、設定キーは `rename_variables_file` です。既定は有効で、`false` で無効にできます。`order_variable` と他の rename 設定とは独立です。
- 対象拡張子、非対象時の無処理、衝突・リンクの判定、`plan` と diff、`apply` の処理順・上書き防止・内容保持、終了コード、冪等性は locals・outputs と同じです。通常報告には variables 用のルール名と理由を使います。

### terraform.tf への rename（実装済み）

- 同一ディレクトリに `terraform.tf` がない場合、`backend.tf`、`providers.tf`、`versions.tf` の順に調べ、トップレベルの `terraform` ブロックを含む最初の候補一件だけを rename します。候補がない、適合するブロックがない、または宛先が存在する場合は、この rename ルールでは何もしません。
- 判定はディレクトリごとで、`.tf` のみが対象です。JSON、query、override 系は対象外です。複数候補が適合しても残りは rename せず、混在ブロックや複数の `terraform` ブロックを統合しません。
- ルール名は `file-name/terraform`、設定キーは `rename_terraform_file` です。既定は有効で、`false` で無効にできます。他の rename・整列設定とは独立です。
- `plan` と diff、`apply` の処理順・上書き防止・内容と権限の保持、失敗時の元ファイル保持、終了コード、冪等性は locals・outputs・variables と同じです。選択元のシンボリックリンクは拒否します。
- 壊れた宛先リンクも rename 判定では存在とみなします。ただし CLI の探索で先に検査エラー（終了コード 2）になる場合があり、書き込みは行いません。

## リソースの記載順序の並べ替え

- リソースの並べ替えは実施しない
- 特定の順番に並らべるほうが見やすいが、それはユーザー側の責務
- リソースの並び順による可読性はコードを書く人の領分だということです

## プロパティの並べ替え

- `terraform fmt` よりも少しだけ強い強制力で書式を統一します
- 共通順位を基本とし、ブロック固有の順序は小さな例外として表現します

### 共通順位（実装済み）

メタ引数として扱う文脈では、次の順序を基本とします。

```text
count / for_each
id
name
display_name
provider
一般属性
一般ブロック
tag / tags
lifecycle
depends_on
```

`count` と `for_each` は同順位です。存在する片方を先頭へ配置し、排他の検証や修復は行いません。
`resource` / `data` / `ephemeral` / `check` 内の `data` / `list` では、完全一致する属性 `id` → `name` → `display_name` を `count` / `for_each` と `provider` の間へ配置します。`module` では固有順序として、`source` → `version` → `count` / `for_each` → `id` → `name` → その他の入力を適用します。
存在する属性だけを移動し、`*_id` とその他の `*_name` は一般属性のまま保持します。同名ブロックやネスト内部のキーは対象外です。
同順位の属性・ブロックは元の相対順を保持します。
`resource` / `data` / `ephemeral` / `check` 内の `data` では、`tag` / `tags` という名前の属性・ブロックを一般ブロックの後、`lifecycle` / `depends_on` の前へ配置します。
同名でも provider 設定や module 入力などの別文脈へ、このメタ引数規則を機械的に適用しません。`module` の `id` / `name` は上記の module 固有順序で扱います。

`variable`、`output`、`module`、`provider`、`terraform` などの固有順序と既存の内部整列範囲は維持します。
一般属性は文脈ごとの既定グループに入り、名前順には並べません。
`check` 内の `data` も上記の基本順位を使い、固有ネストブロックの内部は整列しません。
`list` は `provider` 以降の `include_resource` → `limit` → 一般属性 → ブロック群という固有順位を維持します。
`action` にはアイデンティティ属性の優先順位を適用せず、従来の固有順位を維持します。
未知要素の存在、ラベル数、識別子、排他や値の意味だけを理由に順位変換を拒否しません。
未知ブロックの内部と、順序依存の可能性がある要素の相対順は保持します。
対象の識別・境界・コメント所属を確定できない場合の安全なスキップは維持します。

各ブロック文書はこの共通方針に沿った現行の順位・警告条件を記載します。

### トップレベルブロック毎のドキュメント

整列順、保持条件、警告条件、設定は次の各ドキュメントを参照してください。共通の説明は [README](docs/blocks/README.md) を参照してください

- [action](docs/blocks/action.md)
- [check](docs/blocks/check.md)
- [data](docs/blocks/data.md)
- [ephemeral](docs/blocks/ephemeral.md)
- [import](docs/blocks/import.md)
- [list](docs/blocks/list.md)
- [module](docs/blocks/module.md)
- [moved](docs/blocks/moved.md)
- [output](docs/blocks/output.md)
- [provider](docs/blocks/provider.md)
- [removed](docs/blocks/removed.md)
- [resource](docs/blocks/resource.md)
- [terraform](docs/blocks/terraform.md)
- [variable](docs/blocks/variable.md)

### ネストしたブロック

- ネストブロックの配置と内部整列の範囲は、各トップレベルブロックのユーザードキュメントに従います。[resource](docs/blocks/resource.md)、[data](docs/blocks/data.md)、[ephemeral](docs/blocks/ephemeral.md)では `lifecycle` の扱いが異なります。
- ネストブロックもコメント付きチャンクとして扱い、移動と内部の整列を別の操作として判断します
- `dynamic`、プロバイダー固有、未知のブロック型を勝手に意味付けしません。同型の反復ブロックなど、順序が意味を持つ可能性があるものは相対順を維持します
- 安全に移動できないブロックをまたぐ並べ替えは行わず、その領域をスキップします

### lifecycle ブロック内の順序

`resource`、`data`、`ephemeral`、`removed` 内の `lifecycle` 要素は、Terraform 公式資料の説明見出し順を共通の整列規約として使用します。これは Terraform が要求する順序ではありません。

```text
action_trigger
create_before_destroy
prevent_destroy
ignore_changes
replace_triggered_by
precondition
postcondition
destroy
その他の属性・ブロック
```

同順位の要素と未認識の要素は入力相対順を保持します。要素と所属コメントを元ソースのチャンクとして移動し、プロバイダーやブロック種別ごとの対応可否を判定しません。`action_trigger`、`precondition`、`postcondition` などの内部は、この規則では整列しません。既存の ephemeral 条件内部の整列規則は別に適用します。

# 安全なソース変換

## 共通処理の構成（実装済み）

継承による Template Method ではなく、共通関数へ小さな順序ポリシーや候補生成関数を渡します。
ブロック固有コードは順位の例外と明示対象の内部整列だけを担い、次の処理を共有します。

- 文脈付き順位の決定と同順位の安定整列。
- コメント付きチャンクの境界・所属判定と、重複しない編集の適用。
- 候補の再解析、入力由来の要素・コメント所属・非対象バイトの保持検証。
- 対象の走査、変更・診断の収集、変換の合成と失敗時の元ソース保持。

HCL body と provider 要求オブジェクトの区切りの差、親子編集、部分スキップの単位は明示的に扱います。
変換関数自身による期待値の再生成だけを、安全性の独立した証明にはしません。
許可したチャンク移動と入力由来の元断片を照合し、順位の正しさは独立した入出力期待値テストで確認します。
巨大な interface、プラグイン基盤、任意の再帰整列は導入しません。

`validateSourceCandidate` は候補を HCL として再解析し、非対象 byte の一致、対象 block の入力 chunk と rank 順、再構成した候補 byte を照合します。同名・同ラベルの反復要素も入力順と本文 chunk で対応付け、名前だけでは照合しません。未変更で安全スキップされた領域は元 byte が一致する場合だけ通し、親子編集は明示した policy の範囲で再帰検証します。
`required_providers` の object expression は HCL body と異なる境界を持つため、共通検証内の限定 adapter が許可 key の順序だけを認め、各値・key chunk・コメント byte を入力と照合します。`provider_meta` はprovider定義の不透明blockであり、全段変換後にも反復ラベルを含むblock byteと相対順を確認する集約guardを残します。

順位計算と安定整列、チャンク・編集、候補の保持検証、実行手順の合成は共通 helper と候補検証で実装します。
各ブロックの例外順位と対象内部範囲は専用 policy が管理します。

`runBlockTransform` はブロック型、候補生成、保持validatorを受け取り、トップレベル走査、候補blockの編集適用、変更・局所診断の収集、候補検証を共通実行します。候補生成時の診断はそのblockだけをスキップし、候補検証失敗は入力全体へ戻して変更一覧を破棄します。check/data/ephemeralなどの親子候補生成は専用callback内で段階処理します。
`runTransformPipeline` は有効な変換stepを宣言順に実行し、step間で候補を再解析します。step固有の安全スキップは直前候補を保ち、再解析または最終validatorの失敗は元入力全体へ戻して変更一覧を破棄します。Terraformの`provider_meta`保持guardは全stepの後に適用します。

共通チャンクは `sourceChunk` が元ソース上の byte 範囲と複製した元断片を持ち、`sourceChunksFromBounds` が範囲から構築します。
コメント所属は `assignSourceComments` に集約し、要素の元位置・末尾コメントの行終端・token の走査方向など、既存処理の差は小さな policy で明示します。
通常の置換は `applySourceEdits` が範囲外・重複範囲を適用前に拒否し、入力 edit slice を変更せず後方から適用します。
`insertAt` を使う移動は `applySourceMoves` が移動元の重複・範囲・byte 数と交差を検査し、範囲外へ移す場合は指定byteが元範囲と一致することも検査します。同じ開始位置での内部再整列は、その構文向けに切り出した入力chunkから候補を作ります。required provider object の項目境界解析と Terraform body の境界解析は、それぞれの構文に応じた専用処理を維持します。
check と ephemeral の親子編集は、子編集後の再解析を挟んでから親を処理します。

## 解析と編集方式

Go の `github.com/hashicorp/hcl/v2` と `hclsyntax` を使います。
構文木と位置情報で属性・ブロックの種類、名前、範囲を特定し、コメントは字句情報と周辺の元ソースから判定します。
位置の byte offset と、行・列や Unicode の文字数を混同しません。

1. 元ファイルを byte 列として読み込み、保持します。
2. HCL として解析し、失敗したら書き込みません。
3. 対象 body の属性・ブロックの元ソース範囲を特定します。
4. コメント・空白・改行を含むチャンクを作成し、所属を確定できなければ対象領域をスキップして警告します。
5. 許可された規則にしたがってチャンクを並べ替え、対象 body の範囲だけを置換します。
6. 変換候補を再解析し、入力由来のsource chunk・許可rank・式・非対象byte・コメント所属の保持を共通検証します。独立した期待出力fixtureで順位を確認します。
7. 検証済みの候補を事前確認・差分表示に渡し、明示的な書き込み時だけ適用します。

整列では、元の式、文字列、heredoc、ネストしたブロックの断片は再生成しません。
明示設定された `required_version` と provider version の置換だけは、上記の限定例外に従います。
複数の範囲を編集する場合、重複する親・子の編集をそのまま適用しないようにします。
構文解析成功だけでは Terraform の意味やコメント所属の保持を証明できません。

`hclwrite` は必要な限定用途に留めます。次の方式を並べ替えに用いません。

- HCL 全体を `map[string]any` へデコードして再出力する。
- 正規表現だけでコメント・heredoc・ネスト構造を分解する。
- `RemoveAttribute` と `SetAttributeRaw`、または `Expr().BuildTokens(nil)` だけで元属性を再生成する。
- `NewEmptyFile` に整列済み要素だけを追加し、元の未構造化トークンを捨てる。

## コメントの分類と所属

最低限、次を区別します。

- ファイルヘッダーとフッター。
- 属性直前・ブロック直前のコメント。
- 行末コメントとブロック末尾コメント。
- 独立コメントとセクションコメント。
- heredoc・文字列・テンプレート内部のコメントに見える文字列。

属性の終端と同じ行にあるコメントは、その属性の行末コメントとして扱います。
属性やブロックの直前に空行なしで連続するコメント行は、所属が一意に確定できる場合だけ先行コメントとして付属させます。
複数行の連続コメントもまとめて扱い、本文・種別（`#`、`//`、`/* ... */`）・相対順を保持します。

要素との間に空行があるコメントは原則として独立コメントです。
ファイル先頭から続くコメント群が後続要素と空行で分離されていればヘッダーとして先頭に固定し、ファイル末尾のフッターも末尾に固定します。
ブロック末尾や閉じ波括弧付近のコメント、複数要素にまたがる `/* ... */` など、所属が曖昧なものを推測して直後の要素へ付属させません。

独立コメントをまたいで要素を移動しません。
初期の安全モードでは、所属を確定できない独立・セクションコメントを含む対象 body の並べ替えをスキップし、理由と位置を `path:line:column: warning: skipped: reason` 形式で警告します。
`plan` はこのスキップを検出した場合でも処理を継続し、終了コード `2` で返します。`apply` は同じ検証失敗を書き込み前の安全性チェックとして扱います。
コメントを固定した部分領域ソートは将来の候補であり、初期実装で暗黙に行いません。

heredoc、文字列リテラル、テンプレート内部の `#` や `//` を、外側の要素に付属するコメントとして走査しません。
式内部にある本物のコメントも式の元断片と一緒に保持し、外へ取り出しません。

## コメント付きチャンク

概念上、移動単位は次の情報を含みます。実装上の型をこの形に固定するものではありません。

```text
Chunk {
  leading_comments
  leading_whitespace
  body
  trailing_comment
  trailing_newline
}
```

`body` だけでなく、所属が確定したコメントと周辺の元ソースをまとめて移動します。
たとえば、次の `# AMI` は `ami` と、行末コメントは `instance_type` と一緒に扱います。

```hcl
# AMI
ami = var.ami

instance_type = "t3.micro" # 小さいインスタンス
```

body の境界・空行・インデント・最終改行も失わないよう範囲を割り当てます。
チャンク間の空白の割り当てが曖昧な場合は変換しません。
同じ設定で再解析・再分割しても、2回目以降に差分が発生してはなりません。

## 並べ替えないもの

- map / object リテラル内部のキー。
- list / tuple の要素と `for` 式の要素順。
- heredoc、文字列、テンプレート式の内部。
- `dynamic` ブロックの内部。
- プロバイダー固有など、順序が意味を持つ可能性のあるブロックの相対順。
- [コメントによる変換除外](#コメントによる変換除外) で明示された対象範囲。

未知の属性・構文は削除せず保持し、安全に変換できない領域は警告して変更しません。
map / object 内部の整列は明示的なオプションが必要です。
リスト整列を将来追加する場合、属性単位の allowlist と ignore 指定を必須にし、コメントとの関連付けなしに並べ替えません。

## コメントによる変換除外

設定で有効な変換を、HCL コメントまたは Terraform JSON の先頭コメントプロパティから、ファイル単位・トップレベル block 単位で除外できます。コメント指示は設定で無効な機能を有効にしません。

HCL は単独行の `#` コメントだけを指示として認識します。`//`、`/* ... */`、行末コメント、文字列・heredoc・式内部のコメントに見える文字列は指示ではありません。

```hcl
# tfstylus-ignore-file: rename_locals_file, order_required_version

# tfstylus-ignore: order_resource, order_list
resource "example" "manual" {
  second = 2
  first  = 1
}
```

- `# tfstylus-ignore: <rule>, <rule>` は、空行なしで次に続くトップレベル block 1つに適用します。間に通常コメントを置けます。属性やネストした block への指示には使えません。
- `# tfstylus-ignore-file: <rule>, <rule>` は、最初の HCL 要素より前の先頭コメント群にある場合だけ有効です。先頭コメント群では空行と通常コメントを許容します。
- 指示名と rule ID は小文字 snake_case の完全一致です。カンマの前後には空白を置けます。指示コメント本文は指定の文法だけで構成し、同じ行に理由や追加文を付けません。理由は別の通常コメントに記述します。
- ファイル指示と block 指示、同じ対象への複数指示は、rule ID の集合として結合します。重複 ID は1つとして扱います。`all` の省略形はありません。
- 既知 ID と未知 ID が同じ指示にある場合、既知かつ対象に適用可能な ID だけを適用し、未知 ID は無視します。文法不正・位置不正の指示は診断せず通常コメントとして扱います。対象に適用不能な既知 ID は効果がありません。いずれも診断しないため、誤記は変換除外にならず、利用者が rule ID を確認する必要があります。
- block 指示は、指定 rule がその block 内部に行う変換も抑止します。指定 rule が兄弟 block を並べ替える場合、対象 block を元位置に固定し、その前後を別々に整列します。対象 block をまたいで要素を移動しません。
- file rename rule は `tfstylus-ignore-file` でのみ指定できます。block 指示に列挙されても適用しません。

rule ID は設定キー名を使います。各 rule は対応する設定が有効な場合に限り、既存の対象範囲で動作します。

- 並び替え: `order_action`、`order_backend`、`order_check`、`order_cloud`、`order_cloud_workspaces`、`order_data`、`order_ephemeral`、`order_import`、`order_list`、`order_module`、`order_moved`、`order_output`、`order_provider`、`order_removed`、`order_required_providers`、`order_required_version`、`order_resource`、`order_variable`。
- ファイル名変更: `rename_locals_file`、`rename_outputs_file`、`rename_terraform_file`、`rename_variables_file`。
- 置換: `replace_provider_versions`、`replace_required_version`。

HCL の指示は `.tf`（override 版を含む）と `.tfquery.hcl` で認識し、そのファイル形式と rule の既存仕様で適用可能な変換だけを除外します。

`.tf.json` は JSON コメントプロパティのファイル単位指示だけをサポートします。ルート object の最初の `"//"` プロパティ値が `tfstylus-ignore-file: <rule>, <rule>` の文法に一致する場合に有効です。HCL と同じ rule ID を使い、JSON に適用可能な変換だけを抑止します。JSON の block 単位指示はありません。

`sort: off` / `sort: on` による範囲指定は行いません。指示の認識は構文・位置情報に基づき、通常コメントや文字列内の例を推測で指示として扱いません。曖昧なコメント所属が変換の安全性を妨げる場合は既存の安全なスキップ方針に従います。

# 変換実装の検証

変換機能を追加した段階で、次の順に検証します。文書だけの変更で Terraform を実行する必要はありません。

1. 入力と変換候補の HCL 構文解析、元の式・非対象要素の保持を確認します。
2. `terraform fmt -check` またはプロジェクトで定義したフォーマット検証を行います。
3. 利用可能かつ準備済みの環境では `terraform validate` を行います。
4. `git diff --check` を行います。fixture の出力も検査対象にします。
5. 同じ設定でソーターを再実行し、2回目の出力が byte 単位で同一であることを確認します。
6. コメント保持のテストを確認します。

Terraform コマンドは開発時の検証であり、ソーターの CLI から暗黙に実行しません。
利用できない検証は理由とともに記録し、検証のために `terraform init`、プロバイダー取得、`plan`、`apply` を暗黙に行いません。
Go のテスト・静的検査・ビルドと pre-commit は [AGENTS.md](AGENTS.md) に従います。

## コメント保持の fixture

機能の対象範囲に応じて、既存テストへ小さな入出力 fixture を段階的に追加します。

- `#`、`//`、単一行・複数行の `/* ... */`。
- 属性直前・行末・ブロック直前・ブロック末尾のコメント。
- 独立・セクション・ヘッダー・フッターのコメント。
- 空行で分離されたコメントと、空行なしの連続コメント。
- ネストしたブロック内のコメントと、同型の反復ブロック。
- heredoc 内の `#` / `//`、文字列・テンプレート内のコメントに見える文字列。
- map、list、`for` 式内部のコメント。
- 日本語・Unicode を含むコメント、改行形式、最終改行の有無。
- 曖昧な所属、ignore 指定、未対応構文の安全なスキップ。

各 fixture で、本文・種別・相対順・関連要素との関係が保持されていることを確認します。
コメントの存在数だけで安全性を判断せず、独立コメントが別要素へ付け替えられていないことも検証します。
明示設定された `required_version` の対象式以外は、式・heredoc・文字列・非対象断片の元の byte 列を保持します。
順序依存の可能性があるブロックの相対順は変えません。
再解析の成功、解析・候補検証失敗時の非破壊性、冪等性を検証します。
`terraform fmt` に成功しただけでコメント保持が安全だとみなしません。
