<!-- description: 面向首次使用者的分步设置：下载 Delistd、创建 Gmail 应用专用密码、运行设置向导并发送您的第一批删除请求。 -->

# 入门指南，一步一步来

本指南面向从未使用过命令行或自托管工具的人，大约需要 15 分钟。如果遇到困难，请直接跳到[故障排除](#故障排除)。

Delistd 运行在您自己的电脑上，没有我们的服务器。您的数据会去往：

- **您的邮箱服务商**（Gmail 等）：接收 Delistd 发出的邮件，并通过您的应用专用密码允许其读取回复。
- **数据经纪商**：接收您的删除请求，其中包含您的姓名和您填写的任何详细信息。这正是此工具的目的。退出表单和确认链接也会打开经纪商的网站。您发信的每个经纪商都会收到这些信息，包括最终发现并无您任何信息的经纪商。
- **GitHub**：仅当您点击“更新经纪商列表”（或运行 `delistd update-brokers`）时，Delistd 才会下载一个公开文件。不会发送您的任何详细信息。
- **您的 AI 代理**：仅当您开启实验性的 [MCP 功能](mcp.md)时。

没有任何内容会发送给 Delistd 项目，也没有跟踪或遥测。

## 开始之前

您需要：

- 一台运行 macOS、Windows 或 Linux 的电脑。Delistd 不是手机应用。
- 一个您愿意用来发送邮件的邮箱地址（Gmail、iCloud、Fastmail 等均可）。Delistd 会用它发送每一封删除请求，因此经纪商的回复会进入您的收件箱。
- 您的姓名，以及（如果希望经纪商能可靠地找到您）您的邮寄地址。

您**不**需要会编程。

## 步骤 1：决定邮件如何发送

Delistd 可以替您发送邮件，也可以把邮件交给您自己发送。请现在选定其一，因为它决定了您之后要填写什么。

| | 由 Delistd 发送 | 由您自己发送 |
|---|---|---|
| 设置 | 多一个步骤：创建应用专用密码（见下文） | 无需任何设置 |
| 提供给 Delistd 的密码 | 应用专用密码，而不是您的真实密码 | 无 |
| 每个经纪商的工作量 | 发送无需操作；部分回复需要您处理 | 逐封手动打开、检查并发送 |
| 适合 | 大多数人 | 不愿让任何工具访问邮箱的人 |

如果您选择“我自己发送邮件”，请直接跳到[步骤 5](#步骤-5运行设置向导)，并在邮箱页面选择“跳过 - 我自己发送邮件”选项。具体做法见[手动发送](#手动发送)。

## 步骤 2：获取应用专用密码（Gmail）

很多人会问：“我必须输入我的 Google 密码吗？”不用。Delistd 需要的是**应用专用密码**，这是 Google 为某个应用单独生成的 16 位密码。它只能发送和读取邮件，您可以随时删除，而您真正的 Google 密码仍然保密。

Delistd 不使用“使用 Google 登录”（OAuth）。Google 对此要求进行应用审核，而自托管的开源工具很难合理地通过审核。应用专用密码是受支持的替代方案。

1. 访问 [myaccount.google.com/security](https://myaccount.google.com/security) 并登录。
2. 找到**两步验证**。如果显示**已关闭**，请将其开启并按提示操作（手机号码或验证器应用均可）。没有两步验证就无法使用应用专用密码。
3. 打开 [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords)。如果页面提示该设置“不适用于您的账户”，请参阅[故障排除](#故障排除)。
4. 输入一个名称，例如 `Delistd`，然后点击**创建**。
5. Google 会在黄色框中显示一个 16 位密码，形如 `abcd efgh ijkl mnop`。请立即复制。Google 不会再次显示。粘贴到 Delistd 时，空格无关紧要。

请保持该窗口打开，或把密码临时粘贴到别处，直到步骤 5。

使用其他服务商？[服务商表](email-providers.md)列出了各家的要求（iCloud 和 Fastmail 同样使用应用专用密码；Proton Mail 需要其 Bridge 应用）。

## 步骤 3：下载 Delistd

请选择与您的电脑相符的那一项。

**使用 Homebrew 的 macOS 或 Linux**（打开“终端”应用并粘贴这两行）：

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows，或没有 Homebrew 的 macOS/Linux：**

1. 打开 [Releases 页面](https://github.com/drumandbytes/delistd/releases/latest)。
2. 在 **Assets** 下，下载适合您系统的文件：
   - Windows：以 `_windows_amd64.exe` 结尾的文件（例如 `delistd_<version>_windows_amd64.exe`）
   - 搭载 Apple 芯片的 Mac（M1 或更新）：`_darwin_arm64.tar.gz`
   - 搭载 Intel 芯片的 Mac：`_darwin_amd64.tar.gz`
   - Linux：`_linux_amd64.tar.gz`（ARM 设备则用 `_arm64`）
3. 把它放在容易找到的位置，例如“下载”文件夹。在 Mac 或 Linux 上，双击 `.tar.gz` 即可解压。

不确定自己用的是哪种 Mac？点击苹果菜单 > **关于本机**：显示“芯片：Apple M…”表示 Apple 芯片，显示“处理器：Intel”表示 Intel。

由于该文件没有代码签名，Windows 首次运行时可能会显示蓝色的“Windows 已保护你的电脑”界面。点击**更多信息**，然后点击**仍要运行**。在 Mac 上，如果提示无法打开该应用，请参阅[故障排除](#故障排除)。

## 步骤 4：启动 Delistd

**Windows：**双击您下载的 `.exe`。会打开一个黑色窗口，同时浏览器打开 Delistd。请保持黑色窗口打开：关闭它会停止 Delistd。

**macOS（下载的文件）：**双击解压出的 `delistd` 文件。终端会打开，浏览器也会打开 Delistd。如果 macOS 拒绝运行，请参阅[故障排除](#故障排除)。

**使用 Homebrew 的 macOS 或 Linux：**打开**终端**应用（按 Cmd+空格，输入 `Terminal`，按回车），输入 `delistd` 并按回车。

**Linux（下载的文件）：**在存放该文件的文件夹中打开终端，运行 `./delistd`。

如果浏览器没有自动打开，请访问 **<http://localhost:8080>**。这个地址只能在您自己的电脑上使用。如需使用其他端口，请改为运行 `delistd serve -p 3000`。

## 步骤 5：运行设置向导

页面会带您完成三个界面。

**1. 欢迎。**点击 **开始使用**。如果您想使用其他语言，页脚的语言选择器可切换整个界面（35 种语言，见 [languages.md](languages.md)）；您的选择会保存在浏览器中。


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-zh-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-zh-light.webp" alt="“您的信息”界面" width="420">
</picture>

**2. 您的信息。**输入您的姓名、邮箱地址，最好还有您的地址和国家。经纪商依靠这些信息把请求与记录匹配起来，因此越准确，找到的记录就越多。这些信息保留在您的电脑上。可选字段（电话、出生日期、曾用名）有帮助，但不是必填。您发信的每家公司都会收到您填写的字段，因此可选字段需要权衡。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-zh-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-zh-light.webp" alt="已选择 Gmail 的“连接您的邮箱”界面" width="420">
</picture>

**3. 连接您的邮箱。**

- **邮箱服务商：**选择 **Gmail**（或您的服务商）。服务器设置会自动填入。请忽略**服务器设置**下拉菜单。
- **邮箱地址：**您的 Gmail 地址。
- **应用专用密码：**粘贴步骤 2 中的 16 位代码。
- 点击**继续**。

如果想改为手动发送，请点击“继续”按钮下方的 **跳过 - 我自己发送邮件**，并将各字段留空。

随后 Delistd 会提议向您自己发送一封**测试邮件**。点击它，查看您的收件箱（以及垃圾邮件文件夹），然后继续。如果测试失败，请参阅[故障排除](#故障排除)。

## 步骤 6：发送您的第一批请求

1. 打开顶部菜单中的 **经纪商**。请阅读**首次发送之前**：其中显示有多少家公司会收到邮件，以及每封信函包含您的哪些信息。Delistd 不知道其中哪些公司持有您的数据：许多会回复称没有任何信息，而已发送的邮件无法撤回。
2. 选择您的请求应发给谁，可按需勾选“仅发送查找我的记录所需的信息”，然后点击**保存并允许发送**。如需先查看，请打开**高级发送筛选**并点击**预览“发送给全部”**。
3. 点击 **发送给全部**。系统会先请您确认现在有多少家公司会收到邮件。Delistd 每天最多发送 450 封邮件（略低于 Gmail 的上限），并在下次运行时继续，直到联系完每一家经纪商。
4. 放着不管几天。**仪表板** 会显示谁回复了，以及哪些需要您处理。

“发送给全部”会给接受邮件请求的经纪商发送邮件（列表中 1,400 多家里的 1,000 多家）。其余的只接受其自己网站上的退出表单；**经纪商** 页面会标出它们并附上表单链接，这些需要您自己完成。

有些经纪商会回复一个需要点击的链接或需要填写的表单。Delistd 把这些列在 **流程** 页面，方便您看到哪些需要处理。[经纪商回复](broker-replies.md)解释了每种回复类型的含义。

信函取决于您所在的国家。欧盟和 EEA 的档案发送 GDPR 信函，在有译文时使用经纪商的语言。从英国、巴西和墨西哥到土耳其、沙特阿拉伯和新加坡的 20 个设有本地法律信函的国家，使用为其本国法律撰写的信函（英国的 UK GDPR 信函为英文），科罗拉多州居民可在 **设置** 中选择《科罗拉多州隐私法》（Colorado Privacy Act）信函。完整列表见 [templates.md](templates.md)。

经纪商会随着时间重新收录个人信息，所以请每隔几周重复一次。若想让 Delistd 自动完成，请打开 **设置 → 自动化** 并安装系统定时任务。

## 手动发送

选择“跳过 - 我自己发送邮件”选项后，Delistd 不会发送任何内容。在 **经纪商** 页面上，每个经纪商都有一个 **邮箱** 链接，显示可直接发送的邮件，并带有 **在邮件应用中打开** 按钮。请用您常用的邮件应用发送，然后点击 **标记为已发送**，让 Delistd 记录下来。面对 1,400 多家经纪商，这样比较慢，所以许多人只对少数重要的经纪商手动发送，其余交给 Delistd。

## 故障排除

**“应用专用密码”页面提示不可用。**当两步验证关闭、账户处于高级保护计划中，以及许多管理员已关闭该功能的工作或学校（Google Workspace）账户中，Google 会隐藏该页面。解决办法：开启两步验证，或使用个人 Gmail 地址，或使用“跳过 - 我自己发送邮件”选项并手动发送。

**测试邮件失败，提示“authentication failed”或“username and password not accepted”。**应用专用密码输入有误或已被撤销。请按步骤 2 创建一个新的，并在 **设置** 下重新粘贴。请使用应用专用密码，而不是您的 Google 密码。

**发送停止，提示“says the sending limit was reached”。**您的邮箱服务商暂时限制了您（每日上限，或连续登录尝试过多）。设置没有问题：不要重新创建应用专用密码。限制通常会在 24 小时内重置，Delistd 在下次运行时会从停止的地方继续。如果问题反复出现，请把 `daily_send_limit` 调低到服务商的上限以下。

**测试邮件始终没有收到。**请检查垃圾邮件。然后查看您 Gmail 的**已发送**文件夹：如果邮件在那里，说明发送成功。

**macOS：“无法打开，因为 Apple 无法检查其是否包含恶意软件”。**该文件未经签名。可以右键点击它，选择**打开**，再次点击**打开**；或者在存放该文件的文件夹中，于终端运行一次：

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` 无法加载。**请确认步骤 4 中的黑色窗口或终端窗口仍然开着。如果其他程序占用了 8080 端口，请运行 `delistd serve -p 3000` 并访问 `http://localhost:3000`。

**我关闭了窗口，Delistd 停止了。**按步骤 4 再次启动即可。您的设置和历史记录已保存，会恢复。

**我不想一直开着一个窗口。**使用 **设置 → 自动化**，让您的电脑在后台按计划运行 Delistd。

仍然卡住？[提交 issue](https://github.com/drumandbytes/delistd/issues/new)，说明哪一步失败以及屏幕上显示了什么。切勿把您的应用专用密码贴到 issue 中。

## 接下来

- **账户** 标签页列出了在社交媒体、购物、约会等不接受删除邮件的服务上删除账户的位置：[account-checklist.md](account-checklist.md)
- [security.md](security.md)：您的数据和密码保存在哪里，以及 Delistd 会和不会如何处理它们

- [broker-replies.md](broker-replies.md)：如何处理每种回复
- [multi-profile.md](multi-profile.md)：也为伴侣或亲属发送
- [commands.md](commands.md)：完整的命令与设置参考，适合需要更多控制时使用
