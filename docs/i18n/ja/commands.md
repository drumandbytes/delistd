<!-- description: Delistd のすべてのコマンド、フラグ、config.yaml のキー: 削除リクエストの送信、受信箱の監視、ローカル Web UI の実行。 -->

# コマンドと設定

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## コマンド

`profile`、`add-broker`、`list-brokers` を除くすべてのコマンドは、グローバルの `--profile <id>` を受け付けます。プロファイルが1つの場合は省略でき、複数ある場合は必須です([multi-profile.md](multi-profile.md))。`--config <path>` と `--brokers <path>` もグローバルです。

| コマンド | 内容 |
|---|---|
| `delistd` / `delistd serve [-p 8080] [--listen 127.0.0.1] [--allowed-hosts host1,host2]` | Web UI(バイナリをダブルクリックしたときに実行されるもの)。`--listen` と `--allowed-hosts`(`DELISTD_ALLOWED_HOSTS` でも指定可。`*` はすべてのホストを許可)はコンテナや LAN 向けです([docker.md](docker.md))。UI にはログインがないため、それ以外ではループバックのままにしてください([security.md](security.md)) |
| `init` | 対話式の設定セットアップ |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | 削除リクエストを送信します。`--manual` は一覧を順に表示し、ご自身で1件ずつ送信できるようにします |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | メールを作成し、標準出力またはブローカーごとの `.eml` ファイルに出力します |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | 手動で送信したリクエストを記録します |
| `monitor [--days 7] [--watch] [--reclassify]` | 受信箱の返信をスキャンします。`--reclassify` は保存済みのすべての返信に対して分類器を再実行します。`--watch` はメールが届くたびに動き続けます。接続は30秒、コマンドは60秒、1回のスキャンは5分でタイムアウトします。誰も保証していない送信者からの返信は保存されますが、フラグが付きます([broker-replies.md](broker-replies.md)) |
| `status [--limit 20]` / `pipeline` | 履歴と統計、フォローアップが必要なブローカー |
| `confirm [--url u \| --broker id \| --pending] [--dry-run] [--validate-domain=false]` | ブローカーがメールで送ってきた確認リンクを開きます。リンクは `https` で、ブローカー自身のドメイン上にある必要があり、リダイレクトの各ホップ(最大10回)も同様です。失敗を報告するページはカウントされません。`--pending` は、すでに確認済みの段階を過ぎたブローカーをスキップします |
| `fill [--url u \| --broker id \| --pending] [--submit] [--headless=false] [--wait] [--screenshots dir]` | プロファイルの情報でオプトアウトフォームを Chrome に入力します。`--submit` を付けたときだけ送信し、`--wait` は CAPTCHA で一時停止します(`--headless=false` が必要)。`https` とブローカーのドメインに関する規則は同じです。`--pending` は、すでにフォーム入力済みの段階を過ぎたブローカーをスキップします。`DELISTD_CHROME_URL=http://host:9222` で、実行中の Chrome に接続します([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | データ保護機関または noyb への苦情申立て向けの証拠レポート |
| `complaint [broker-id...] [-o dir] [--lang xx]` | 期限を過ぎた管理者(または指定したもの)ごとに、GDPR 第77条に基づく苦情の文書を1通、監督機関の言語で作成します(24言語。`--lang en` で英語を強制)。テキストファイル、モード 0600。GDPR/英国 GDPR の機関のみ |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | `send` が使うブローカー一覧(`--brokers`、`options.broker_file`、`options.broker_list`)から、プロファイルの国以外だけを扱うブローカーを除いたもの |
| `add-broker` | 独自のブローカーを追加します |
| `mark-bounced <broker-id>... [--note text]` / `cleanup-bounces [--days 30] [--remove]` | メールがバウンスしたときに記録を修正します。バウンスしたアドレスを見つけて削除します(`--remove` なしでは一覧表示のみ)。どの受信サーバーも保証していない(DMARC/DKIM が通っていない)バウンスは、未検証として一覧に出て、自動では削除されません |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | MX とウェブサイトの稼働確認。`--fix` は無効なメールドメインを消去します |
| `validate-brokers [file]` | 構造チェック(ID、名前、地域、メール、URL。問題があると終了コードが 0 以外)。引数なしで組み込みの両方の一覧を確認します |
| `update-brokers [--check] [--force] [--url u]` | 最新の一覧を取得します(条件付き。`~/.delistd/brokers.yaml` に書き込みます)。エントリの20%を超えるメールアドレスが変わった一覧は、`--force` を付けない限り拒否します。`--check` は何も書き込まず、更新がある場合は 1 で終了します |
| `auto [--once] [--every 6h]` | 無人サイクル: すべてのプロファイルで期限の来たものを送信し、受信箱をスキャンします |
| `schedule install\|remove\|status` | launchd または systemd に、6時間ごとに `auto --once` を実行させます |
| `passphrase set\|clear` | 保存されたメールパスワードの追加の保護([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | 名前付きプロファイル |
| `oauth login [--client-id ID] [--email ADDRESS]` | デバイスコードで Outlook.com にサインインし、送信用および受信箱用のアカウントとして保存します([outlook.md](outlook.md))。既存の設定が必要です。`--client-id`、設定の `client_id`、`DELISTD_OAUTH_CLIENT_ID` のいずれかで指定しない限り、Delistd の共有 Microsoft アプリを使います |
| `mcp [--demo] [--headless] [--chrome-path p]`、`mcp approve <id>`、`mcp pending` | 標準入出力上のローカル MCP サーバー(実験的)。エージェントのバッチを承認または一覧表示します([mcp.md](mcp.md)) |
| `guides [-o site/data]` | メンテナー向け: ウェブサイトがガイドページの生成に使うデータを書き出します |

**終了コード。** 0 は成功です。`fill` と `confirm` は、実行中のすべての項目が失敗した場合に 0 以外で終了します(結果が混在する場合は 0)。`update-brokers --check` は更新がある場合に 1 で終了し、`audit-brokers --fail-on-dead` はブローカーが無効な場合に 0 以外で終了し、`validate-brokers` は問題がある場合に 0 以外で終了します。`update-brokers` が拒否された場合(メールの20%超が変更)はエラー終了です。

**1日の上限。** `send`、`auto`、Web の「すべてに送信」は、`options.daily_send_limit` の直近24時間のカウントを共有します。これはメールボックス単位です。同じ SMTP ホストとユーザー名で送信するプロファイルは上限を共有し、アカウント削除のメールもカウントされます。`--ignore-daily-limit` を付けると、その1回の実行ではスキップされます。

**ブローカー一覧。** バイナリに組み込まれています。`send`、`draft`、`mark-sent`、`list-brokers`、`fill`、`confirm`、`monitor`、`export`、`complaint`、`serve` では、優先順位は次のとおりです。`--brokers <path>`、次に `options.broker_file`、次に `options.broker_list: verified`(登録簿から取得した、より小さな一覧 `data/brokers-verified.yaml`)、次に `~/.delistd/brokers.yaml`(`update-brokers` で取得したもの)、最後に組み込みの完全な一覧です。`send --list full|verified` は、1回の実行に限り `options.broker_list` を上書きします。その他のコマンド(`audit-brokers`、`guides`)は常に完全な一覧を使います。`add-broker` と `cleanup-bounces` は、ソースのチェックアウトでは `./data/brokers.yaml`(または `--brokers` のファイル)を編集します。インストール版では、独自のエントリを `~/.delistd/brokers.local.yaml` に書き込み、使用中の一覧の上にマージされます(同じ ID の場合は独自のものが優先)。`update-brokers` が触れることはありません。インストール版の `cleanup-bounces --remove`(および Web UI の「消去」)は、配信エラーになったアドレスのみを `~/.delistd/dead-emails.yaml` に記録します。現在のメールアドレスがそこにあるブローカーは、メールが消去され日付付きのメモが付いた状態で読み込まれ、エントリのそれ以外の部分は一覧の更新に追従し続けます。後の一覧でそのブローカーに新しいアドレスが与えられた場合は、新しいものが使われます。古いバージョンでは、消去したエントリ全体を `brokers.local.yaml` にコピーしていました。一覧の読み込み時に、そうした未編集のコピーは `dead-emails.yaml` のエントリに変換され、編集したものはそのまま残されます。

**選択フラグ。** `--region` と `--category` は、`send`、`draft`、`mark-sent`、`list-brokers`、`audit-brokers` で、繰り返し指定するか、カンマ区切りで指定できます(同じフラグ内の値は OR、フラグ間は AND)。`send` は `--broker` と `--exclude` も受け付けます。`--status eligible`(既定)は、未送信、失敗、または最後の成功から25日以上経過していることを意味します。

**自動化。** `auto --once` は1サイクルを実行します。指定しない場合、`auto` は `--every`(最小1時間)ごとにフォアグラウンドでループし、OS のジョブがインストールされている間は起動を拒否します。`schedule install` は、launchd のエージェント(`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`、出力は設定の隣の `auto.log`)または systemd のユーザータイマー(`delistd-auto.timer`、出力はジャーナル)を書き込み、00:07、06:07、12:07、18:07 に `auto --once --config <abs path>` を実行します。逃した枠は復帰時に実行されます。毎日ではなく6時間ごとなのは、`daily_send_limit` が24時間のスライディングウィンドウだからです。ちょうど24時間後の実行では、上限がまだ使い切られた状態になっています。すべてのモードは設定ディレクトリの `auto.lock` を共有するため、サイクルが重なることはなく、最後の結果は `auto-state.json` に書き込まれます(`schedule status` で表示)。

Web UI の「設定 → 自動化」カードは、ターミナルなしで同じことを行います。OS のジョブのインストールまたは削除、アプリ内スケジューラーのオン(`schedule.enabled`: `serve` を開いている間、6時間ごとに子プロセスとして `auto --once` を実行)、またはサイクルの即時実行です。すべてのプロファイルが対象です。サイクルがロックを保持している間、「すべてに送信」は拒否されます。1日の上限で一時停止し、起動時に再開したジョブは、一時停止後に送信されたブローカーをスキップします。

**Web UI での対応操作。** `export` は「履歴 → 証拠をエクスポート」、`complaint` は「履歴 → 苦情の手紙」(.zip、言語のルールは同じ)、`mark-bounced` は「ブローカー」の送信済みステータスの隣にある「配信エラー?」リンク、`update-brokers` は「設定 → ブローカー一覧」(実行中のサーバーの一覧も再読み込みします)、`add-broker` は「ブローカー → + ブローカーを追加」です。共有一覧のメンテナンス(`audit-brokers`、`validate-brokers`、`cleanup-bounces`、`guides`)とブラウザ自動化(`fill`、`confirm`)は CLI のみです。完全な対応表: [ui-cli-parity.md](ui-cli-parity.md)。

## 設定

`delistd mcp` は、Web UI と設定、ブローカー一覧、プロファイル、履歴を共有します。バッチは、承認した後にのみ開始されます([mcp.md](mcp.md))。実験的な機能であり、安定性の約束の対象外です([stability.md](stability.md))。

ユーザー設定は `~/.delistd/config.yaml` に保存されます(完全なスキーマは `config.example.yaml` を参照。[configuration.md](configuration.md#every-key)にすべてのキーが1つの表にまとまっています)。主なセクション:

- `profiles`: 1人につき1エントリ: `id`(安定、履歴に保存、`delistd init` が作成するものは `default`)+ 名前/住所/メール + 旧い識別情報で索引された記録を見つけるための `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones`(`delistd init` / `delistd profile edit` や、Web のプロファイルフォームで編集でき、1行に1件)。各エントリは、以下の共有ブロックの代わりに、専用アカウントで送信/監視するための独自の `mail.email`/`mail.inbox` を設定できます。[multi-profile.md](multi-profile.md)をご覧ください。`passphrase_protected`(最上位)は `delistd passphrase set` で設定され、メールパスワードがパスフレーズで保護されていることを示します。`country` は ISO 3166-1 alpha-2 コードです(`init` と Web フォームは名前を受け付け、コードを保存します)。1.x の設定(最上位の `profile:` ブロック、自由記述の国、`email.provider`)は初回の読み込み時に移行され、元のものはパスワードを空にして保存されます
- `email`: `from` + `smtp`(`host`、`port`、`username`、`password`)。TLS は既定でオンです。ポート 465 = 暗黙の TLS、それ以外のポート = 必須の STARTTLS。`use_tls: false` は、ユーザー名がない場合(ローカルのリレー)にのみ受け付けられます。ループバックのホスト(Proton Mail Bridge)は、証明書の検証をスキップします。`provider:` は任意です(`smtp` のみ受け付けられます)。セットアップのプリセットは `internal/config/providers.go` にあります
- `options`: `template`(`gdpr`/`ccpa`/`generic`、または独自の `custom_template` の本文を使う `custom`: 組み込みのフィールドを持つ Go テンプレートで、先頭行に任意で `Subject: ...`)、`rate_limit_ms`、`daily_send_limit`、`broker_list`(`full`/`verified`)、`broker_file`(独自の一覧へのパス)、`regions`、`excluded_brokers`、`excluded_categories`(カテゴリ内のすべてのブローカーをスキップ。例: `requires-id`)、`send_mode`(`manual` = Delistd は一切送信しません。`draft` / `send --manual` で作成し、`mark-sent` で記録します。`email:` ブロックは不要)
- `email.smtp` / `inbox` は、Outlook.com 向けの `auth: oauth2` と `client_id` も受け付けます。`delistd oauth login` が書き込みます(リフレッシュトークンは暗号化されて `password` に保持されます)。[outlook.md](outlook.md)をご覧ください
- `inbox`: IMAP の設定(`provider` = `server`/`port` を埋めるプリセット ID、またはそれらを直接設定。993 = TLS、それ以外のポート = STARTTLS)。`monitor`/`pipeline`/Web UI の受信箱スキャン用です。独自の `mail.inbox` の上書きを設定していないすべてのプロファイルで、既定で共有されます([multi-profile.md](multi-profile.md#shared-inbox)をご覧ください)。`monitor` は1回の実行で異なるすべての受信箱をスキャンし、Web UI のスキャン/再スキャンはアクティブなプロファイルの受信箱のみを対象にします
- `pipeline`: `fill` 用のブラウザ自動化の設定
- `schedule`: `enabled: true` にすると、実行中の `delistd serve` が6時間ごとに自動サイクルを実行します(`schedule install` の OS ジョブが設定されていない場合のアプリ内の代替手段で、設定されている間は無視されます)。Web UI の「設定 → 自動化」カードからも設定できます
