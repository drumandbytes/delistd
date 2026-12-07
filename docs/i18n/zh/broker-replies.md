<!-- description: 如何处理数据经纪商对删除请求的回复：确认、身份核实、拒绝，以及 Delistd 会自动分类的内容。 -->

# 处理经纪商的回复

当数据经纪商回复一份删除请求时该怎么做。大多数回复无需更改仓库；需要更改的，是关于经纪商本身的事实，记录在 `data/brokers.yaml` 中。

## 回复如何到达您手中

回复会进入您发送邮件所用的邮箱。`delistd monitor` 通过 IMAP 拉取经纪商域名发来的邮件，对每封进行分类（`internal/inbox/classify.go`），并写入历史记录和流程行；`delistd pipeline` 显示哪些仍需要人工处理。手动阅读收件箱是同样的工作，只是不写入数据库。

每个请求的状态（已发送、已确认收到、已确认、已逾期）保存在您的邮箱和 SQLite 历史记录中，而不在这个仓库里。只有关于*经纪商本身*的事实才写入 `data/brokers.yaml`。为什么这里没有审核状态文件，请参阅 [EU-NOTES.md](../EU-NOTES.md)。

处理完一封回复后，请把它移出收件箱（放进废纸篓/垃圾箱即可：这是可恢复的，这里没有任何东西会清空废纸篓）。

## 回复 → 操作

分类与 `internal/inbox/response.go` 中的 `ResponseType` 一一对应。

| 回复内容 | 类型 | 操作 |
|---|---|---|
| 删除已完成 / 已抑制 / “我们不再持有您的数据” | `success` | 无需操作：归档该邮件 |
| 来自真正经纪商的“没有记录 / 未匹配到您” | `no_data_held`（No data held） | 无需操作：它们仍是真正的经纪商，日后重新抓取可能再次收录您 |
| “我们不是数据经纪商” / “仅限 B2B，不在范围内” | `rejected` | 从 `data/brokers.yaml` 中移除该条目，然后检查数量下限（见下文） |
| “我们不通过邮件处理此事 - 请使用我们的网页表单 / 门户” | `form_required` | 设置 `email: ""`，将 `opt_out_url` 设置/更新为对方指定的表单，并添加一行带日期的 `notes:` |
| “我们只持有 X 国的数据；请停止向我们发送来自其他地方的请求” | - | 设置 `countries: [XX]`（ISO 代码）并添加一行带日期的 `notes:`；如果对方要求移除，则改为移除该条目 |
| 没有政府身份证件就不处理 | - | 设置 `category: requires-id`，添加一行带日期的 `notes:`（用户会批量排除该类别） |
| 需要点击的确认 / 身份链接 | `confirmation_required` | 点击它（或运行 `delistd confirm`）：不涉及数据更改 |
| 退信 / 地址失效 | `bounced` | `delistd mark-bounced <id>`，或手动设置 `email: ""` 并附带日期备注。切勿因退信而删除真正的经纪商：`internal/broker/broker.go` 中的 `MarkEmailUnreachable` 的作用就是保留该记录，以便日后补充可用地址 |
| 依据真正的法定豁免（FCRA / GLBA / DPPA）拒绝，确属死路 | `rejected` | 设置 `email: ""`，添加一行带日期并引用依据的 `notes:`；保留该行（见 `goodhire` 条目） |

`no_data_held` 的回复无需操作，但请先核对：只有当回复的置信度较高（至少 0.7）且未被标记为需要复核时，请求才会转入“No data held”。像“not found”或“no record”这样的主题行本身不算拒绝；由正文决定。对于仍显示为 `rejected` 但读起来是“无记录”的较早回复，请使用重新分类操作（`monitor --reclassify`）。有条件的回复和身份核实请求仍需要复核。

重新分类基于已存储的文本进行，无需获取邮件。只有当最新的回复置信度较高时，它才会处理当前请求以及被取代的待处理工作，并保留较新的请求和任务、已完成或已跳过的工作、手动的流程进度、原始邮件和任务备注。

“移除条目”与“清空邮箱”是一个需要判断的取舍：当该公司确实不是经纪商、没有什么值得回头处理时，就删除；当对方是您只是无法通过邮件联系到的经纪商，或是值得记住的死路时，则清空邮箱并加备注。

## 编辑 `data/brokers.yaml`

- **带日期的备注**：`notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`。请追加到现有备注之后，而不是替换其历史。
- **提交**：尽量每次提交只包含一个条目的更改，范围标注为 `fix(brokers):` 或 `chore(brokers):`。遵循 Conventional Commits；release-please 会读取它们。
- **生成的文件**：`site/data/brokers.json` 和 `site/data/guides.json` 由 `delistd guides` 生成，并被 git 忽略；Hugo 据此构建指南页面（`site/content/brokers/_content.gotmpl`）。不要因为数据编辑而重新生成它们。
- **数量下限**：任何增删之后，请运行 `grep -c '^    - id:' data/brokers.yaml`。`README.md`、`docs/architecture.md` 和 `EU-NOTES.md` 都声称“1,000+”：请让实际数量保持在 1,000 以上，否则就修改这些文档。`internal/broker` 的 CI 在低于 `MinSaneBrokerCount`（200）时也会失败。
