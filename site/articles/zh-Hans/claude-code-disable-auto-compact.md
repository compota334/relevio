<!-- Translated from site/articles/claude-code-disable-auto-compact.md ca74cc852bbd. If they differ, the English one is right. -->
---
title: "如何关闭 Claude Code 自动压缩 auto-compact（三项设置都要关）"
published: false
description: "Claude Code 的自动压缩（auto-compact）有三种，不止一种。本文给出把它们全部关闭的三项设置、该写在哪个文件，以及关掉之后会有什么后果。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/zh-hans/articles/claude-code-disable-auto-compact/
---

把下面的内容写进 `~/.claude/settings.json`，和原有的键放在一起：

```json
{
  "autoCompactEnabled": false,
  "precomputeCompactionEnabled": false,
  "idleCompaction": false
}
```

这个文件对你机器上的所有项目生效。如果只想对某个仓库生效，改用该项目的 `.claude/settings.json`；如果把这个文件提交进仓库，每个克隆仓库的人都会得到同样的行为。

手动输入 `/compact` 仍然有效。这些键只是不让 Claude Code 自作主张地压缩。

## 为什么是三个键而不是一个

你能搜到的回答大多只提 `autoCompactEnabled`。在当前版本里，只关这一项就够了：关闭后，三种压缩 Claude Code 都不会做（我在 v2.1.316 上核实过）。我把另外两项也一起关掉，这样即使有人重新打开第一项，它们仍然是关闭的。这三种默认全部开启：

- `autoCompactEnabled`：上下文窗口填满时总结对话。
- `precomputeCompactionEnabled`：在用到之前，先在后台写好摘要。如果你见过“Compacted using a summary written while you were away”，说的就是它。
- `idleCompaction`（自 v2.1.290 起）：长对话闲置约一小时后，在提示缓存过期前不久对它进行压缩。表现为“Compacted while idle”。

如果你的 Claude Code 版本较旧、不认识其中某个键，也照样加上。旧版本会忽略不认识的键，先写在那里，日后更新就不会悄悄重新开始压缩。

## 你要付出的代价

关闭压缩后，填满上下文窗口的会话会以错误停止。不会有谁把它总结一下再接着跑。这就是交换条件：你保住了完整对话，同时也失去了安全网。

麻烦在于，模型看不到自己的窗口用了多少。你可以在状态栏里看到，它却不能，所以它会在 85% 时兴冲冲地开始大规模重构，做到一半空间用尽，结果会话就停在一处只改了一半的改动上。

把这些键设为 `false`，也不保证长会话能保留每一个细节。有报告称，长会话中旧的工具结果会被一种不受这些设置控制的机制清除（[anthropics/claude-code#42542](https://github.com/anthropics/claude-code/issues/42542)）。

## 自己主动结束会话

所以，代替自动压缩的办法是：在撞上限之前停下来，给下一个会话留一份笔记。

1. 用到 80% 左右就不要再开新活，把手头的事推进到一个说得通的状态。
2. 让智能体写交接文档：做完了什么（附提交哈希）、还有什么待办以及先后顺序、哪些事为什么还没解决。存成仓库里一个带日期的文件，让它跟着代码走。
3. 开启下一个会话时，让智能体先读这个文件，再碰代码。

旧对话仍完整地留在磁盘上，你可以用 `claude --resume` 重新打开，问它当时为什么那样做。这一点只在 Claude Code 删掉它之前成立：默认情况下，超过 30 天的对话会被删除，由 `cleanupPeriodDays` 控制（[如何阻止](https://compota334.github.io/relevio/zh-hans/articles/claude-code-deletes-conversations/)）。

## 如果想让工具帮你配好

我写了 [relevio](https://compota334.github.io/relevio/zh-hans/)，一个免费、开源的 Claude Code 插件，让上面这些步骤成为默认做法。你同意后，它把三个键设为 `false` 并调大 `cleanupPeriodDays`，也可以恢复原来的值。它大约每 10% 以 token 数向智能体报告一次上下文用量，到 80% 时给它用交接文档收尾的检查清单。`/relevio:handoff` 写一份交接文档，`/relevio:kickoff` 从最新的那份开启下一个会话。另外还有可选的加密备份，在 `~/.claude` 之外为每个对话保留一份副本。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

它并不会让窗口变大：如果智能体无视提醒继续往前冲，会话照样以错误结束。它改变的是，提前停下变成了惯例，而不是需要你记着的事。
