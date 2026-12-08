<!-- description: 每一个 Delistd 命令、标志和 config.yaml 键：发送删除请求、监控您的收件箱以及运行本地网页界面。 -->

# 命令与配置

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## 命令

除 `profile`、`add-broker` 和 `list-brokers` 外，每个命令都接受全局参数 `--profile <id>`；只有一个档案时可以省略，有多个档案时则必须指定（[multi-profile.md](multi-profile.md)）。`--config <path>` 和 `--brokers <path>` 同样是全局参数。

| Command | 作用 |
|---|---|
| `delistd` / `delistd serve [-p 8080] [--listen 127.0.0.1] [--allowed-hosts host1,host2]` | 网页界面（双击该二进制文件运行的就是它）。`--listen` 和 `--allowed-hosts`（也可用 `DELISTD_ALLOWED_HOSTS`；`*` 允许任何主机）用于容器和局域网（[docker.md](docker.md)）；该界面没有登录，所以其他情况下请保持在回环地址上（[security.md](security.md)） |
| `init` | 交互式配置设置 |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | 发送删除请求；`--manual` 会逐个列出经纪商，由您自己发送每一封 |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | 生成邮件，输出到标准输出，或每个经纪商生成一个 `.eml` 文件 |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | 记录一封手动发送的请求 |
| `monitor [--days 7] [--watch] [--reclassify]` | 扫描收件箱中的回复；`--reclassify` 会对每一封已保存的回复重新运行分类器；`--watch` 会在新邮件到达时持续运行。连接 30 秒后超时，命令 60 秒后超时，一次扫描 5 分钟后超时。来自无人担保的发件人的回复会被保存但被标记（[broker-replies.md](broker-replies.md)） |
| `status [--limit 20]` / `pipeline` | 历史记录和统计；哪些经纪商需要跟进 |
| `confirm [--url u \| --broker id \| --pending] [--dry-run] [--validate-domain=false]` | 打开经纪商通过邮件发来的确认链接。链接必须是 `https` 且位于经纪商自己的域名上，每一跳重定向也一样（最多 10 跳），报告失败的页面不计入。`--pending` 会跳过已越过已确认阶段的经纪商 |
| `fill [--url u \| --broker id \| --pending] [--submit] [--headless=false] [--wait] [--screenshots dir]` | 根据您的档案在 Chrome 中填写退出表单；只有加 `--submit` 才会提交，`--wait` 会在遇到 CAPTCHA 时暂停（需要 `--headless=false`）。同样遵循 `https` 和经纪商域名规则；`--pending` 会跳过已越过表单已填写阶段的经纪商。`DELISTD_CHROME_URL=http://host:9222` 可连接到已有的 Chrome（[docker.md](docker.md)） |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | 用于向 DPA 或 noyb 投诉的证据报告 |
| `complaint [broker-id...] [-o dir] [--lang xx]` | 为每个超过期限的控制者（或指定的那些）起草一封 GDPR 第 77 条投诉信，使用监管机构的语言（24 种语言；`--lang en` 强制使用英语）。文本文件，权限 0600；仅限 GDPR/英国 GDPR 的监管机构 |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | `send` 将使用的经纪商列表（`--brokers`、`options.broker_file`、`options.broker_list`），不含只处理您档案所属国家以外其他国家的经纪商 |
| `add-broker` | 添加您自己的经纪商 |
| `mark-bounced <broker-id>... [--note text]` / `cleanup-bounces [--days 30] [--remove]` | 邮件被退回时更正记录；查找并清除被退回的地址（不加 `--remove` 则只列出）。没有任何接收服务器担保的退信（没有 DMARC/DKIM 通过）会被列为未验证，且绝不会被清除 |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | MX 和网站可用性检查；`--fix` 会清除失效的邮箱域名 |
| `validate-brokers [file]` | 结构检查（id、名称、地区、邮箱、URL；出现问题时以非零状态退出）；不带参数则同时检查两个内置列表 |
| `update-brokers [--check] [--force] [--url u]` | 获取最新列表（有条件地获取；写入 `~/.delistd/brokers.yaml`）。如果列表中超过 20% 的条目更改了邮箱地址则拒绝，除非加 `--force`；`--check` 不写入任何内容，有可用更新时以 1 退出 |
| `auto [--once] [--every 6h]` | 无人值守周期：为每个档案发送到期的请求，然后扫描收件箱 |
| `schedule install\|remove\|status` | 让 launchd 或 systemd 每 6 小时运行一次 `auto --once` |
| `passphrase set\|clear` | 为已保存的邮箱密码增加一道保护（[README](../README.md#security)） |
| `profile list\|add\|edit\|remove` | 命名档案 |
| `oauth login [--client-id ID] [--email ADDRESS]` | 使用设备代码登录 Outlook.com，并将其存为发送和收件箱账户（[outlook.md](outlook.md)）；需要已有配置。除非 `--client-id`、配置中的 `client_id` 或 `DELISTD_OAUTH_CLIENT_ID` 另有指定，否则使用 Delistd 共享的 Microsoft 应用 |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | 基于标准输入输出的本地 MCP 服务器（实验性）；批准或列出代理的批次（[mcp.md](mcp.md)） |
| `guides [-o site/data]` | 维护者用：写出网站构建指南页面所用的数据 |

**退出码。** 0 表示成功。当一次运行中的每一项都失败时，`fill` 和 `confirm` 以非零退出（结果有成有败则以 0 退出）。`update-brokers --check` 在有可用更新时以 1 退出；`audit-brokers --fail-on-dead` 在有经纪商失效时以非零退出；`validate-brokers` 发现问题时以非零退出。被拒绝的 `update-brokers`（超过 20% 的邮箱已更改）属于错误退出。

**每日上限。** `send`、`auto` 和网页界面的 "Send all" 共用 `options.daily_send_limit` 的一个滚动 24 小时计数。它按邮箱计算：通过同一 SMTP 主机和用户名发送的档案共用它，账户删除邮件也计入。`--ignore-daily-limit` 可在单次运行中跳过它。

**经纪商列表。**它内嵌在二进制文件中。对于 `send`、`draft`、`mark-sent`、`list-brokers`、`fill`、`confirm`、`monitor`、`export`、`complaint` 和 `serve`，优先顺序是：`--brokers <path>`，然后是 `options.broker_file`，然后是 `options.broker_list: verified`（较小的、来自登记处的列表，`data/brokers-verified.yaml`），然后是 `~/.delistd/brokers.yaml`（来自 `update-brokers`），最后是内嵌的完整列表。`send --list full|verified` 可在单次运行中覆盖 `options.broker_list`。其他命令（`audit-brokers`、`guides`）始终使用完整列表。`add-broker` 和 `cleanup-bounces` 会编辑源码检出中的 `./data/brokers.yaml`（或 `--brokers` 指定的文件）；已安装的副本则把您自己的条目写入 `~/.delistd/brokers.local.yaml`，合并到正在使用的任何列表之上（相同 id：以您的为准），且 `update-brokers` 从不改动它。已安装版本的 `cleanup-bounces --remove`（以及网页界面的 Clear）只在 `~/.delistd/dead-emails.yaml` 中记录被退回的地址：当前邮箱在其中的任何经纪商加载时会清空邮箱并附带带日期的备注，条目的其余部分继续跟随列表更新；如果之后的列表给该经纪商提供了新地址，则使用新地址。旧版本会把整条已清除的条目复制到 `brokers.local.yaml`；加载列表时会把这类未经改动的副本转成 `dead-emails.yaml` 条目，并保留您编辑过的内容不动。

**筛选参数。**`--region` 和 `--category` 在 `send`、`draft`、`mark-sent`、`list-brokers` 和 `audit-brokers` 上可重复使用或以逗号分隔（同一参数内的值取“或”，不同参数之间取“且”）；`send` 还接受 `--broker` 和 `--exclude`。`--status eligible`（默认值）表示从未发送、失败，或上次成功发送至少已过 25 天。

**自动化。**`auto --once` 运行一个周期；不带它时，`auto` 会在前台每隔 `--every`（最少 1h）循环运行一次，且在已安装系统任务时拒绝启动。`schedule install` 会写入一个 launchd 代理（`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`，输出在配置旁的 `auto.log` 中）或 systemd 用户定时器（`delistd-auto.timer`，输出在 journal 中），在 00:07、06:07、12:07 和 18:07 运行 `auto --once --config <abs path>`；错过的时间点会在唤醒时补跑。之所以每 6 小时而不是每天一次，是因为 `daily_send_limit` 是滚动的 24 小时窗口：恰好 24 小时后运行，会发现额度仍被用完。所有模式共用配置目录中的 `auto.lock`，因此各周期绝不会重叠，并把最近一次结果写入 `auto-state.json`（由 `schedule status` 显示）。

网页界面的 Settings → Automation 卡片无需终端即可完成同样的事：安装或移除系统任务，开启应用内调度器（`schedule.enabled`：`serve` 开着期间，它每 6 小时以子进程方式运行一次 `auto --once`），或立即运行一个周期。它覆盖所有档案。当某个周期持有锁时，“Send all”会拒绝执行；因每日上限而暂停、并在启动时恢复的任务，会跳过暂停后已发送过的经纪商。

**网页界面中的对应功能。**`export` 对应 History → Export evidence；`complaint` 对应 History → Complaint letters（一个 .zip，语言规则相同）；`mark-bounced` 对应 Brokers 页面中“Sent”状态旁的“bounced?”链接；`update-brokers` 对应 Settings → Broker List（它也会重新加载正在运行的服务器的列表）；`add-broker` 对应 Brokers → + Add broker。共享列表的维护（`audit-brokers`、`validate-brokers`、`cleanup-bounces`、`guides`）和浏览器自动化（`fill`、`confirm`）仍然仅限命令行。完整对照见：[ui-cli-parity.md](ui-cli-parity.md)。

## 配置

`delistd mcp` 与网页界面共用配置、经纪商列表、档案和历史记录；只有在您批准后才会开始处理批次（[mcp.md](mcp.md)）。它是实验性的，不在稳定性承诺范围之内（[stability.md](stability.md)）。

用户配置保存在 `~/.delistd/config.yaml`（完整结构见 `config.example.yaml`；[configuration.md](configuration.md#every-key) 用一张表列出了每个键）。主要部分：

- `profiles`：每人一条：`id`（稳定，存储在历史记录中，`delistd init` 创建的那个为 `default`）+ 姓名/地址/邮箱 + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones`，用于找到以旧身份建立索引的记录（可在 `delistd init` / `delistd profile edit` 以及网页档案表单中编辑，每行一个）。每个条目都可以设置自己的 `mail.email`/`mail.inbox`，通过专用账户发送/监控，而不用下面的共享块；参见 [multi-profile.md](multi-profile.md)。`passphrase_protected`（顶层）由 `delistd passphrase set` 设置，表示邮箱密码受口令保护。`country` 是 ISO 3166-1 alpha-2 代码（`init` 和网页表单接受国家名称并存储代码）。1.x 配置（顶层 `profile:` 块、自由文本的国家、`email.provider`）会在首次加载时迁移，原文件会保存下来，其中的密码已清空
- `email`：`from` + `smtp`（`host`、`port`、`username`、`password`）。TLS 默认开启：端口 465 = 隐式 TLS，其他任何端口 = 强制 STARTTLS；`use_tls: false` 仅在没有 username 时才被接受（本地中继）。回环主机（Proton Mail Bridge）跳过证书验证。`provider:` 是可选的（只接受 `smtp`）。设置预设位于 `internal/config/providers.go`
- `options`：`template`（`gdpr`/`ccpa`/`generic`，或使用 `custom` 以采用您自己的 `custom_template` 文本：带有内置字段的 Go 模板，可选的第一行 `Subject: ...`）、`rate_limit_ms`、`daily_send_limit`、`broker_list`（`full`/`verified`）、`broker_file`（您自己列表的路径）、`regions`、`excluded_brokers`、`excluded_categories`（跳过某个类别中的每个经纪商，例如 `requires-id`）、`send_mode`（`manual` = Delistd 从不发送；用 `draft` / `send --manual` 生成，用 `mark-sent` 记录；不需要 `email:` 块）
- `email.smtp` / `inbox` 对于 Outlook.com 还接受 `auth: oauth2` 和 `client_id`，由 `delistd oauth login` 写入（刷新令牌加密保存在 `password` 中）。参见 [outlook.md](outlook.md)
- `inbox`：IMAP 设置（`provider` = 填充 `server`/`port` 的预设 id，或直接设置它们；993 = TLS，其他端口 = STARTTLS），用于 `monitor`/`pipeline`/网页界面的收件箱扫描。默认由所有未设置自己的 `mail.inbox` 覆盖项的档案共用（参见 [multi-profile.md](multi-profile.md#shared-inbox)）；`monitor` 一次运行就扫描每个不同的收件箱，网页界面的扫描/重新扫描只处理当前档案自己的收件箱
- `pipeline`：`fill` 的浏览器自动化设置
- `schedule`：`enabled: true` 使正在运行的 `delistd serve` 每 6 小时运行一次自动周期（当没有设置 `schedule install` 的系统任务时的应用内后备方案；已设置时则忽略）。也可在网页界面的 Settings → Automation 卡片中设置
