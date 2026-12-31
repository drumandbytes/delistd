<!-- description: Delistd のセマンティックバージョニングが約束すること: メジャーバージョン内で壊れない、設定、CLI、データ、形式の範囲。 -->

# 安定性とバージョニング

Delistd は[セマンティックバージョニング](https://semver.org/)に従います。動作しているセットアップを壊す可能性のある変更には、新しいメジャーバージョンが必要です。新機能はマイナーバージョンで、修正とブローカー一覧の更新はパッチバージョンで提供されます。

このページでは、「動作しているセットアップ」とは何かを定義します。

## 安定: メジャーバージョン内で壊れないもの

- **`config.yaml`**: [configuration.md](configuration.md#every-key)と[commands.md](commands.md#設定)のスキーマにあるすべてのキー(`social.*`、`inbox.account_replies`、`options.no_local_law` を含む)。3.0 で動作する設定は、すべての 3.x で同じように読み込まれ、同じように動作し続けます。新しいキーは任意で、既定では従来の動作になります。`inbox.auth_server_id` はそのような追加キーの 1 つです。古い形式も引き続き読み込まれ、次回の保存時に現在の形に書き換えられます。
  - 1.x の形式は初回の読み込み時に移行されます(元のものは `config.yaml.1x.bak` として保持されます)。0.11 より前の最上位の `profile:` ブロックは `profiles: [{id: default}]` になり、自由記述の `country` は ISO コードになります
  - `email.provider` は読み込まれなくなり、次回の保存時に削除されます
  - `smtp.use_tls` は明示的に設定できます
  - `options.english_copy`(任意のリスト、追加のみ): 指定がないか空の場合は、従来どおり現地語のみの書面になります
  - `pipeline.auto_confirm` などの削除されたキーは無視されます
- **CLI のコマンドとフラグ**(`delistd --help` と `delistd <command> --help` に表示されるもの):
  - 名前、引数、意味は変わりません。
  - 終了コード: 0 は成功、0 以外は失敗を意味します。2つのフラグはこれを意図的に使います。`delistd update --check` は更新がある場合に 1 で終了し、`audit-brokers --fail-on-dead` はブローカーが無効な場合に 0 以外で終了します。 `fill` と `confirm` は、実行中のすべての項目が失敗した場合に 0 以外で終了し、`delistd update` は、エントリの 20% を超えてメールアドレス、`opt_out_url`、ウェブサイトのドメイン、または id が変更された一覧を拒否した場合に 0 以外で終了します(`--force` で適用できます)。
  - 廃止されたフラグは、次のメジャーバージョンまで、非推奨の警告付きで動作し続けます。(`monitor --once` は 1.x で廃止され、2.0 で削除されました。`auto --once` は別の、現在のフラグです。)
- **`history.db`**: アップグレードは、初回の実行時に手動の手順なしで自動的に移行されます。列は追加されるだけで、`broker_responses.reviewed`、`broker_responses.unverified`、`removal_requests.minimal`(それ以前の行では 0)はそのような追加です。アップグレード後に古いバージョンへダウングレードすることはサポートされていません。
- **`brokers.yaml` の形式**(`id`、`name`、`email`、`website`、`opt_out_url`、`region`、`category`、`notes`、および任意の `countries`、`language`、`search_url`): どの 3.x リリースでも、`delistd update` は `main` から現在の一覧を取得するため、形式に追加できるのは任意のフィールドのみです。`id` は `[A-Za-z0-9][A-Za-z0-9._-]*` に一致します(同梱のものは小文字です)。大文字を含む id の下書きとスクリーンショットのファイル名は、小文字にした id に短いハッシュを付けたものになります。ご自身の `options.broker_file` の一覧は引き続き有効です。
- **`delistd export --format json`** のフィールド名: フィールドは追加されることはあっても、名前の変更や削除はされません。証拠レポートを処理するツールは、これらを前提にできます。1.3 では `pipeline_set_by` と、`no_data_held` の返信およびパイプラインの値が追加されました。各リクエストには `minimal`(その書面が `minimal_details` で送信されたかどうか。古い行では false)が含まれます。利用側は、知らない値を無視してください。

## 対象外: どのリリースでも変更される可能性があるもの

- Web UI: ページ、ルート、HTMX のエンドポイント、レイアウト。これはローカルのインターフェースであり、API ではありません。
- 人が読む CLI の出力: 表、絵文字、文言。機械で読み取るものには `export --format json` を使ってください。
- 削除リクエストと苦情申立書の文言とその翻訳、および Web UI の翻訳テキスト。ブローカーの返信から何が有効かを学ぶにつれて改善されます。
- `delistd mcp`(MCP サーバー、そのツール名と引数、`approve`/`pending` サブコマンド)。実験的なもので、ここに昇格するまで安定性の約束の対象外です。
- ブローカー一覧、`data/social.yaml`(アカウント削除チェックリスト)、`data/authorities.yaml`、およびセットアップのメールプロバイダーのプリセットの内容。プリセットは項目を事前入力するだけなので、プリセットが変わっても保存済みの設定が変わることはありません。
- プロジェクトのウェブサイトのページ生成ツールである `guides` などの、非表示のコマンド。
- `internal/` 以下の Go パッケージ。Delistd はプログラムであり、ライブラリではありません。

## Delistd 4.0 で廃止されるもの

以下は 3.x ではまだ動作します。Delistd はそれぞれについて注意を表示しますが、お使いの設定に当てはまる場合に限ります(設定ページでは 1 つ目と 3 つ目も表示されます)。すでに最新の設定であれば、何も表示されません。

- **他のリージョンと併用した `global`**: `options.regions` または `--region` での `[eu, global]` のような指定。現在は `global` があるとリストがすべてのブローカーに一致します。4.0 ではそうならなくなり、`[eu, global]` は `[eu]` と同じ動作になります。`[global]` だけを指定すると、グローバルのブローカーのみが選択されます。EU だけを意図していた場合は `global` を削除してください。グローバルのブローカーはどのリージョン設定でもすでに含まれており、空のリストは引き続きすべてを意味します。
- **1.x の設定ファイルと旧名称の Eraser。** 4.0 では、1.x の `config.yaml` の変換(3.x での読み込みではすでに変換され、`config.yaml.1x.bak` が残ります)、旧キー `eraser/config-secret/v1` で保護されたメールパスワードの読み取り、Eraser の名前でインストールされた OS のスケジュールの検出が行われなくなります。3.x での読み込み時に、そのようなパスワードは現在のキーで自動的に保存し直されます。保存できない場合(読み取り専用またはパスフレーズ保護の設定)は、設定ページまたは `delistd init` でパスワードを入力し直してください。古いスケジュールは `delistd schedule install` で置き換えてください。
- **`~/.eraser` データディレクトリ。** 4.0 は `~/.delistd` のみを参照します。データが `~/.eraser` にあると通知された場合は、`mv ~/.eraser ~/.delistd` を実行してください。
- **古いコマンド名。**`update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`。古い名前は 4.0 で削除されるまで同じ動作をします。スクリプト内の名前を変更してください。`audit-brokers` と `validate-brokers` は廃止されません。`--help` に表示されなくなるだけです。

## Eraser → Delistd への名称変更

プロジェクトは 2.3 で Eraser から Delistd に名称変更されました。古い名前はすべて 2.x の間、動作し続けました。3.0 では、`eraser` コマンド、`ERASER_*` 環境変数、`ghcr.io/drumandbytes/eraser` のイメージタグが削除されました。変更が必要な点は [upgrading-to-3.0.md](upgrading-to-3.0.md)に一覧があります。2つのリダイレクトが残っています。`eraser.drumandbytes.dev` から `delistd.dev`(パスは保持)へのものと、タップが `delistd` に名称変更する `eraser` の Homebrew cask です。

古い Go モジュールのパス `github.com/drumandbytes/eraser/cmd/eraser@latest` は、2.x では機能しませんでした(Go は `/v2` のモジュールサフィックスがない v2 以降のタグを無視します)。古いパスでは、静かに v1.8.0 がインストールされていました。`@main`、Homebrew、Docker、またはリリースのダウンロードを使ってください。Go モジュールのパスにはリダイレクトがありません。

名称がどう変わり、既存のセットアップがどう引き継がれるかは、[upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names)にあります。
