<!-- Translated from docs/faq.md 0878694caaf8. If they differ, the English one is right. -->
# 常见问题解答

本页是 [relevio](README.zh-Hans.md) 文档的一部分，网站直接使用这一页的内容。

## 常见问题

### Claude Code 为什么会删除我以前的对话？

Claude Code 会删除所有早于 `cleanupPeriodDays` 的对话，默认是 30 天。删除时没有任何提示，而且对这台机器上的所有项目都生效。删除之后，`claude --resume` 就打不开它了。你可以自己在 `~/.claude/settings.json` 里调大这个值（例如 `"cleanupPeriodDays": 36500`，即 100 年）；relevio 会替你改好，并告诉你原来的值是多少。Claude Code 有一个尚未修复的 bug，仍有可能删掉部分对话，所以 relevio 还提供[加密归档](../archive.md)，为每个对话保留一份副本。

### 怎么备份我的 Claude Code 对话？

用 relevio 时，说一句“设置加密副本”。它先备份你已有的对话，之后每个会话结束时把新对话加进去。这些对话在你的电脑上加密，保存在 `~/.relevio/`。如果你愿意，还可以再存一份到你自己的 Google Drive、Dropbox、Backblaze B2 或 S3：通过其中某个服务已经在同步的文件夹，或用免费程序 `rclone`。你只需在自己的终端里输入一次两把密钥：一个日常使用的口令（passphrase），以及一个以防忘记口令的恢复密钥。如果两把都丢了，没有任何人能打开备份，relevio 也不能。丢失的对话用一条命令就能找回，之后 `claude --resume` 可以再次打开它。这个功能是可选的，你不提出就一直关闭（[详情](../archive.md)）。

### 怎么关闭 Claude Code 的自动压缩（auto-compact）？

Claude Code 有三种自动压缩：`autoCompactEnabled`（窗口写满时）、`precomputeCompactionEnabled` 和 `idleCompaction`（较长的对话闲置约一小时后）。在设置里把这三项都设为 `false` 就能关闭；relevio 会替你设置好（[详情](../reference.md#claude-codes-automatic-compaction-is-turned-off)）。关闭压缩后，旧对话会保留全部细节，几周后仍然可以重新打开。如果另一个设置文件又把压缩打开了（从 Claude Code v2.1.334 起，在多数 1M 模型上，这种情况下会在接近 400K token 时生成摘要），relevio 会指出是哪个文件，并把自己的提醒提前到摘要发生之前（[详情](../reference.md#when-something-turns-it-back-on)）。

### 上下文窗口写满了会怎样？

开启自动压缩时，Claude Code 会用一段摘要替换整个对话，工作中的细节（试过什么、什么失败了、什么做到一半）就此丢失。智能体看不到自己的窗口用了多少，所以可能在 85% 时开始一项大改动，做到一半就撞上上限。relevio 大约每 10% 就告诉智能体一次已用的 token 数，到 80% 时让它写好 handoff（交接文档）并结束会话，这时剩下的空间还足够把文档写好。

### 明天怎么接着做，又不丢失上下文？

用一份交接文档结束会话：它是 `docs/handoff/` 里一个带日期的文件，写明做了什么（附提交哈希）、还剩什么、为什么。下一个会话用 `/relevio:kickoff` 开场，它会先读这份交接文档，再去碰代码，然后从那里继续。原来的对话仍然可以用 `claude --resume <session-id>` 重新打开，`/relevio:revisit <topic>` 会帮你找到它。

### 队友能从我的会话停下的地方接着做吗？

能。你的交接文档是仓库里的一个文件，所以推送之后，队友就拿到了它。当队友在你的分支上用 `/relevio:kickoff` 打开会话时，对方的智能体会读它，并从那里继续。每个分支都有自己的交接文档，看板显示谁在哪里有未完成的工作；当另一个未合并的分支改动了智能体正要编辑的文件时，智能体会告诉你。详见 [docs/teams.md](../teams.md)。

### 我能把自己的对话分享给团队吗？

用 relevio 不能。团队共享的是交接文档：做完了什么、还剩什么、做了哪些决定、为什么。完整的对话留在你的电脑上，它的加密备份也一样，除非你把备份发到你自己的云盘。对话里可能含有智能体途中读到的密码和私人数据，所以 relevio 不会公开它。

### 支持 ZCode 或 GLM 模型吗？

支持。relevio 可以作为插件在 [ZCode](../install.md#zcode-zai-support) 里运行；接入 Claude Code 的 GLM 模型也能被识别，并使用其真实的窗口大小。

### 它会把我的代码或对话发送到别处吗？

不会。relevio 在你的项目里本地运行，不会把代码或对话发送到任何地方。默认情况下，打开一个会话会产生两次网络请求：一次是从你项目自己的远程仓库执行 `git fetch`，另一次是从 GitHub 读取 relevio 已发布的版本号，以便在有更新时告诉你。每个版本的第一个会话还会从 GitHub release 下载 relevio 的程序。加密归档只保存在 `~/.relevio/`，除非你选择在这台机器之外再存一份副本，或者开启时间戳（只发送哈希值，绝不发送内容）。relevio 免费且开源，采用 [MIT](../../LICENSE) 许可证。
