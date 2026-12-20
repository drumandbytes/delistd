<!-- description: 1つの Delistd インストールから、複数の人の削除リクエストを送信・追跡します。履歴はプロファイルごとに完全に分離されます。 -->

# 複数のプロファイル

1つのインストールで、同じ設定、ブローカー一覧、受信トレイを使って、複数の人物(配偶者、家族)の削除リクエストを送信・追跡できます。各プロファイルの履歴、パイプラインのステータス、送信ジョブは分離されて保持されます。ほとんどのインストールでは、`delistd init` が作成するプロファイルだけで足ります。以下の内容は、`delistd profile add` を実行するようになってから関係してきます。

プロファイルが1つのインストールでは、何も変更する必要はありません。`config.Load` は、旧形式(0.11 より前)の最上位の `profile:` ブロックを `id: default` として `profiles:` に移し、元のものを `config.yaml.1x.bak` として保持します。履歴では、`removal_requests`、`broker_responses`、`pending_tasks` に `profile_id TEXT NOT NULL DEFAULT 'default'` 列が追加され、既存のすべての行が埋め戻されます。`TestMigrationBackfillsExistingRowsToDefaultProfile` がそれを検証します。

## 設定

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` は解決済みの一覧です(セットアップ前は空の `default` が1つ)。`PrimaryProfile()` は `default` のエントリ、なければ最初のもので、`init` が編集する対象です。
- `GetProfile(id)` は1つを解決します。プロファイルが1つのときの空の `id` はそのプロファイル、複数あるときの空の `id` は ID を列挙したエラーです(`--profile` が「曖昧な場合は必須」である理由です)。空でない `id` は大文字小文字を区別せず一致させ、一致しなければエラーになります。
- `Validate()` はすべてのプロファイルを検証します(大文字小文字を区別しない一意の ID、必須の名前とメール)。

コードは `internal/config/profiles.go` と `mail.go` にあります。

### プロファイルごとのメールアカウント

既定では、すべてのプロファイルが最上位の `email:`(SMTP)ブロックと `inbox:`(IMAP)ブロックを共有します。プロファイルは代わりに独自の `mail:` ブロックを設定でき、各人のリクエストが1つのアドレスに集中せず、ブローカーごとの送信制限が下がり、返信の帰属も分かりやすくなります([#75](https://github.com/drumandbytes/delistd/issues/75))。

```yaml
profiles:
  - id: spouse
    first_name: ...
    mail:
      email:               # replaces the shared email: block for this profile's sends
        from: spouse@example.org
        smtp: { host: smtp.fastmail.com, port: 465, username: spouse@example.org, password: app-password }
      inbox:               # replaces the shared inbox: block for this profile's replies
        enabled: true
        provider: fastmail # a preset id fills server and port, or set them directly
        email: spouse@example.org
        password: app-password
```

どちらの項目も任意です。プロファイルが独自のアカウントから送信しつつ、既定の受信トレイを共有することも、その逆もできます。送信専用のプロバイダー(Amazon SES)は `email` のみを設定し、返信は共有の受信トレイにフォールバックします。

`EmailForProfile(p)` と `InboxForProfile(p)` は有効なアカウントを返します(上書きがあればそれ、なければ共有ブロック)。すべての送信経路は `EmailForProfile` を通ります。`ConfiguredInboxes()` は、プロファイル全体で有効な異なる受信トレイをアドレスで重複排除して一覧にします。`delistd monitor` はそれぞれをスキャンします(同時実行は `--watch` のときのみ。各受信トレイのスキャンには5分のタイムアウトがあります)。一方、Web UI のスキャン、再スキャン、再分類はアクティブなプロファイルの受信トレイのみが対象なので、すべてを対象にするには `monitor` を実行してください。`delistd profile add|edit` と Web のプロファイルフォーム(`partials/mail-account.html`、`mailform.go`)は、セットアップと同じプリセットで上書きを設定します。

## 履歴のスコープ

ほぼすべての `history.Store` のメソッドは `profileID` を受け取り、それで絞り込みます。1つだけ意図的にグローバルなものが `GetAllBrokerResponses` で、共有された1つの受信トレイに対して動作するためです。

**共有の受信トレイ。** 複数のプロファイルが共有するメールボックスには、それらすべての返信がまとめて届くため、返信は、スキャンを行ったセッションでアクティブなプロファイルではなく、そのブローカーに実際にメールを送ったプロファイルに帰属させます。`Store.ResolveProfileForReply(brokerID, refs)` は、まず返信が引用している `Message-ID` を持つ `removal_requests` の行を探します(`In-Reply-To`、次に `References`。大文字と小文字は区別せず、山括弧は無視)。一致するものがない場合にのみ、`ResolveProfileForBroker` にフォールバックします。これは、全プロファイルにわたるそのブローカーへの最新のリクエストです(それもなければ `default`)。`inbox.RecordReply` は分類した返信を保存する前にメールごとにそれを呼び出します。そのため、同じブローカーに送った2つのプロファイルは、返信が自分のメッセージを引用していれば、それぞれ自分の返信を受け取ります。

**共有の1日の上限。** プロバイダーの送信上限はアカウントに属するため、`options.daily_send_limit` はメールボックス単位でカウントされます。`Config.MailboxProfileIDs` は、同じ SMTP ホストとユーザー名(大文字と小文字は区別しない)で送信するすべてのプロファイルを一覧にし、`send` はそれらすべての直近24時間の送信数を数えます。独自の `mail.email` アカウントを持つプロファイルは、自分だけを数えます。アカウント削除のメールも同じ合計に含まれます。したがって、1つのアカウントを共有するプロファイルは、それぞれではなく1つの上限を共有します。

## CLI

グローバルの `--profile <id>` フラグは `resolveProfile(cfg)` を通り、`send`、`status`、`monitor`、`pipeline`、`fill`、`confirm`、`mark-bounced`、`export`、`draft`、`mark-sent` に適用されます。`profile list|add|edit|remove` はエントリを管理します。既存の設定で `init` を再実行しても、`profile add` で追加したプロファイルは保持され、`default` のエントリは、入力し直した項目と同期されます。

## Web UI

- アクティブなプロファイルは、`SessionStore`(セットアップウィザード専用)ではなく、通常の Cookie `delistd_profile` です。`Server.activeProfile(r)` は、設定済みのプロファイルと照合して検証し、最初のものにフォールバックします。
- `POST /api/profile`(`handleAPISwitchProfile`)は `profile_id` を検証し、Cookie を設定して、同一オリジンの `redirect` の値にリダイレクトします。
- すべてのページのテンプレートデータは `Profiles`、`ActiveProfile`、`CurrentPath` を持つため、各ハンドラーが配線しなくても、ナビゲーションが切り替え機能(自動送信される `<select>`、プロファイルが複数あるときのみ表示)を描画できます。
- 送信ジョブは `ProfileID` を持ち、`JobManager.GetActive(profileID)` と `CreateIfNoActive(total, profileID)` はプロファイル単位なので、「ジョブがすでに有効」という衝突なしに、2つのプロファイルが同時に送信できます。

## プロファイルごとのデータ経路の追加

ユーザー固有のデータに触れる新しい `history.Store` のメソッドや Web または CLI の経路は、既存のものと同様に `profileID` を受け取り、それで絞り込みます。データが共有の受信トレイから来る場合は、アクティブなプロファイルを使うのではなく、`ResolveProfileForBroker` で所有者を解決してください。
