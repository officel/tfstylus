# terraform ブロック

- [Terraform block reference | Terraform | HashiCorp Developer](https://developer.hashicorp.com/terraform/language/block/terraform)
- [共通方針](README.md)

## 外側の配置

```hcl
terraform {
  required_version = ">= 1.0"
  backend "local" {
    path = "terraform.tfstate"
  }
}
```

`backend` の代わりに `cloud` も同じ位置に置きます。`required_version` がなければ先頭です。
その他の要素を含む全体の順位は定めず、移動対象以外の相対順を保持します。
`backend` 内部は整列しません。
`backend` / `cloud` の外側の移動では、所属するコメントと次の要素までの空行を含む元ソース断片を移動します。
空行を追加・削除せず、候補検証にも同じ断片境界を使います。

## required_providers

```hcl
terraform {
  required_providers {
    aws = {
      source = "hashicorp/aws"
      version = "~> 6.0"
      configuration_aliases = [aws.west]
    }
  }
}
```

provider 要求の宣言順は変更しません。
対象は、複数行でキーが静的かつ一意であり、項目の境界とコメントの所属を確定できるオブジェクトです。
引用符の有無を問わず静的キーを扱い、HCL で有効な `=` / `:` 区切りを受け入れます。
キー表記、区切り、カンマ、値の元ソースは保持します。

`configuration_aliases` は provider 設定参照のリストとして扱い、定数として評価しません。
従来の文字列形式（例: `aws = "~> 5.0"`）は保持し、オブジェクト形式へ移行しません。
このルールは provider 要求だけが対象であり、任意の map やオブジェクトは整列しません。

### provider version 制約の置換

`replace_provider_versions` に source address と制約の map を指定すると、一致する provider 要求の既存 `version` を置換します。

```hcl
replace_provider_versions = {
  "hashicorp/aws"    = "~> 6.0"
  "hashicorp/random" = ">= 4.0, < 5.0"
}
```

各 source に設定できる制約は1つです。照合では大文字小文字を区別しません。設定キーが異なる casing で Terraform の `source` に一致しても、source の元表記は保持し、version だけを置換します。同じ source を宣言する複数の provider 名には同じ制約を適用します。設定内で casing だけ異なる同一 source を重複指定すると設定エラーになります。
対象の `version` がなければ追加せず、source が未指定または map にない要求も変更しません。置換対象の version が静的な引用文字列でない場合は保持して警告します。
source / version の重複キー、動的 object key、object でも従来の文字列形式でもない要求も保持して警告します。source が静的な引用文字列でなければ照合できないため変更しません。
制約には Terraform の version constraint 文法を使います。source の存在や制約の充足性は検証しません。
このルールは `order_required_providers` から独立し、コメント ignore には `replace_provider_versions` を指定できます。制約の詳細は[設計](../../design.md#required_providers-の-version-制約置換実装済み)を参照してください。

## cloud

```hcl
terraform {
  required_version = ">= 1.0"
  cloud {
    organization = "example"
    hostname = "app.terraform.io"
    token = var.token
    workspaces {
      name = "example"
      project = "example-project"
    }
  }
}
```

`name` の代わりに `tags` を使う場合は、`project` の後に置きます。

```hcl
workspaces {
  project = "example-project"
  tags = ["example"]
}
```

空の `cloud`、属性の省略、`null` や空値は、環境から補完される可能性があるため、それだけではエラーにしません。
tfstylus はプロセス環境を参照せず、`null` や未評価の値から `name` / `tags` の競合を推測しません。

## 保持する内容

- `provider_meta` は解釈・整列せず、配置順位も定めません。個数・ラベルを含めて保持できない候補は適用しません。
- `experiments` の値は評価・整列しません。

## 警告条件

- 外側に複数の `backend` / `cloud` がある場合、`order_backend` は配置を変更せず警告します。両方を併用する場合も含みます。
- provider 要求のオブジェクトが一行、未知・重複・動的キーを含む、または項目境界やコメントの所属が曖昧な場合、そのオブジェクトを保持して警告します。
- `cloud` / `workspaces` の移動時に、独立コメント・要素境界を安全に保てない場合、該当する本体を保持して警告します。

共通方針の安全に移動できない場合は、外側ではその配置変更、provider 要求では該当オブジェクト、`cloud` / `workspaces` では該当本体を保持します。

未知属性・未知ブロックは文脈に応じた一般グループに保持します。同型の `workspaces` block が複数ある場合も block 間の入力相対順を維持し、個数や `name` / `tags` の値競合を検証しません。

## 共通順位との関係

`terraform` ブロックは[共通のブロック順位](README.md#共通方針)では整列せず、上記の対象だけを個別の順位で処理します。backend / cloud や name / tags の排他、ラベル・個数・値を根拠とする妥当性検査、値の静的評価は行いません。
未知属性・静的キーは文脈ごとの一般グループに保持し、未知ブロックの存在だけでは拒否しません。動的キーや重複キーなどで対象・対応関係を安全に特定できない場合は、その理由で変換をスキップします。
コメント・区切り・元断片の保持と親子変換の合成は共通方針に従い、backend 内部や任意の map の整列は追加しません。

## 設定

各ルールを独立して制御します。

| 設定 | 対象 |
| --- | --- |
| `order_backend` | 外側の `backend` / `cloud` の配置 |
| `order_cloud` | `cloud` 内部 |
| `order_cloud_workspaces` | `cloud.workspaces` 内部 |
| `order_required_providers` | provider 要求のオブジェクト内部 |
| `order_required_version` | 外側の `required_version` の配置 |
| `replace_provider_versions` | source address が一致する provider 要求の既存 `version` |

内部整列の設定は、外側の配置ルールを暗黙に有効にしません。

### required_version の明示置換

`replace_required_version` は既定 `false` で、省略時も置換しません。
`replace_required_version = ">= 1.7.0"` のような有効な制約の引用文字列で、既存属性を置換します。
`order_required_version` とは独立し、属性の新規追加や必要バージョンの推論は行いません。
通常の静的な引用文字列以外の元値は保持して警告し、対象式以外の元ソース・コメントは保持します。
設定エラー、対象ファイル、非破壊の確認、候補検証の詳細は
[設計](../../design.md#required_version-の明示置換実装済み)を参照してください。
ルール名は `terraform/replace-required-version` です。`plan` で事前確認できます。

`replace_provider_versions` は既定で空 map のため、省略時も置換しません。source address をキー、制約を値にした map を指定し、該当する既存 `required_providers` の version だけを置換します。詳しくは上記の [provider version 制約の置換](#provider-version-制約の置換)を参照してください。
