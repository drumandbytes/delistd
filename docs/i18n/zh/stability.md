<!-- description: Delistd 的语义化版本在 1.x 中承诺什么：在次要版本之间不会破坏的配置、命令行、数据和 API 范围。 -->

# 稳定性与版本管理

Delistd 遵循[语义化版本](https://semver.org/)。可能破坏现有可用设置的更改需要新的主版本；新功能出现在次要版本中，修复和经纪商列表更新出现在补丁版本中。

本页界定什么算“可用的设置”。

## 稳定：在同一主版本内不会破坏

- **`config.yaml`**：[configuration.md](configuration.md#every-key) 和 [commands.md](commands.md#configuration) 中结构里的每一个键，包括 `social.*`、`inbox.account_replies` 和 `options.no_local_law`。在 4.0 上可用的配置，在每个 4.x 上都会继续加载且行为不变。新增的键是可选的，默认沿用旧行为；`inbox.auth_server_id` 就是这样一个追加的键。较旧的格式仍可加载，并会在下次保存时以当前的结构重写：
  - `email.provider` 不再被读取；下次保存时会被去掉
  - 可以显式设置 `smtp.use_tls`
  - `options.english_copy`（可选列表，追加项）：缺省或为空时保持旧的、仅含本地语言文本的信函
  - 已移除的键（例如 `pipeline.auto_confirm`）会被忽略
- **命令行命令和参数**，即 `delistd --help` 和 `delistd <command> --help` 所显示的内容：
  - 名称、参数和含义保持不变。
  - 退出码：0 表示成功，非零表示失败。有两个参数刻意利用了退出码：`delistd update --check` 在有可用更新时以 1 退出，`audit-brokers --fail-on-dead` 在有经纪商失效时以非零退出。当一次运行中的每一项都失败时，`fill` 和 `confirm` 以非零退出；`delistd update` 在拒绝一份其中超过 20% 的条目更改了邮箱、`opt_out_url`、网站域名或 id 的列表时以非零退出（`--force` 会应用它）。
  - 被淘汰的参数会继续可用并给出弃用警告，直到下一个主版本。（`monitor --once` 在 1.x 中被淘汰并在 2.0 中移除；`auto --once` 是另一个现行的参数。）
- **`history.db`**：升级会在首次运行时自动迁移，无需手动步骤。列只会增加；`broker_responses.reviewed`、`broker_responses.unverified` 和 `removal_requests.minimal`（此前的行为 0）就是这样的新增。升级后降级到旧版本不受支持。
- **`brokers.yaml` 格式**（`id`、`name`、`email`、`website`、`opt_out_url`、`region`、`category`、`notes`，以及可选的 `countries`、`language` 和 `search_url`）：任何 3.x 版本上的 `delistd update` 都会从 `main` 获取当前列表，因此该格式只能新增可选字段。`id` 匹配 `[A-Za-z0-9][A-Za-z0-9._-]*`（内置的都是小写）；含大写字母的 id，其草稿和截图文件名是小写化的 id 加一个简短的哈希。您自己的 `options.broker_file` 列表仍然有效。`delistd update` 只安装经过签名的列表版本；使用 `--url` 时，也接受您自选的未签名 `brokers.yaml`。
- **`delistd export --format json`** 的字段名：字段可以新增，但绝不会被重命名或移除。处理证据报告的工具可以依赖它们。1.3 新增了 `pipeline_set_by` 以及 `no_data_held` 回复和流程值；每个请求带有 `minimal`（该信函是否以 `minimal_details` 发出；较旧的行为 false）；使用方应忽略自己不认识的值。
- **`delistd mcp`**：工具的名称、参数和结果，以及 `approve`/`pending` 子命令。可能会新增工具、可选参数和结果字段。

## 不在保证范围内：任何版本都可能更改

- 网页界面：它的页面、路由、HTMX 端点和布局。它是本地界面，而不是 API。
- 面向人类阅读的命令行输出：表格、表情符号和措辞。凡是需要机器读取的内容，请使用 `export --format json`。
- 删除请求信和投诉信及其译文的措辞，以及网页界面翻译后的文字。随着经纪商的回复让我们了解什么有效，它会不断改进。
- 经纪商列表的内容、`data/social.yaml`（账户删除清单）和 `data/authorities.yaml` 的内容，以及设置中邮件服务商预设的内容。预设只预填字段，因此预设的更改绝不会改变已保存的配置。
- 隐藏命令，例如 `guides`，即项目网站的页面生成器。
- `internal/` 下的 Go 包。Delistd 是一个程序，而不是一个库。

## 4.0 中移除的内容

[upgrading-to-4.0.md](upgrading-to-4.0.md) 列出了 4.0 移除的内容以及您需要更改的地方。

## 从 Eraser 到 Delistd 的更名

该项目在 2.3 中从 Eraser 更名为 Delistd。每个旧名称在整个 2.x 期间都保持可用。3.0 移除了 `eraser` 命令、`ERASER_*` 环境变量和 `ghcr.io/drumandbytes/eraser` 镜像标签；[upgrading-to-3.0.md](upgrading-to-3.0.md) 列出了需要更改的内容。还保留了两个重定向：`eraser.drumandbytes.dev` 到 `delistd.dev`（保留路径），以及 `eraser` Homebrew cask，由 tap 将其重命名为 `delistd`。

旧的 Go 模块路径 `github.com/drumandbytes/eraser/cmd/eraser@latest` 在 2.x 上从未生效（Go 会忽略没有 `/v2` 模块后缀的 v2+ 标签），而在旧路径下它悄悄地安装了 v1.8.0。请使用 `@main`、Homebrew、Docker 或下载发布版本。Go 模块路径没有重定向。

哪些名称发生了变化，以及现有设置如何平移，见 [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names)。
