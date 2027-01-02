<!-- description: 如何处理数据经纪商对删除请求的回复：确认、身份核实、拒绝，以及 Delistd 会自动分类的内容。 -->

# 处理经纪商的回复

当数据经纪商回复一份删除请求时该怎么做。大多数回复无需更改仓库；需要更改的，是关于经纪商本身的事实，记录在 `data/brokers.yaml` 中。

## 回复如何到达您手中

回复会进入您发送邮件所用的邮箱。`delistd monitor` 通过 IMAP 拉取经纪商域名发来的邮件，对每封进行分类（`internal/inbox/classify.go`），并写入历史记录和流程行；`delistd pipeline` 显示哪些仍需要人工处理。手动阅读收件箱是同样的工作，只是不写入数据库。

每个请求的状态（已发送、已确认收到、已确认、已逾期）保存在您的邮箱和 SQLite 历史记录中，而不在这个仓库里。只有关于*经纪商本身*的事实才写入 `data/brokers.yaml`。为什么这里没有复核状态文件，请参阅 [EU-NOTES.md](../EU-NOTES.md)。

**未验证的发件人。** `From` 头可以伪造，所以看起来是成功或“未持有数据”的回复，只有在接收服务器为发件人担保（`dmarc=pass`，或发件人域名的 `dkim=pass`），或回复引用了 Delistd 发给该经纪商的某封邮件的 `Message-ID` 时才会被信任。否则它会被留待复核：以 "needs review" 保存，置信度上限为 0.5，请求的状态不变；流程页面会显示它供您阅读。只有当 `Authentication-Results` 头的 authserv-id 与收件主机的域名、某个已知服务商或 `inbox.auth_server_id` 一致时，才会采信该头，并且 DKIM 必须由发件人的域名签名（`header.d`；`header.i` 仅作后备；宽松对齐）。没有可信头的邮件算作未验证，而不是伪造。“标记为已复核” 会清除标记，对于成功或无数据的回复还会应用相应状态；已复核的回复不会被重新扫描或 `monitor --reclassify` 再次标记。退信通知也要通过同样的检查，引用了 Delistd 所发 `Message-ID` 的退信同样算作已验证；针对真实经纪商地址的其他退信会被报告为未验证，只有使用 `bounces clear --include-unverified` 才会被清除。回复页面和 `delistd pipeline replies` 会说明其发件人未通过验证的原因。

**自行设定回复的类型。** 当分类器无法判断一封回复的含义时（“We do not hold any personal data about you”“The data related to the details you provided has been deleted”），请从“需要复核”打开它，在复核页面使用 “自行设置类型”：已完成、未持有数据、需要表单、需要确认或已拒绝。该类型以完全置信度保存，标记被清除，重新扫描或 `delistd monitor --reclassify` 不会改动它，经纪商的最新请求会进入对应阶段，就像这封回复一开始就被如此分类一样（早于最新一次发送的回复不改变阶段）。命令行中可用 `delistd pipeline replies --needs-review` 列出它们，用 `delistd pipeline review <id> [--type t]` 处理其中一封。

**跟进函。** 开启 `options.followup` 后，截止期限过后仍完全没有回复的经纪商，会在下一次发送时收到一封跟进函（`gdpr-followup`、`ukgdpr-followup`、`kvkk-followup`、`privacyau-followup`）；它在历史记录和证据报告中以该模板名称显示。任何回复，包括退信或未分类的回复，都会使下一次发送重新成为普通请求，因此请在下一个周期之前对回复分类。发出跟进函后仍然沉默的经纪商，在 `resend_after_days` 之前不会再次被询问；请改用 `delistd complaint` 起草投诉。

**精简信函。** 开启 `options.minimal_details` 后，信函只包含姓名、邮箱和国家，因此会收到更多“我们需要更多信息才能找到您”的回复。请手动补充经纪商要求的额外信息作答；这是预期的取舍，不是经纪商的错。

**来自其他域名的回复。** 回复首先按发件人的域名匹配经纪商，然后按其子域名匹配（`intelius.com` 对应 `mg.mailer.intelius.com`）。最近的已索引上级域名优先，`hubspot.com` 之类的共享平台不拥有任何子域名。

从自己的域名答复的隐私平台或客服系统（OneTrust、Zendesk、Jira），通过它在 `In-Reply-To` 或 `References` 中引用的 `Message-ID` 来匹配：其请求携带了该 id 的经纪商即为对应经纪商。引用的 id 只是找到回复的途径，因此来自这类发件人的成功或“未持有数据”仍然需要通过 `dmarc` 或 `dkim` 结果，否则会被留待复核。

如果以上都不匹配，`delistd monitor --unmatched` 会列出看起来像回复的近期邮件（来自隐私平台的域名或带有隐私相关的主题），`delistd monitor --attach <message-id> --broker <id>` 把其中一封归到您指定的经纪商名下。在“流程”页面上对应的是“未匹配的回复”，然后是 “归档到此经纪商”。由您阅读过，所以视为已获担保，其自身的 `Message-ID` 会被保留，使该平台在同一会话中的下一封回复自动匹配。在您归档之前不会存储任何内容。

仍然无法匹配的有：来自其他域名且没有引用我们任何内容的回复（许多工单系统把第一封确认邮件作为新会话发送），以及针对没有存储 `Message-ID` 的请求（例如手动标记为已发送的请求）的回复。

**回复归哪个档案。** 当多个档案共用一个邮箱时，回复会归入其邮件携带了它所引用的 `Message-ID`（`In-Reply-To` 或 `References`）的那个档案。没有引用任何内容的回复会归入最近给该经纪商发过邮件的档案。

**连接限制。** `monitor` 给每个收件箱 30 秒用于连接、每条 IMAP 命令 60 秒、总共 5 分钟，因此挂起的服务器无法使扫描停滞。

处理完一封回复后，请把它移出收件箱（放进废纸篓/垃圾箱即可：这是可恢复的，这里没有任何东西会清空废纸篓）。

## 回复 → 操作

分类与 `internal/inbox/response.go` 中的 `ResponseType` 一一对应。

| 回复内容 | 类型 | 操作 |
|---|---|---|
| 删除已完成 / 已抑制 / “我们不再持有您的数据” | `success` | 无需操作：归档该邮件 |
| 来自真正经纪商的“没有记录 / 未匹配到您” | `no_data_held`（“未持有数据”） | 无需操作：它们仍是真正的经纪商，日后重新抓取可能再次收录您 |
| “我们不是数据经纪商” / “仅限 B2B，不在范围内” | `rejected` | 查看其隐私政策。如果除自身客户外不持有个人数据：从 `data/brokers.yaml` 中移除该条目，然后检查数量下限（见下文）。如果仅持有个人工作身份相关的数据：设置 `b2b: true` 并添加带日期的备注。如果 B2B 公司要求从名单中移除：移除并记录在 [broker-leads.md](broker-leads.md#removed-at-the-companys-request) 中 |
| “我们不通过邮件处理此事 - 请使用我们的网页表单 / 门户” | `form_required` | 设置 `email: ""`，将 `opt_out_url` 设置/更新为对方指定的表单，并添加一行带日期的 `notes:` |
| “我们只持有 X 国的数据；请停止向我们发送来自其他地方的请求” | - | 设置 `countries: [XX]`（ISO 代码）并添加一行带日期的 `notes:`；如果对方要求移除，则改为移除该条目 |
| 没有政府身份证件就不处理 | - | 先用 `delistd pipeline refuse-id <id> --send` 拒绝（GDPR 和 UK GDPR 请求）。如果对方坚持：设置 `category: requires-id`，添加一行带日期的 `notes:`（用户会批量排除该类别） |
| 需要点击的确认 / 身份链接 | `confirmation_required` | 点击它（或运行 `delistd confirm`）：不涉及数据更改。`confirm` 只打开经纪商自己域名上的 `https` 链接 |
| 退信 / 地址失效 | `bounced` | `delistd bounces mark <id>`，或手动设置 `email: ""` 并附带日期备注。切勿因退信而删除真正的经纪商：`internal/broker/broker.go` 中的 `MarkEmailUnreachable` 的作用就是保留该记录，以便日后补充可用地址 |
| 依据真正的法定豁免（FCRA / GLBA / DPPA）拒绝，确属死路 | `rejected` | 设置 `email: ""`，添加一行带日期并引用依据的 `notes:`；保留该行（见 `goodhire` 条目） |
| “只持有移动广告 ID；请发送您的 MAID / IDFA / AAID” | 任意（是标记，不是类型） | 标记为“要求提供广告 ID”。用 `delistd pipeline reply-adid <id> [--label phone] --send` 或复核页面上的 “用广告 ID 回复” 框作答。该 ID 取自档案的 `advertising_ids`，只发送一次，且只发往该经纪商自己的地址。切勿把它写入请求模板或 `notes:`。之前保存的回复在 `delistd monitor --reclassify` 之后会获得该标记 |

`no_data_held` 的回复无需操作，但请先核对：只有当回复的置信度较高（至少 0.7）且未被标记为需要复核时，请求才会转入“未持有数据”。像“not found”或“no record”这样的主题行本身不算拒绝；由正文决定。对于仍显示为 `rejected` 但读起来是“无记录”的较早回复，请使用重新分类操作（`monitor --reclassify`）。有条件的回复和身份核实请求仍需要复核。

重新分类基于已存储的文本进行，无需获取邮件。只有当最新的回复置信度较高时，它才会处理当前请求以及被取代的待处理工作，并保留较新的请求和任务、已完成或已跳过的工作、手动的流程进度、原始邮件和任务备注。

“移除条目”与“清空邮箱”是一个需要判断的取舍：当该公司确实不是经纪商、没有什么值得回头处理时，就删除；当对方是您只是无法通过邮件联系到的经纪商，或是值得记住的死路时，则清空邮箱并加备注。

## 编辑 `data/brokers.yaml`

- **带日期的备注**：`notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`。请追加到现有备注之后，而不是替换其历史。
- **提交**：尽量每次提交只包含一个条目的更改，范围标注为 `fix(brokers):` 或 `chore(brokers):`。遵循 Conventional Commits；release-please 会读取它们。
- **生成的文件**：`site/data/brokers.json` 和 `site/data/guides.json` 由 `delistd guides` 生成，并被 git 忽略；Hugo 据此构建指南页面（`site/content/brokers/_content.gotmpl`）。不要因为数据编辑而重新生成它们。
- **数量下限**：任何增删之后，请运行 `grep -c '^    - id:' data/brokers.yaml`。`README.md`、`docs/architecture.md`、`EU-NOTES.md`、网站和网页设置页面都声称“1,400+”：请让实际数量保持在 1,400 以上，否则就全部修改（[auditing.md](auditing.md#the-public-count-claim)）。`internal/broker` 的 CI 在低于 `MinSaneBrokerCount`（200）时也会失败。
