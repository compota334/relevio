<!-- Translated from site/articles/claude-code-deletes-conversations.md 86c17428e01e. If they differ, the English one is right. -->
---
title: "Claude Code 30 天后自动删除对话记录：改一行设置就能阻止"
published: false
description: "claude --resume 找不到以前的旧会话？Claude Code 默认在 30 天后删除对话记录。本文讲改哪一行设置阻止删除，以及这个办法管不到什么。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/zh-hans/articles/claude-code-deletes-conversations/
---

如果 `claude --resume` 里再也看不到上个月的某个对话，那是被 Claude Code 删掉了。默认情况下，它会删除所有超过 30 天的对话记录，由 `cleanupPeriodDays` 设置项控制。要阻止它，把下面的内容加进 `~/.claude/settings.json`（文件不存在就新建）：

```json
{
  "cleanupPeriodDays": 36500
}
```

这相当于 100 年。如果文件里已经有其他键，保持不动，只加上这一个。

有几处容易踩坑：

1. **必须写在用户级设置里**，而不是某个项目的 `.claude/settings.json`。清理会扫过这台机器上的所有项目，只在一个项目里设置，其他项目照样没有保护。
2. **用普通的整数**。不要写成带引号的 `"30"`，也不要用小数。`0` 会被当作无效值拒绝。
3. **如果 Claude Code 由公司统一管理，以公司的值为准**。写在 `managed-settings.json` 里或从管理后台下发的 `cleanupPeriodDays`，会覆盖你自己文件里的设置。

自 Claude Code v2.1.248 起，在 Claude 桌面应用里发起或最后一次继续的会话，无论多久都会保留。有风险的是终端和 IDE 会话。

## 为什么会这样

每个对话都是 `~/.claude/projects/<project>/` 下的一个 `.jsonl` 文件。一个清理步骤会删掉早于 `cleanupPeriodDays` 的文件。它不询问、不警告，也没有回收站。文件一旦没了，`--resume` 就无从打开。

如果只是问了五分钟的小问题，无所谓。但如果是你和智能体花了一下午才弄清某个模块为什么这样设计的那次会话，这就意味着那些推理过程会在一个月后悄无声息地过期。

查看现在还剩什么：

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

如果里面没有比一个月早很多的内容，说明清理一直在正常执行。

## 如果对话已经没了

改设置什么也找不回来。唯一真正的机会，是在文件被删之前做过的 `~/.claude/projects` 备份（Time Machine、磁盘快照、同步文件夹）。我另写了一篇：[如何找到备份并恢复](https://compota334.github.io/relevio/zh-hans/articles/recover-deleted-claude-code-conversations/)。

## 这项设置并非万无一失

这个办法能阻止例行的 30 天删除，但不能覆盖所有情况：仍未关闭的 [anthropics/claude-code#41458](https://github.com/anthropics/claude-code/issues/41458) 报告称，即使把值设为 36500 或更高，对话记录还是被删了，似乎与更新和重启有关。

所以，如果某个对话真的重要，就在 `~/.claude/projects` 之外另存一份。Claude Code 的清理从不碰别处。

## 一个相关的陷阱：自动压缩

保住了对话记录，里面还得有细节才有用。当对话填满上下文窗口时，Claude Code 的自动压缩（auto-compact）会用一段摘要替换它，你试过什么、什么失败了、为什么选了某个方案，都会从中消失。自动压缩共有三种（`autoCompactEnabled`、`precomputeCompactionEnabled` 和 `idleCompaction`），三项都设为 `false` 才能全部关闭。[详细说明以及替代做法](https://compota334.github.io/relevio/zh-hans/articles/claude-code-disable-auto-compact/)。

## 不想手动打理的话

我总是这样丢失会话，于是做了 [relevio](https://compota334.github.io/relevio/zh-hans/)，一个免费、开源的 Claude Code 插件。它在第一个会话里会先问你；你同意后，它才把 `cleanupPeriodDays` 设为 36500 并关闭三种压缩，也可以恢复原来的值。它还让智能体在每个会话结束时在你的仓库里留一份带日期的交接文档，下一个会话会先读它；另外，它可以把每个对话加密另存一份到 `~/.claude` 之外，恢复之后 `claude --resume` 就能重新打开。

它做不到的事：覆盖你所在组织在托管设置里指定的值，或找回在你设置加密备份之前就已删除的对话。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

不管用不用插件，现在就去改这项设置。你最早的那些对话已经在 30 天倒计时里了。
