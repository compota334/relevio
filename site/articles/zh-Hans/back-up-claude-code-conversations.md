<!-- Translated from site/articles/back-up-claude-code-conversations.md c19541150dd9. If they differ, the English one is right. -->
---
title: "如何加密备份全部 Claude Code 对话记录（聊天记录备份与恢复）"
published: false
description: "Claude Code 把聊天记录存为普通文件，30 天后自动删除。本文教你手动或自动给全部对话做加密备份，并在需要时恢复其中某一个。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/zh-hans/articles/back-up-claude-code-conversations/
---

你的对话就是 `~/.claude/projects/` 里的普通文件。借助小型加密工具 [age](https://age-encryption.org)，一条命令就能给它们全部做一份加密副本（Linux 和 macOS）：

```bash
tar -czf - -C ~/.claude projects | age -p -o claude-chats-$(date +%F).tar.gz.age
```

它会让你输入一个口令（passphrase）；直接按回车，它会替你生成一个。请把口令存进密码管理器：没有它，谁也打不开这个文件。用 `sudo apt install age` 或 `brew install age` 即可安装 age。

这样得到的只是今天的副本。下面接着讲：怎样让 Claude Code 不再删除原文件、怎样让备份自动进行、怎样恢复某一个对话，以及一个把这些全包了的插件。

## 第一步：先阻止自动删除

Claude Code 会在 30 天后删除终端和 IDE 里的对话。把下面的内容写进 `~/.claude/settings.json`：

```json
{
  "cleanupPeriodDays": 36500
}
```

这相当于 100 年。千万不要写 `0`：这个值无效。[关于这项设置的更多说明](https://compota334.github.io/relevio/zh-hans/articles/claude-code-deletes-conversations/)。它消除了最常见的原因，但文件仍可能因为 bug、磁盘损坏或文件夹被删而消失。备份就是为此准备的。

## 为什么要加密

对话里装着 Claude 读过的东西：你的代码、命令的输出，有时还有某个文件里的密码。在 `~/.claude` 里，这些全是可直接阅读的明文。把副本放到 Google Drive 或 U 盘上，就等于把这些明文带出了你的电脑，所以要在它离开之前先加密。

## 让备份自动进行

口令需要有人手动输入。要在无人值守时备份，就改用一对密钥。公钥负责加密，只有私钥能解开：

```bash
age-keygen -o claude-backup-key.txt
```

它会打印出公钥，公钥以 `age1` 开头。这一步要在任何同步文件夹和 git 仓库之外执行。把 `claude-backup-key.txt` 存进密码管理器，然后从电脑上删掉它。之后每天用 `cron` 或 `launchd` 运行下面的命令，公钥和文件夹换成你自己的：

```bash
mkdir -p ~/Backups
tar -czf - -C ~/.claude projects | age -r age1yourpublickey -o ~/Backups/claude-chats-$(date +%F).tar.gz.age
```

把目标指向一个 Google Drive、Dropbox 或 Syncthing 已经在同步的文件夹，电脑之外也就有了一份。在 crontab 里要把 `%F` 写成 `\%F`，因为 `%` 在那里有特殊含义。`cron` 和 `launchd` 不会去 Homebrew 装软件的目录里找命令，所以要写 `command -v age` 打印出的完整路径。然后让定时任务跑一次，确认文件确实生成了：这类任务失败时不会通知任何人。

不足之处：每个文件都是一份完整副本，会越积越多。要删掉旧的，并确认最新的那份确实存在。

## 恢复某一个对话

把副本解到一个新文件夹里，不要直接覆盖 `~/.claude`。这个位置要在任何同步文件夹和 git 仓库之外，因为解出来的内容是明文：

```bash
mkdir restored
age -d claude-chats-2026-12-31.tar.gz.age | tar -xzf - -C restored
```

如果用的是密钥对，命令是 `age -d -i claude-backup-key.txt`。然后把文件 `<session-id>.jsonl`（如果有同名文件夹，也一起）复制到 `~/.claude/projects/` 里对应的同一个项目文件夹。在那个项目的目录下运行 `claude --resume <session-id>` 就能打开它。如果不知道是哪一个，可以用 `grep -l 'a phrase you remember' restored/projects/*/*.jsonl` 按你记得的某句话查找。

用完后删掉 `restored`。趁还用不上的时候，先把整个流程演练一遍。从没打开过的备份，能不能用只能靠猜。

## 如果想让工具代劳

我做了 [relevio](https://compota334.github.io/relevio/zh-hans/)，一个免费的 Claude Code 插件。你同意后，它会替你把 30 天的期限调长。你只要说一句“设置加密副本”，它还会：

- 先备份你已有的对话，之后每个会话结束时加入新对话，使用 age，在你的电脑上完成，子智能体和工具结果也包括在内；
- 每个对话单独存一个文件，因此可以只取回其中一个；
- 如果你要求，再发一份副本到你自己的 Google Drive、Dropbox、Backblaze B2 或 S3（通过同步文件夹，或用 `rclone`），连文件名也加密，并检查它是否完整送达；
- 在新电脑上把全部内容恢复回来。

口令和恢复密钥由你在自己的终端里输入一次，别人都没有。两者都丢了，副本就打不开了。这些备份包是普通的 age 文件，不用 relevio 也能打开。

它做不到的事：在旧对话内部搜索、把对话分享给团队，或保存 Codex 和 ZCode 的对话。面向团队，它提供的是另一样东西：每个会话在仓库里留下一份[交接文档](https://compota334.github.io/relevio/zh-hans/articles/claude-code-handoff-template/)。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
