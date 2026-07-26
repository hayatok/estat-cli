# estat-cli

日本語 | [English](README.md)

`estat`は、日本の政府統計ポータル
[e-Stat API v3.0](https://www.e-stat.go.jp/api/api-info/e-stat-manual3-0)
を利用するためのCLIクライアントです。

人間とAIエージェントの両方から安全に利用できるよう、安定した出力、
認証情報のマスク、大量取得の制限、統計上の特殊値をゼロへ変換せず保持する
仕組みを備えています。

現在のリリースは、実用可能な読み取り専用MVPである **v0.1.1** です。

## 必要環境

- e-StatのアカウントとアプリケーションID

## インストール

[GitHub Releases](https://github.com/hayatok/estat-cli/releases)から、
利用環境に対応するアーカイブをダウンロードして展開し、`estat`実行ファイルを
`PATH`の通ったディレクトリへ配置してください。

次の環境向けのアーカイブを公開します。

- macOS（`darwin`）：Intel（`amd64`）およびApple Silicon（`arm64`）
- Linux：`amd64`および`arm64`
- Windows：`amd64`

同じReleaseにある`checksums.txt`を使って、ダウンロードしたアーカイブの
チェックサムを確認できます。Release版の実行にGoは必要ありません。

## ソースからビルド

ソースからのビルドにはGo 1.25以上が必要です。macOSでは、開発環境を
次のコマンドで導入できます。

```bash
brew bundle
```

## ビルド

```bash
go build -o estat ./cmd/estat
./estat version
```

タグ付きReleaseはGitHub Actionsによって自動的にビルド・公開されます。
メンテナーは、次のようにセマンティックバージョンのタグをpushして
次回のReleaseを作成できます。

```bash
git tag -a v0.1.2 -m "Release v0.1.2"
git push origin v0.1.2
```

## 認証設定

推奨する設定方法は、対話形式の安全な入力です。

```bash
estat config set
estat config check
```

アプリケーションIDは端末に表示されない状態で入力され、権限`0600`の
設定ファイルへ保存されます。

一時的な実行環境では、環境変数も利用できます。

```bash
export ESTAT_APP_ID="your-application-id"
estat config check
```

設定ファイルの場所は次のコマンドで確認できます。

```bash
estat config path
```

設定ファイルを手動で作成する場合の内容は次のとおりです。

```json
{
  "app_id": "your-application-id"
}
```

手動作成した場合は、自分以外が読み取れないよう権限を制限してください。

```bash
chmod 600 "$(estat config path)"
```

通常の出力やエラーメッセージにアプリケーションIDが含まれることはありません。

## 使い方

### 統計表を検索する

```bash
estat tables search --word "国勢調査 AND 人口"
estat tables search --word "人口" --output json
```

検索条件には調査年月、統計分野、政府統計コード、更新日なども指定できます。

```bash
estat tables search \
  --word "人口" \
  --survey-years 2025 \
  --field 02 \
  --limit 20
```

小地域・地域メッシュを検索する場合は`--kind 2`を指定します。

```bash
estat tables search --word "人口" --kind 2
```

### 統計表のメタ情報を確認する

統計データを絞り込む前に、利用可能な次元とコードを確認します。

```bash
estat tables describe TABLE_ID
estat tables describe TABLE_ID --output json
```

メタ情報には、次のような次元が含まれます。

- `tab`：表章事項
- `cat01`〜`cat15`：分類事項
- `area`：地域事項
- `time`：時間軸事項

### 取得件数を確認する

大量データを取得する前に、条件に一致するセル数だけを確認できます。

```bash
estat data count TABLE_ID --filter area=13000
```

複数の条件も指定できます。

```bash
estat data count TABLE_ID \
  --filter cat01=F1101 \
  --filter area=13000
```

### 統計データを取得する

既定では最大1,000件の1ページだけを取得します。

```bash
estat data get TABLE_ID \
  --filter area=13000 \
  --from time=2020000000 \
  --to time=2025000000 \
  --output json
```

実際の例として、統計表`0000010106`から東京都の労働力人口を取得する場合は
次のように実行できます。

```bash
estat data get 0000010106 \
  --filter cat01=F1101 \
  --filter area=13000 \
  --output table
```

複数ページを取得する場合は、明示的に`--all-pages`を指定します。

```bash
estat data get TABLE_ID \
  --all-pages \
  --page-size 1000 \
  --max-records 10000 \
  --output ndjson
```

`--filter`、`--from`、`--to`、`--level`では、`tab`、`time`、`area`、
`cat01`〜`cat15`を指定できます。

同じ次元の`--filter`を繰り返すと、値はカンマ区切りでまとめられます。

```bash
estat data get TABLE_ID \
  --filter cat01=001 \
  --filter cat01=002
```

これはAPIへ`cdCat01=001,002`として送信されます。

### 実例：東京都の総人口推移を取得する

この例では統計表IDや分類コードを最初から決め打ちせず、検索からデータ取得まで
一連の操作を行います。

まず、社会・人口統計体系（政府統計コード`00200502`）に絞って人口表を検索します。

```bash
estat tables search \
  --word "人口" \
  --stats-code 00200502 \
  --limit 5
```

検索結果には次の統計表が含まれます。長い結果は省略しています。

```text
TABLE ID    STATISTICS          TITLE
0000010101  社会・人口統計体系  Ａ 人口・世帯
...
```

続いて、この統計表が持つ次元とコードを確認します。

```bash
estat tables describe 0000010101 --output json
```

メタ情報から、この例で必要なコードを特定できます。

```text
cat01  A1101       A1101_総人口
area   13000       東京都
time   2000100000  2000年度
...
time   2025100000  2025年度
```

`jq`が利用できる場合、総人口と東京都のコードだけを抽出できます。

```bash
estat tables describe 0000010101 --output json |
  jq '.dimensions[] |
      select(.id == "cat01" or .id == "area") |
      .values[] |
      select(.name | test("総人口|東京都"))'
```

大量取得の前に、条件に一致するセル数を確認します。

```bash
estat data count 0000010101 \
  --filter cat01=A1101 \
  --filter area=13000 \
  --from time=2000100000 \
  --to time=2025100000 \
  --output json
```

この例を検証した時点では25件でした。

```json
{
  "schema_version": "1",
  "kind": "count",
  "table_id": "0000010101",
  "count": 25
}
```

最後に、東京都の総人口推移を取得します。

```bash
estat data get 0000010101 \
  --filter cat01=A1101 \
  --filter area=13000 \
  --from time=2000100000 \
  --to time=2025100000 \
  --page-size 100 \
  --output table
```

実際の出力を一部省略すると、次のようになります。

```text
AREA    TIME      CAT01         VALUE     UNIT
東京都  2000年度  A1101_総人口  12064101  人
東京都  2001年度  A1101_総人口  12165000  人
...     ...       ...           ...       ...
東京都  2023年度  A1101_総人口  14086000  人
東京都  2024年度  A1101_総人口  14178000  人
```

メタ情報には2025年度の時間コードも含まれていましたが、この指標で実際に
取得できた値は2024年度まででした。時間コードが存在していても、すべての
指標にその年度の値があるとは限りません。

同じ結果を正規化CSVとして保存する場合は、出力形式を変更します。

```bash
estat data get 0000010101 \
  --filter cat01=A1101 \
  --filter area=13000 \
  --from time=2000100000 \
  --to time=2025100000 \
  --output csv > tokyo-population.csv
```

### データカタログを検索する

Excel、CSV、PDFなどの公開ファイルや統計データベースを検索できます。

```bash
estat catalog search --word "国勢調査" --type CSV
```

指定できる形式は次のとおりです。

- `XLS`
- `CSV`
- `PDF`
- `XML`
- `XLS_REP`
- `DB`

## Agent Skill

OpenClawなどのAgentSkills対応環境で利用できるSkillを
[`.agents/skills/estat`](.agents/skills/estat)に同梱しています。

このリポジトリをOpenClawのworkspaceとして使用する場合は、自動的に検出されます。
別のOpenClaw workspaceへコピーする場合は、このリポジトリ内で次を実行します。

```bash
openclaw skills install ./.agents/skills/estat --as estat
```

Skillは`estat`バイナリの存在を確認し、未導入の場合はGitHub Releaseと
チェックサムを使った導入方法を案内します。導入後は、統計表の検索、
メタ情報確認、件数確認、上限付きデータ取得の順に処理します。
会話へのe-StatアプリケーションIDの貼り付けは求めません。

## 出力形式

`--output`または`-o`で出力形式を指定します。

| 形式 | 用途 |
|---|---|
| `table` | 人間向けの端末表示 |
| `json` | `schema_version`を含む正規化済みJSON |
| `ndjson` | メタ情報1行とデータレコードを順次出力 |
| `csv` | 正規化された長形式CSV |
| `raw` | e-Statから返された未加工のJSON |

標準出力にはデータだけを出力し、診断メッセージは標準エラーへ出力します。
検索結果が0件の場合も正常終了として扱います。

### 特殊値

e-Statの統計値には、欠測、該当なし、秘匿などを表す文字が含まれる場合があります。
`estat`はこれらをゼロへ置換せず、元の値と状態を保持します。

```json
{
  "value": {
    "raw": "-",
    "number": null,
    "kind": "special",
    "note": "該当数値なし"
  }
}
```

通常の数値は、元の文字列表現と数値の両方を出力します。

```json
{
  "value": {
    "raw": "6187583",
    "number": 6187583,
    "kind": "number"
  }
}
```

## 終了コード

| コード | 意味 |
|---:|---|
| 0 | 成功。該当データなしも含む |
| 2 | CLI引数または入力の誤り |
| 3 | 設定不足または認証エラー |
| 4 | APIによるリクエスト拒否 |
| 5 | ネットワークまたは一時的なサーバー障害 |
| 6 | レスポンスの互換性または解析エラー |

## 安全な既定値

- `--all-pages`を指定しない限り、1ページだけ取得します。
- 既定のページサイズは1,000件です。
- 複数ページ取得は、指定がなければ10,000件で停止します。
- `replaceSpChar=0`を常に指定し、欠測値や秘匿値を保持します。
- アプリケーションIDをURL、ログ、エラーへ出力しません。
- リモートデータセットの登録・更新・削除と一括POST取得は、最初のリリースには含めません。

上限で取得を停止した場合、JSONのページ情報に`truncated: true`と、再開位置を
示す`next`が含まれます。

```json
{
  "page": {
    "total": 100,
    "from": 1,
    "to": 10,
    "next": 11,
    "truncated": true
  }
}
```

## 開発とテスト

通常のテスト、静的解析、race検査は次のコマンドで実行できます。

```bash
go test ./...
go vet ./...
go test -race ./...
```

通常のテストはHTTPモックとfixtureを使用するため、アプリケーションIDや
ネットワーク接続を必要としません。

アプリケーションIDを設定した後、実際のe-Stat APIに対する契約テストを
明示的に実行できます。

```bash
ESTAT_LIVE_TEST=1 go test \
  -run TestLiveAPIContract \
  -v ./internal/estatapi
```

## クレジット

本ツールを利用したサービスを公開する場合は、e-Statが指定する
[クレジット表示](https://www.e-stat.go.jp/api/api-info/credit)を参照してください。

> このサービスは、政府統計総合窓口(e-Stat)のAPI機能を使用していますが、サービスの内容は国によって保証されたものではありません。
