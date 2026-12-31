<!-- description: 每一个 Delistd 命令、参数和 config.yaml 键：发送删除请求、监控您的收件箱以及运行本地网页界面。 -->

# 命令与配置

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## 命令

除 `profile`、`config` 和 `brokers add` 外，每个命令都接受全局参数 `--profile <id>`；只有一个档案时可以省略，有多个档案时则必须指定（[multi-profile.md](multi-profile.md)）；`brokers list` 是后半句的例外，在没有指定单一档案时它只是不隐藏任何内容。`--config <path>` 和 `--brokers <path>` 同样是全局参数。

| 命令 | 作用 |
|---|---|
| `delistd` / `delistd serve [-p 8080] [--listen 127.0.0.1] [--allowed-hosts host1,host2]` | 网页界面（双击该二进制文件运行的就是它）。`--listen` 和 `--allowed-hosts`（也可用 `DELISTD_ALLOWED_HOSTS`；`*` 允许任何主机）用于容器和局域网（[docker.md](docker.md)）；该界面没有登录，所以其他情况下请保持在回环地址上（[security.md](security.md)） |
| `init` | 交互式配置设置 |
| `config list\|get <key>\|set <key> <value>`, `config add\|rm <list-key> <value>`, `config secret <key>` | 无需编辑 `config.yaml` 即可读取和修改设置（`options.*`、`inbox.*`、`pipeline.*`、`schedule.*`、`social.*`、`email.*`）。列表以逗号分隔，空值表示清除该设置，`add`/`rm` 修改列表中的某一项，未知的键会被拒绝。`config secret email.smtp.password`（或 `inbox.password`）从隐藏提示或标准输入的一行读取密码，绝不从参数读取。OAuth 登录和档案仍使用 `oauth` 和 `profile` |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | 发送删除请求；`--manual` 会逐个列出经纪商，由您自己发送每一封 |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | 生成邮件，输出到标准输出，或每个经纪商生成一个 `.eml` 文件 |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | 记录一封手动发送的请求 |
| `monitor [--days 7] [--watch] [--reclassify] [--unmatched] [--attach <message-id> --broker <id>]` | 扫描收件箱中的回复；`--reclassify` 会对每一封已保存的回复重新运行分类器；`--watch` 会在新邮件到达时持续运行；`--unmatched` 列出看起来像回复但没有匹配任何经纪商的近期邮件（例如隐私平台的客服系统），`--attach` 把其中一封归到您指定的经纪商名下。建立连接（TLS 和问候）30 秒后超时，每条命令 60 秒后超时，一个 FETCH 批次和一次扫描 5 分钟后超时。来自无人担保的发件人的回复会被保存并留待复核，不会改变任何状态（[broker-replies.md](broker-replies.md)） |
| `pipeline` / `pipeline requests [--limit 20]` | 历史记录和统计；哪些经纪商需要跟进 |
| `pipeline replies [--needs-review] [--type t] [--search s] [--limit 50]` | 列出已保存的经纪商回复（网页界面的 pipeline 页面），并给出 `pipeline review` 所需的 id |
| `pipeline reply-adid <reply-id> [--label phone] [--send] [--reset]` | 答复索要移动广告 ID（MAID/IDFA/AAID）的经纪商：显示该回复，加 `--send` 则在您确认后发送。只发往该经纪商自己的地址，每个 ID 只发一次；`pipeline replies` 会标出提出此要求的回复 |
| `pipeline review <reply-id> [--type t]` | 接受一封留待复核的回复，或由您自己决定其类型（success、no_data_held、pending、form_required、confirmation_required、rejected）。该类型以完全置信度保存，经纪商的请求随之进入对应阶段 |
| `pipeline tasks [--all]` | 需要您处理的事项：待填写的表单、确认链接、任务、待复核的回复（“需要处理”页面） |
| `pipeline task <id> complete\|skip`, `pipeline form <broker-id> complete\|skip` | 处理您已手动完成的任务或表单。`form complete` 把经纪商移到已确认，`skip` 移到已拒绝 |
| `history delete-failed`, `history clear [--what requests,accounts,listing_checks] [--yes]` | 网页界面的“危险区域”：删除失败的发送记录，或删除全部发送历史和/或账户清单的标记。除非加 `--yes`，否则会先询问。绝不会改动经纪商列表、配置或已分类的回复 |
| `test-email [--to addr]` | 通过档案的 SMTP 账户发送一封测试邮件（设置向导的最后一步） |
| `confirm [--url u \| --broker id \| --pending] [--dry-run] [--validate-domain=false]` | 打开经纪商通过邮件发来的确认链接。链接必须是 `https` 且位于经纪商自己的域名上，每一跳重定向也一样（最多 10 跳），报告失败的页面不计入。`--pending` 会跳过已越过已确认阶段的经纪商 |
| `fill [--url u \| --broker id \| --pending] [--submit] [--headless=false] [--wait] [--screenshots dir]` | 根据您的档案在 Chrome 中填写退出表单；只有加 `--submit` 才会提交，`--wait` 会在遇到 CAPTCHA 时暂停（需要 `--headless=false`）。同样遵循 `https` 和经纪商域名规则；`--pending` 会跳过已越过表单已填写阶段的经纪商。`DELISTD_CHROME_URL=http://host:9222` 可连接到已有的 Chrome（[docker.md](docker.md)） |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | 用于向 DPA 或 noyb 投诉的证据报告。期限规则见下文 |
| `complaint [broker-id...] [-o dir] [--lang xx]` | 为每个超过期限的控制者（或指定的那些）起草一封 GDPR 第 77 条投诉信，使用监管机构的语言（24 种语言；`--lang en` 强制使用英语）。文本文件，权限 0600；GDPR/UK GDPR 的监管机构，以及对以本地法律信函发出的请求，BR/MX/AR/ZA 的监管机构。对于没有邮寄地址就拒收投诉的监管机构（`data/authorities.yaml` 中的 `needs_address`），若档案没有街道地址则会发出警告；网页下载随后会附带一个 `READ-ME-FIRST.txt` |
| `brokers list [--region] [--category] [--search text] [--missing-email] [--all-countries]` | `send` 将使用的经纪商列表（`--brokers`、`options.broker_file`、`options.broker_list`），不含只处理您档案所属国家以外其他国家的经纪商 |
| `brokers add` | 添加您自己的经纪商。会逐项询问，脚本中可使用 `--name`、`--email`、`--website`、`--opt-out-url`、`--region` 和 `--category` |
| `bounces mark <broker-id>... [--note text]` / `bounces clear [--days 30] [--remove] [--include-unverified]` | 邮件被退回时更正记录；查找并清除被退回的地址（不加 `--remove` 则只列出）。当接收服务器为退信担保（DMARC/DKIM 通过），或退信引用了 Delistd 发出的 `Message-ID` 时，该退信视为已验证；其他退信会被列为未验证，除非加 `--include-unverified`，否则不会被清除（网页界面会列出它们，只清除您勾选的地址） |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | MX 和网站可用性检查；`--fix` 会清除失效的邮箱域名 |
| `validate-brokers [file]` | 结构检查（id、名称、地区、邮箱、URL；出现问题时以非零状态退出）；不带参数则同时检查两个内置列表 |
| `update [--check] [--force] [--url u]` | 获取最新列表（有条件地获取；写入 `~/.delistd/data-release.json`）。如果列表中超过 20% 的条目更改了邮箱、`opt_out_url` 或网站域名（`fill`/`confirm` 的允许列表），并把每个新增或移除的 id 也计算在内，则拒绝，除非加 `--force`；合法更新若新增了超过 20% 的经纪商，同样需要 `--force`。`--check` 不写入任何内容，有可用更新时以 1 退出。`delistd update` 只安装经过签名的列表版本；使用 `--url` 时，也接受您自选的未签名 `brokers.yaml`。 |
| `auto [--once] [--every 6h]` | 无人值守周期：为每个档案发送到期的请求，然后扫描收件箱。`--every` 默认取 `schedule.interval_hours` |
| `schedule install\|remove\|status` | 让 launchd 或 systemd 每 `schedule.interval_hours` 小时运行一次 `auto --once`（默认 6；可选 1、2、3、4、6、8、12 或 24） |
| `passphrase set\|clear` | 为已保存的邮箱密码增加一道保护（[README](../README.md#security)） |
| `profile list\|add\|edit\|remove` | 命名档案。`profile add` 和 `profile edit <id>` 会逐个问题询问，也可以为每个字段使用一个参数（`--first-name`、`--last-name`、`--email`、`--address`、`--city`、`--state`、`--zip`、`--country`、`--phone`、`--date-of-birth`、`--other-names`、`--other-emails`、`--previous-addresses`（以分号分隔）、`--other-phones`），只改动这些字段而无需提示；`add` 还需要 `--id`。档案自己的邮箱账户也有对应参数：`--mail-provider`、`--mail-address`、`--mail-username`、`--smtp-host`、`--smtp-port`、`--imap-host`、`--imap-port`、`--mail-password-stdin`（标准输入的一行），以及用于恢复使用共享账户的 `--mail-remove` |
| `oauth login [--client-id ID] [--email ADDRESS]` | 使用设备代码登录 Outlook.com，并将其存为发送和收件箱账户（[outlook.md](outlook.md)）；需要已有配置。除非 `--client-id`、配置中的 `client_id` 或 `DELISTD_OAUTH_CLIENT_ID` 另有指定，否则使用 Delistd 共享的 Microsoft 应用 |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | 基于标准输入输出的本地 MCP 服务器；批准或列出代理的批次（[mcp.md](mcp.md)） |
| `listed [--format text\|json]` | “是否仍被列出？”检查：此档案已联系过的人员搜索和背景调查经纪商，每个都附有一个在您自己的浏览器中打开的链接（已知 `search_url` 时为填入您姓名的经纪商姓名搜索页，否则为其网站）。Delistd 不会向经纪商发出任何请求。链接包含您的姓名，因此会留在终端历史中，而搜索会让经纪商知道您查看过。除非发生错误，否则退出码为 0 |
| `listed mark <broker> --listed\|--not-found\|--unsure [--note text]` | 记录您看到的结果，针对此档案已联系过的经纪商（ID 未知或从未联系过、未给出结果或给出两个结果时报错）。日志只追加，保存在 `history.db` 中，并在 `export --format json` 中显示为 `listing_checks`。`--listed` 会标记该经纪商，并把再次发送前的等待缩短为 31 天（流水线状态仍是经纪商的回复，在运行 `send` 之前不会发送任何内容） |
| `social [platform] [--all] [--category] [--country] [--mine] [--mark have\|deleted\|clear] [--email] [--login] [--send] [--sent]` | 账户删除清单：告诉您在哪里自行删除账户或要求删除您的数据，因为各平台不接受删除请求邮件。不带参数时显示各类别及每类包含的服务数量；`--all` 或 `--category` 列出它们。`--country`（或摘要和网页中档案所属的国家）会把可能适用于您的服务排在前面，把与其他国家相关的服务排在后面并标出国家；不会隐藏任何内容。给出平台 id 或名称则按顺序显示其步骤，名称的一部分则用于搜索。`--mark` 记录您在那里有账户或已删除账户，`--mine` 列出您标记过的内容；两者都按档案保存（存放在 `history.db`，绝不写入 `config.yaml`），有多个档案时需要 `--profile`。对于少数接受以电子邮件提出删除请求的服务，`--email` 会为您标记过的账户打印一份草稿（`--login` 保存创建账户时使用的邮箱或用户名）；`--send` 在您确认后发送（如果邮件发出后无法保存历史记录，它会发出警告并以 0 退出：请勿再次发送），`--sent` 记录您自己发送的一封。它需要 `social.email: true`，自动化流程绝不会发送这类邮件（[account-checklist.md](account-checklist.md)）。缺少某项服务或国家？[提交 social service issue](https://github.com/drumandbytes/delistd/issues/new?template=social_service.yml) |
| `guides [-o site/data]` | 维护者用：写出网站构建指南页面所用的数据 |

**退出码。** 0 表示成功。当一次运行中的每一项都失败时，`fill` 和 `confirm` 以非零退出（结果有成有败则以 0 退出）。`update --check` 在有可用更新时以 1 退出；`audit-brokers --fail-on-dead` 在有经纪商失效时以非零退出；`validate-brokers` 发现问题时以非零退出。被拒绝的 `update`（超过 20% 的条目已更改）属于错误退出，写入 `brokers.stamp` 失败同样如此。如果下载的列表比此版本内嵌的列表更旧，则会被忽略，并在 stderr 输出一行提示；请运行 `update` 重新获取。

**每日上限。** `send`、`auto` 和网页界面的 “发送给全部” 共用 `options.daily_send_limit` 的一个滚动 24 小时计数。它按邮箱计算：通过同一 SMTP 账户发送的每个档案共用它，账户删除邮件，以及已发出但无法记录的发送（[code-patterns.md](code-patterns.md#history-store) 中的日志）也计入。`--ignore-daily-limit` 可在单次运行中跳过它。

**证据期限。** 在 `export` 中，经纪商的答复期限从其最后一次实质性回复之后的第一次发送起算（若没有回复，则从第一次发送起算）。等待期后的自动重发是重复该请求，不会重新计时，跟进函（`options.followup`）也一样，它标注的是原始请求的日期并引用其法律。如果某次回复之后又有强制重发，该次重发会开始自己的计时，直到期限过去之前不会把该经纪商标记为逾期。`gdpr` 的一个月在较短的月份会截到月底（1 月 31 日变为 2 月 28 日或 29 日）。本地化请求的重建信函以其发送日期呈现。

**本地法律信函。** 当 `options.template: gdpr`（默认值）时，所在国家为英国、巴西、墨西哥、阿根廷、南非、日本、韩国、土耳其、俄罗斯、中国大陆、台湾、香港、澳大利亚、马来西亚、印度尼西亚、越南、沙特阿拉伯、阿拉伯联合酋长国、埃及或新加坡的档案，会改为发送依其本国法律撰写的信函：`ukgdpr`（UK GDPR 和《2018 年数据保护法》，英语）、`lgpd`（LGPD，巴西葡萄牙语）、`lfpdppp`（墨西哥 LFPDPPP，西班牙语）、`lpdp`（阿根廷 Ley 25.326，西班牙语）、`popia`（POPIA，英语）、`appi`（日本 APPI，日语）、`pipa`（韩国 PIPA，韩语）、`kvkk`（土耳其 KVKK，土耳其语）、`fz152`（俄罗斯 152-FZ，俄语）、`pipl`（中国大陆 PIPL，简体中文）、`pdpatw`（台湾 PDPA，繁体中文）、`pdpams`（马来西亚 PDPA 2010，马来语；这是撤回同意，因为该法没有删除权）、`pdpasg`（新加坡 PDPA 2012，英语；同样是撤回同意）、`pdpohk`（香港 PDPO，英语；这不是删除要求，因为该条例没有一般性的删除权：拒绝直接促销、要求删除不再需要的数据，以及查阅数据请求）、`privacyau`（澳大利亚 Privacy Act 1988，英语；这不是删除要求，因为该法没有一般性的删除权：拒绝直接促销、要求删除不再需要的数据，以及查阅数据请求）、`uupdp`（印度尼西亚 UU PDP，印尼语）、`pdplvn`（越南第 91/2025/QH15 号法律，越南语）、`pdplsa`（沙特阿拉伯 PDPL，阿拉伯语）、`pdplae`（阿联酋第 45/2021 号联邦法令，阿拉伯语）、`pdpleg`（埃及第 151/2020 号法律，阿拉伯语）。除英国信函外，每封本地法律信函都以“在法律适用的范围内”要求删除，并说明该权利在哪些方面比 GDPR 第 17 条更窄；英国信函则是依据UK GDPR 提出的完整第 17 条请求。`no_local_law: true`（设置 → “使用我所在国家/地区法律的信函”）会保留 GDPR 信函；明确指定的 `ccpa`、`generic`、`custom` 或某个本地法律名称绝不会被替换。出现这种情况时，`send` 和 `draft` 会打印提示，网页界面会显示横幅，直到被关闭。`complaint` 根据每个请求所用的模板选择监管机构（ANPD、SABG、AAIP、Information Regulator、PPC、PIPC、KVKK Board、Roskomnadzor、CAC、马来西亚 JPDP、越南公安部、阿联酋 Data Office、SDAIA、OAIC、埃及 PDPC；台湾、印度尼西亚、香港和新加坡目前没有投诉信）。这些信函未经当地律师审阅。

**经纪商列表。**它内嵌在二进制文件中。对于 `send`、`draft`、`mark-sent`、`brokers list`、`fill`、`confirm`、`monitor`、`export`、`complaint` 和 `serve`，优先顺序是：`--brokers <path>`，然后是 `options.broker_file`，然后是 `options.broker_list: verified`（较小的、来自登记处的列表，`data/brokers-verified.yaml`），然后是 `~/.delistd/brokers.yaml`（来自 `update --url`）、`~/.delistd/data-release.json`（来自 `update`），最后是内嵌的完整列表。`send --list full|verified` 可在单次运行中覆盖 `options.broker_list`。其他命令（`audit-brokers`、`guides`）始终使用完整列表。`brokers add` 和 `bounces clear` 会编辑源码检出中的 `./data/brokers.yaml`（或 `--brokers` 指定的文件）；已安装的副本则把您自己的条目写入 `~/.delistd/brokers.local.yaml`，合并到正在使用的任何列表之上（相同 id：以您的为准），且 `update` 从不改动它。已安装版本的 `bounces clear --remove`（以及网页界面的“清除”）只在 `~/.delistd/dead-emails.yaml` 中记录被退回的地址：当前邮箱在其中的任何经纪商加载时会清空邮箱并附带带日期的备注，条目的其余部分继续跟随列表更新；如果之后的列表给该经纪商提供了新地址，则使用新地址。旧版本会把整条已清除的条目复制到 `brokers.local.yaml`；加载列表时会把这类未经改动的副本转成 `dead-emails.yaml` 条目，并保留您编辑过的内容不动。

**筛选参数。**`--region` 和 `--category` 在 `send`、`draft`、`mark-sent`、`brokers list` 和 `audit-brokers` 上可重复使用或以逗号分隔（同一参数内的值取“或”，不同参数之间取“且”）；`send` 还接受 `--broker` 和 `--exclude`。`--status eligible`（默认值）表示从未发送、失败，或上次成功发送已足够久：未回复（或被拒绝）的经纪商 31 天，已确认删除或不持有数据的经纪商 180 天（`options.resend_after_days`），退信之后 25 天。`--resend`、`--broker` 和 `--status all` 会跳过等待。

**自动化。**`auto --once` 运行一个周期；不带它时，`auto` 会在前台每隔 `--every`（最少 1h）循环运行一次，且在已安装系统定时任务时拒绝启动。`schedule install` 会写入一个 launchd 代理（`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`，输出在配置旁的 `auto.log` 中）或 systemd 用户定时器（`delistd-auto.timer`，输出在 journal 中），从 00:07 起每隔 `schedule.interval_hours` 小时运行 `auto --once --config <abs path>`（默认 6 小时时为 00:07、06:07、12:07 和 18:07）；错过的时间点会在唤醒时补跑。它不是每天一次，是因为 `daily_send_limit` 是滚动的 24 小时窗口：恰好 24 小时后运行，会发现额度仍被用完。所有模式共用配置目录中的 `auto.lock`，因此各周期绝不会重叠，并把最近一次结果写入 `auto-state.json`（由 `schedule status` 显示）。

网页界面的 设置 → 自动化卡片无需终端即可完成同样的事：安装或移除系统定时任务，开启应用内调度器（`schedule.enabled`：`serve` 开着期间，它每隔 `schedule.interval_hours` 小时以子进程方式运行一次 `auto --once`），或立即运行一个周期。它覆盖所有档案。当某个周期持有锁时，“发送给全部”会拒绝执行；因每日上限而暂停、并在启动时恢复的任务，会跳过暂停后已发送过的经纪商。

**网页界面中的对应功能。**`config` 对应设置页面：请求选项（包括 dry run、您自己的经纪商列表和排除的经纪商）、浏览器自动化、收件箱监控（文件夹、归档文件夹、关闭）、自动化，以及通过“编辑邮箱设置”设置的发送账户及其 TLS 开关（仅在没有登录的本地中继时才关闭）。`export` 对应 历史记录 → 导出证据；`complaint` 对应 历史记录 → 投诉信（一个 .zip，语言规则相同）；`bounces mark` 对应 经纪商 页面中“已发送”状态旁的“被退回？”链接；`update` 对应 设置 → 经纪商列表（它也会重新加载正在运行的服务器的列表）；`brokers add` 对应 经纪商 → + 添加经纪商。`confirm` 对应回复上的 流程 → “替我打开”，或用 “打开等待中的确认链接” 一次打开全部；`bounces clear` 对应 流程 → 检查退信。列表维护（`audit-brokers`、`validate-brokers`、`guides`）和 Chrome 自动化（`fill`）仍然仅限命令行。完整对照见：[ui-cli-parity.md](ui-cli-parity.md)。

## 配置

`delistd mcp` 与网页界面共用配置、经纪商列表、档案和历史记录；只有在您批准后才会开始处理批次（[mcp.md](mcp.md)）。

用户配置保存在 `~/.delistd/config.yaml`（完整结构见 `config.example.yaml`；[configuration.md](configuration.md#every-key) 用一张表列出了每个键）。主要部分：

- `profiles`：每人一条：`id`（稳定，存储在历史记录中，`delistd init` 创建的那个为 `default`）+ 姓名/地址/邮箱 + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones`，用于找到以旧身份建立索引的记录（可在 `delistd init` / `delistd profile edit` 以及网页档案表单中编辑，每行一个）。`advertising_ids`（`[{label, id}]`，每台设备一个；`profile edit` 和网页编辑表单接受 `label=id`）是移动广告 ID，仅用于答复索要它的经纪商（`pipeline reply-adid`）：没有任何请求模板、表单自动填写、导出或 MCP 工具会读取它们。每个条目都可以设置自己的 `mail.email`/`mail.inbox`，通过专用账户发送/监控，而不用下面的共享块；参见 [multi-profile.md](multi-profile.md)。`passphrase_protected`（顶层）由 `delistd passphrase set` 设置，表示邮箱密码受口令保护。`country` 是 ISO 3166-1 alpha-2 代码（`init` 和网页表单接受国家名称并存储代码）
- `email`：`from` + `smtp`（`host`、`port`、`username`、`password`）。TLS 默认开启：端口 465 = 隐式 TLS，其他任何端口 = 强制 STARTTLS；`use_tls: false` 仅在没有 username 时才被接受（本地中继）。回环主机（Proton Mail Bridge）跳过证书验证。`provider:` 是可选的（只接受 `smtp`）。设置预设位于 `internal/config/providers.go`
- `options`：`template`（`gdpr`/`ccpa`/`cpa`/`generic`，本地法律信函 `ukgdpr`/`lgpd`/`lfpdppp`/`lpdp`/`popia`/`appi`/`pipa`/`kvkk`/`fz152`/`pipl`/`pdpatw`/`pdpams`/`uupdp`/`pdplvn`/`pdplsa`/`pdplae`/`pdpleg`/`pdpasg`/`pdpohk`/`privacyau`，或使用 `custom` 以采用您自己的 `custom_template` 文本：带有内置字段的 Go 模板，可选的第一行 `Subject: ...`）、`no_local_law`（见上文）、`english_copy`（`removal`、`followup`、`complaint` 的列表：哪些翻译后的信函同时附带英文文本；默认关闭；`delistd config set options.english_copy removal,complaint`，或用 `none` 关闭）、`minimal_details`（信函只包含姓名、邮箱和国家；每个请求都会记录是否以精简方式发出（`removal_requests.minimal`），`export` 和网页证据报告无论当前设置如何都会据此重建该信函；较早的请求按完整处理；`complaint` 信函遵循当前设置）、`followup`（`true` 时，对于其最后一次 `gdpr`/`ukgdpr` 请求的法定期限已过却从未答复的经纪商，发送一封简短的跟进函，而不是重复请求；默认关闭；参见 [templates.md](templates.md)）、`notices_seen`（已关闭的一次性提示；网页界面写入它）、`rate_limit_ms`、`daily_send_limit`、`resend_after_days`（对已确认或不持有数据的经纪商重新检查前的天数；0 = 180）、`broker_list`（`full`/`verified`）、`broker_file`（您自己列表的路径）、`regions`、`excluded_brokers`、`excluded_categories`（跳过某个类别中的每个经纪商，例如 `requires-id`）、`send_mode`（`manual` = Delistd 从不发送；用 `draft` / `send --manual` 生成，用 `mark-sent` 记录；不需要 `email:` 块）、`update_notice`（每天最多向 GitHub 查询一次是否有更新的列表并显示通知；不安装任何内容；默认关闭）
- `inbox.auth_server_id`（可选，追加项）：您的收件服务器写入 `Authentication-Results` 的 authserv-id，用于 Delistd 不认识的主机。只有当 authserv-id 与收件主机自己的域名、已知服务商（Gmail、Yahoo、iCloud）的域名或此键一致时，才会采信 `Authentication-Results`；否则发件人可能伪造了它，该回复按未验证处理。如果您的主机写入了 Delistd 不认识的 id，请设置它；不设置的话，此类收件箱（Fastmail、Proton Bridge、AOL 等）上的回复会被留待复核（完全不添加结果头的主机也一样，此键对它无能为力）。Outlook.com 和 Exchange Online 的结果不带 authserv-id，在 outlook/office365 主机上被信任
- `email.smtp` / `inbox` 对于 Outlook.com 还接受 `auth: oauth2` 和 `client_id`，由 `delistd oauth login` 写入（刷新令牌加密保存在 `password` 中）。参见 [outlook.md](outlook.md)
- `inbox`：IMAP 设置（`provider` = 填充 `server`/`port` 的预设 id，或直接设置它们；993 = TLS，其他端口 = STARTTLS），用于 `monitor`/`pipeline`/网页界面的收件箱扫描。默认由所有未设置自己的 `mail.inbox` 覆盖项的档案共用（参见 [multi-profile.md](multi-profile.md#shared-inbox)）；`monitor` 一次运行就扫描每个不同的收件箱，网页界面的扫描/重新扫描只处理当前档案自己的收件箱
- `pipeline`：`fill` 的浏览器自动化设置
- `schedule`：`interval_hours`（1、2、3、4、6、8、12 或 24；默认 6）设定所有模式下周期之间的间隔，网页的自动化卡片有对应的下拉选择；`enabled: true` 使正在运行的 `delistd serve` 按该间隔运行自动周期（当没有设置 `schedule install` 的系统定时任务时的应用内后备方案；已设置时则忽略）。也可在网页界面的 设置 → 自动化卡片中设置
- `social`：账户删除清单的设置。`categories: [social, messaging]` 把 `delistd social` 和网页清单的默认视图限制在这些类别（留空 = 全部；搜索、`--all` 和 `--category` 忽略它）。`enabled: false` 在两处都关闭清单：网页界面的“账户”标签消失，`delistd social` 打印一行提示（未设置 = 尚未询问，视为开启）。`email: true` 允许为少数接受邮件请求的服务使用账户删除邮件撰写器（默认关闭）；`inbox.account_replies`（`folder`（默认）、`read`、`label` 或 `leave`）决定收件箱扫描如何处理对这些邮件的回复。
