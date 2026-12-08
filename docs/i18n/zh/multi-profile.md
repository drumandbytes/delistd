<!-- description: 在同一个 Delistd 安装中为多个人发送并追踪删除请求，每个档案的历史记录完全独立。 -->

# 多个档案

一个安装可以从同一份配置、经纪商列表和收件箱出发，为不止一个身份（配偶、家人）发送并追踪删除请求，而每个档案的历史记录、流程状态和发送任务都相互独立。大多数安装只需要 `delistd init` 创建的那个档案；一旦运行 `delistd profile add`，下面的内容就都用得上了。

单档案安装无需任何更改。`config.Load` 会把旧版（0.11 之前）顶层的 `profile:` 块移入 `profiles:` 并设为 `id: default`，同时把原文件保存为 `config.yaml.1x.bak`。在历史记录中，`removal_requests`、`broker_responses` 和 `pending_tasks` 增加了一列 `profile_id TEXT NOT NULL DEFAULT 'default'`，为每一条旧记录回填该值；`TestMigrationBackfillsExistingRowsToDefaultProfile` 会检查这一点。

## 配置

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` 是解析后的列表（设置前为一个空的 `default`）；`PrimaryProfile()` 是 `default` 条目，否则是第一个，也是 `init` 所编辑的那个。
- `GetProfile(id)` 解析单个档案：只有一个档案时，空 `id` 即该档案；有多个档案时，空 `id` 会报错并列出各 ID（这就是 `--profile` “有歧义时必填”的原因）；非空 `id` 不区分大小写地匹配，否则报错。
- `Validate()` 检查每个档案（ID 唯一且不区分大小写、姓名和邮箱必填）。

代码位于 `internal/config/profiles.go` 和 `mail.go`。

### 按档案设置邮箱账户

默认情况下，每个档案共用顶层的 `email:`（SMTP）和 `inbox:`（IMAP）块。档案也可以设置自己的 `mail:` 块，这样每个人的请求不会堆积在同一个地址上，既降低了对每个经纪商的发送上限压力，也更容易确定回复属于谁（[#75](https://github.com/drumandbytes/delistd/issues/75)）：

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

两个字段都是可选的：档案可以用自己的账户发送，同时仍共用默认收件箱，反之亦然。仅发送的服务商（Amazon SES）只设置 `email`，因此它们的回复会回退到共享收件箱。

`EmailForProfile(p)` 和 `InboxForProfile(p)` 返回实际生效的账户（有覆盖项则用覆盖项，否则用共享块）；每条发送路径都经过 `EmailForProfile`。`ConfiguredInboxes()` 列出各档案中每一个不同的已启用收件箱，按地址去重：`delistd monitor` 逐个扫描（仅在 `--watch` 下并发；每个收件箱受 5 分钟扫描超时限制），而网页界面的扫描、重新扫描和重新分类只涵盖当前档案的收件箱，因此要对所有收件箱执行，请运行 `monitor`。`delistd profile add|edit` 和网页档案表单（`partials/mail-account.html`、`mailform.go`）使用与设置时相同的预设来设置覆盖项。

## 历史记录的范围划分

几乎每个 `history.Store` 方法都接受 `profileID` 并据此筛选。有一个是刻意设为全局的，即 `GetAllBrokerResponses`，因为它作用于那个唯一的共享收件箱。

**共享收件箱。**由多个档案共用的邮箱会把它们所有的回复放在一起，因此回复会归属于真正给该经纪商发过邮件的档案，而不是执行扫描的会话中当前活动的档案。`Store.ResolveProfileForReply(brokerID, refs)` 首先查找其 `Message-ID` 被回复引用的那条 `removal_requests` 记录（`In-Reply-To`，然后是 `References`，不区分大小写，忽略尖括号）。只有都不匹配时，才回退到 `ResolveProfileForBroker`，即在所有档案中对该经纪商最近的一次请求（然后是 `default`）。`inbox.RecordReply` 在存储分类后的回复前，会针对每封邮件调用它。因此给同一经纪商写过信的两个档案，在回复引用各自的邮件时，各自收到自己的回复。

**共享每日上限。** 服务商的发送上限属于账户，所以 `options.daily_send_limit` 按邮箱计数：`Config.MailboxProfileIDs` 列出通过同一 SMTP 主机和用户名发送的每个档案（不区分大小写），`send` 会统计所有这些档案过去 24 小时的发送量。拥有自己 `mail.email` 账户的档案只统计自己。账户删除邮件计入同一总数。因此共用一个账户的档案共用一个上限，而不是各有一个。

## 命令行

全局 `--profile <id>` 标志经过 `resolveProfile(cfg)`，适用于 `send`、`status`、`monitor`、`pipeline`、`fill`、`confirm`、`mark-bounced`、`export`、`draft` 和 `mark-sent`。`profile list|add|edit|remove` 管理这些条目。对已有配置重新运行 `init`，会保留用 `profile add` 添加的档案，并使 `default` 条目与您刚刚重新输入的字段保持同步。

## 网页界面

- 当前档案是一个普通的 cookie，`delistd_profile`，而不是 `SessionStore`，后者仅用于设置向导。`Server.activeProfile(r)` 会根据已配置的档案对其进行校验，无效时回退到第一个档案。
- `POST /api/profile`（`handleAPISwitchProfile`）校验 `profile_id`，设置 cookie，并重定向到同源的 `redirect` 值。
- 每个页面的模板数据都带有 `Profiles`、`ActiveProfile` 和 `CurrentPath`，因此导航栏无需每个处理程序额外接线就能渲染档案切换器（一个自动提交的 `<select>`，仅在档案多于一个时显示）。
- 发送任务带有 `ProfileID`，`JobManager.GetActive(profileID)` 和 `CreateIfNoActive(total, profileID)` 按档案划分范围，因此两个档案可以同时发送，不会出现“任务已在进行”的冲突。

## 添加按档案划分的数据路径

新增的 `history.Store` 方法，或接触用户专属数据的网页或命令行路径，都要像现有的那些一样接受 `profileID` 并据此筛选。如果数据来自共享收件箱，请用 `ResolveProfileForBroker` 解析所有者，而不是使用当前活动的档案。
