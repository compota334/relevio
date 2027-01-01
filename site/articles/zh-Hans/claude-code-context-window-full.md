<!-- Translated from site/articles/claude-code-context-window-full.md d7802c929947. If they differ, the English one is right. -->
---
title: "Claude Code 上下文已满（Prompt is too long）怎么解决"
published: false
description: "Claude Code 报 Prompt is too long 或 Context limit reached？运行 /compact 或 /clear。本文讲自动压缩为何有时失灵，以及如何避免做到一半撞上限。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/zh-hans/articles/claude-code-context-window-full/
---

输入 `/compact`，然后把消息重发一次。如果还是失败，输入 `/clear`，开始一个全新的对话（之后可以用 `/resume` 找回旧对话）。

解决办法就这些。你的对话加上你附带的内容超过了模型的上下文窗口，所以请求被拒绝了。本页其余部分讲的是：这个办法不奏效时怎么办、自动压缩（auto-compact）为什么没能救场，以及怎样避免在任务做到一半时撞上这个错误。

## 如果 /compact 不管用

这个错误有几种变体，从措辞就能看出你遇到的是哪种情况：

- `Context limit reached · /compact or /clear to continue` 是最常见的情况。压缩或清空即可。
- 同样的消息若以 `auto-compact is off · /config to turn it on` 结尾，表示你的设置里关闭了自动压缩。手动压缩仍然可用。
- `Prompt is too long · automatic compaction failed: <some other error>` 表示压缩已经运行，但撞上了别的问题，比如模型不可用或认证失败。按照[错误参考](https://code.claude.com/docs/en/errors)的说法，在你修好那个错误之前，`/compact` 会一直因为它而失败，所以要先解决消息里点名的错误。
- 如果消息说对话“cannot be compacted”（无法压缩），说明只有一轮问答，前面没有可总结的内容。运行 `/clear`，然后少贴一些文字、缩小附件或减少工具，再重新发送。
- `Input is too long for requested model` 是 Amazon Bedrock 上的同一种错误。

如果你在 Claude 压缩时中断了它，那么什么都没有被压缩。对话原样未动，仍然需要压缩。

## 自动压缩为什么没有触发

自动压缩默认开启，本应在你走到这一步之前就把对话总结好。但有时它并没有触发，这不是你的错觉。已经有公开的问题报告：

- [#66144](https://github.com/anthropics/claude-code/issues/66144)（未关闭，v2.1.168）：上下文达到 100%，没有自动压缩，会话卡住，直到手动执行 `/compact`。报告者说这种情况已经持续了大约 12 个版本，在 `CLAUDE.md` 里写指令也无济于事。
- [#63015](https://github.com/anthropics/claude-code/issues/63015)（未关闭，v2.1.153）：状态栏显示已用 100%，而报告者按 200K 自行统计约为 90%，且没有发生压缩。手动 `/compact` 有效。
- [#46348](https://github.com/anthropics/claude-code/issues/46348)（已关闭，v2.1.100）：贴了一个大附件后反复出现 `Prompt is too long`。报告者推测是一次大段粘贴一步就跳过了阈值。

混乱的一部分原因在于，“100%”可能指两种不同的东西。在本地会话里，状态栏的 `used_percentage` 在自动压缩开启时是相对于自动压缩窗口计算的，关闭时是相对于完整上下文窗口计算的（v2.1.336 之前一律按完整窗口算）。所以 100% 的意思可能是“到了压缩点”，而不是“到了模型上限”。如果两个工具给出的数字不一样，先弄清各自量的是什么，再判断是哪里坏了。

阈值本身因模型而异。[模型配置页面](https://code.claude.com/docs/en/model-config)说，原生支持 1M 窗口的现行模型在接近 400K token 时压缩，而未开启扩展上下文的 Sonnet 4.6 和 Opus 4.6（以及设置了 `CLAUDE_CODE_DISABLE_1M_CONTEXT=1` 的任何模型）在 200K 边界处压缩。你可以用 `/autocompact 500k`、`autoCompactWindow` 设置项、只对单次启动生效的 `claude --autocompact 500k`，或 `CLAUDE_CODE_AUTO_COMPACT_WINDOW` 来调整它。

## 看看是什么占满了窗口

运行 `/context`。它会用彩色网格画出当前用量，建议可以削减什么；如果已经超限，还会告诉你超了多少，例如 `Context exceeds the 200k-token limit by 94k tokens`。

想让这个数字一直显示在眼前，可以用 `/statusline` 设置状态栏。每次更新时它都会收到 `context_window.used_percentage` 和 `context_window.remaining_percentage`（[状态栏文档](https://code.claude.com/docs/en/statusline)）。

## 压缩时保住你需要的部分

直接运行 `/compact`，什么重要由负责总结的模型说了算。其实可以做得更好。以下办法出自[上下文窗口指南](https://code.claude.com/docs/en/context-window)：

1. 告诉它要保留什么：`/compact focus on the auth bug fix`。
2. 只总结对话的一部分：运行 `/rewind`，选一条消息，然后选 **Summarize from here** 或 **Summarize up to here**。
3. 不做任何总结就腾出空间：用 `/mcp disable <name>` 关掉暂时不用的 MCP 服务器，并精简过大的 `CLAUDE.md` 文件（`/context` 会显示哪些占得多）。

要清楚自己会失去什么。压缩之后，Claude Code 会重新加载项目根目录的 `CLAUDE.md` 和自动记忆，并重新读取最多五个最近修改过的文件。其余一切，包括你试过什么、什么失败了、为什么失败，都变成了摘要。另外还有报告称，在长会话中旧的工具结果会被清除，而且完全没有任何压缩提示（[#42542](https://github.com/anthropics/claude-code/issues/42542)）。

## 别再在任务中途撞上限

最烦人的是，它从来不挑好时候。模型看不到自己的上下文用了多少，所以会在 85% 时兴冲冲地开始一次大重构，做到一半空间就用光了。

有效的做法是趁还有余量时主动结束会话。到 80% 左右就不要再开新活，把手头的事收尾。然后让智能体在仓库里写一份简短的交接文件：做完了什么（附提交哈希）、还剩什么以及先后顺序、哪些事为什么还没解决。下一个会话开始时，让它先读这个文件再动代码。一个带着好笔记的新会话，通常胜过一个压缩过的会话。

如果你还希望旧对话日后能用 `claude --resume` 带着完整细节重新打开，就[关闭自动压缩](https://compota334.github.io/relevio/zh-hans/articles/claude-code-disable-auto-compact/)，并[阻止 Claude Code 在 30 天后删除对话记录](https://compota334.github.io/relevio/zh-hans/articles/claude-code-deletes-conversations/)。

## 如果想让工具代劳

手动做上面这些让我烦了，于是我做了 [relevio](https://compota334.github.io/relevio/zh-hans/)，一个免费、开源的 Claude Code 插件。它在智能体第一次调用工具时，以及之后大约每增加 10%，告诉智能体窗口用了多少（已用和剩余的 token 数）。到 80% 时，它把用交接文档收尾的检查清单交给智能体，在 85%、90% 和 95% 时再次提醒，到 99% 时让智能体停下，直到你确认。你同意后，它还会关闭 Claude Code 的三种自动压缩并调大 `cleanupPeriodDays`，也可以恢复原来的值。`/relevio:kickoff` 从最新的交接文档开启下一个会话。

它做不到的事：扩大上下文窗口，或修复上面那些自动压缩的 bug。它只是保证会话是有计划地结束，而不是突然中断。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
