<!-- Translated from site/articles/recover-deleted-claude-code-conversations.md d141cad0a356. If they differ, the English one is right. -->
---
title: "如何恢复已删除的 Claude Code 对话记录（历史会话找回）"
published: false
description: "claude --resume 找不到旧会话、提示 session not found？本文讲 Claude Code 清理之后哪些还能救回、去哪里找副本、怎样放回原处重新打开。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/zh-hans/articles/recover-deleted-claude-code-conversations/
---

简短回答：只有当别处还存着这个文件的副本时才行。被 Claude Code 清理掉的对话记录，没有回收站，也无法撤销。如果备份、文件系统快照或同步文件夹在删除之前抓到过这个文件，把它放回去，`claude --resume` 就能打开。如果什么都没抓到，对话就没了，即使某个列表里还显示着它。

动手寻找之前，先阻止清理继续删东西。把下面的内容加进 `~/.claude/settings.json`（文件不存在就新建）：

```json
{
  "cleanupPeriodDays": 36500
}
```

这相当于 100 年。必须写在用户级设置里，而不是某个项目的 `.claude/settings.json`，因为清理会扫过这台机器上的所有项目。如果你所在组织在托管设置里指定了 `cleanupPeriodDays`，以组织的值为准。

## 对话为什么消失了

Claude Code 把每个对话存成一个普通文件 `~/.claude/projects/<project>/<session>.jsonl`，文件名就是会话 ID。旁边的 `<session>/` 文件夹存放该会话的 `subagents/` 和 `tool-results/`。

当这些文件超过 `cleanupPeriodDays` 时，一个清理步骤会把它们删掉。默认值是 30 天。最小值是 1，`0` 会被当作无效值拒绝（[Claude Code 文档：application data](https://code.claude.com/docs/en/claude-directory#application-data)）。没有任何警告。Simon Willison 在 2025 年 10 月称之为“一种很恶劣的默认行为”（[Don't let Claude Code delete your session logs](https://simonwillison.net/2025/Oct/22/claude-code-logs/)）。

自 Claude Code v2.1.248 起，在 Claude 桌面应用里发起或最后一次继续的会话，无论多久都会保留，除非托管设置里指定了 `cleanupPeriodDays`。会被删除的是终端和 IDE 会话。

## 列表里还有，恢复时却提示“session not found”

列表条目只是元数据。对话内容存在 `.jsonl` 文件里，文件没了，列表并不知道。有两份报告能说明这能离谱到什么程度：

- 在 [anthropics/claude-code#62959](https://github.com/anthropics/claude-code/issues/62959)（Windows 上的 Claude Desktop，Claude Code 2.1.149）中，侧边栏一直显示已被 30 天清理删掉的会话，点击任意一个都得到“session not found on disk”。报告者数出 38 条里有 26 条是坏的。一个机器人以长期无活动为由关闭了该 issue；问题并未修复。
- 在 [#41458](https://github.com/anthropics/claude-code/issues/41458) 中，`sessions-index.json` 文件里仍列着 490 个会话，它们的 `.jsonl` 文件却全部缺失。

如果文件不在磁盘上，列表条目救不回它。

## 看看磁盘上还剩什么

查看有多少对话记录、占多大空间：

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

每个项目对应一个以其路径命名的文件夹，路径分隔符换成短横线：`/home/user/work/my-repo` 变成 `-home-user-work-my-repo`。按从旧到新列出某个项目的对话记录：

```bash
ls -ltr ~/.claude/projects/-home-user-work-my-repo/*.jsonl | head
```

如果最旧的一份大约是 30 天前的，说明清理一直在运行。按你记得的某句话查找对话：

```bash
grep -l 'a phrase you remember' ~/.claude/projects/*/*.jsonl
```

有一个文件清理不会动：`~/.claude/history.jsonl`。它保存你输入过的提示词，连同时间戳和项目路径，直到你自己删除（文档提到一个例外：HIPAA 配置下它也会被裁剪）。它不含 Claude 的任何回答和工具输出，但能告诉你有过哪些会话、你在里面问了什么，在翻备份时很有用：

```bash
grep 'my-repo' ~/.claude/history.jsonl | tail -20
```

## 在备份里找副本

删除之前复制过你主目录的任何东西，都可能有它：

- macOS 的 Time Machine、Windows 的“文件历史记录”或“以前的版本”、Linux 上的文件系统快照。
- 你自己运行的备份程序，或 dotfiles 仓库。
- 云同步文件夹，前提是 `~/.claude` 或它的副本在里面。

你要找的是对话超过 30 天（或你当时的 `cleanupPeriodDays`）之前的 `~/.claude/projects/<project>/`。`.claude` 是隐藏文件夹，所以先确认备份里到底包没包含它。恢复到一个临时位置，不要直接恢复到 `~/.claude`。

## 把文件放回去，让 claude --resume 能打开

1. 先确认 `cleanupPeriodDays` 已经调大（见本页开头）。在默认 30 天下放回的旧文件，下一次清理就可能被删。
2. 按原文件名复制到它自己的项目文件夹：`~/.claude/projects/<project>/<session>.jsonl`。如果备份里有 `<session>/` 文件夹，一并带上。
3. 不要让同一个会话 ID 出现两个文件，否则 `--resume` 会出问题。如果那里已经有一个同 ID 的不同文件，把它挪开，而不是删掉。
4. 在项目目录下恢复：

```bash
cd ~/work/my-repo && claude --resume <session-id>
```

## 这项设置并非万无一失

调大 `cleanupPeriodDays` 能阻止例行的 30 天删除，但并没有阻止所有删除：

- 仍未关闭的 [#41458](https://github.com/anthropics/claude-code/issues/41458) 报告称，`~/.claude/settings.json` 里自始至终写着 `cleanupPeriodDays: 99999`，那 490 个会话还是被删了，并以该文件每小时一次的 git 备份为证。报告者认为一个可能原因是：某次版本升级在没有读取用户设置的情况下运行了清理，退回到了 30 天。这一点尚未证实。
- 同样未关闭的 [#62476](https://github.com/anthropics/claude-code/issues/62476) 要求更改默认值、删除前给出警告，并提供回收站。

所以，如果某个对话很重要，就在清理从不触及的 `~/.claude/projects` 之外存一份副本，并让备份的频率高于清理的删除周期。上面列出的任何一种备份方式都可以。

关于清理机制本身，参见：[Claude Code 30 天后自动删除对话记录：改一行设置就能阻止](https://compota334.github.io/relevio/zh-hans/articles/claude-code-deletes-conversations/)。如果你丢的是某个仍然存在的会话内部的上下文，那是自动压缩，是另一个问题：[如何关闭自动压缩](https://compota334.github.io/relevio/zh-hans/articles/claude-code-disable-auto-compact/)。

## 如果想自动化

利益声明：我这样丢过对话之后，做了 [relevio](https://compota334.github.io/relevio/zh-hans/)，一个免费、采用 MIT 许可证的 Claude Code 插件。针对这个问题，它做两件事。

你同意后，它在你的用户设置里把 `cleanupPeriodDays` 设为 36500，也可以恢复原来的值。

它还提供一个可选的加密备份，把每个对话用 [age](https://age-encryption.org) 加密后存到 `~/.claude` 之外的 `~/.relevio/`。每个会话在结束时备份，每个会话开始时还会扫一遍，补上遗漏的。`restore <id>` 在移动任何东西之前检查每个文件，遵循上面列表里的规则，并打印出要运行的 `cd ... && claude --resume <id>` 命令（[加密备份的工作原理](https://github.com/compota334/relevio/blob/main/docs/archive.md)）。

它做不到的事：找回备份建立之前就已删除的任何内容。而且在你设置之前，备份是关闭的。设置方式有两种。用口令（passphrase）方式时，你在自己的终端里选定口令，并得到一个只显示一次的恢复密钥；两者都丢失，任何人都打不开备份，relevio 也不例外。用 `setup --keychain` 方式则无需输入任何东西，因为密钥保存在电脑的钥匙串里；电脑丢了备份也就没了，除非你事先保存了自己的密钥，并在别处另设了副本。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
