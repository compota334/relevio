<!-- Translated from site/articles/run-several-claude-code-sessions.md 38f16e84b925. If they differ, the English one is right. -->
---
title: "Claude Code 多开：一个项目同时跑多个会话而不乱套"
published: false
description: "在同一项目里并行运行多个 Claude Code 会话：该选哪种方式、怎样用 worktree 让各会话互不干扰，以及如何用一个文件记录整个项目的进展。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/zh-hans/articles/run-several-claude-code-sessions/
---

给每个会话一份自己的仓库副本，和一个它能独立做完的任务：

```bash
claude --worktree login
```

在另一个终端里换个名字再运行一次。每个会话在 `.claude/worktrees/` 下有自己的文件夹和自己的分支，本例中分支名为 `worktree-login`（[文档](https://code.claude.com/docs/en/worktrees)）。两个会话从此不再编辑磁盘上的同一个文件。新分支以远程仓库上主分支的状态为起点，所以会话需要看到的内容要先推送上去。

这样文件是分开了，但当你一天开了四个会话之后，它并不能告诉你项目进展到哪里。为此，在仓库里放一个简短的文件，只由一个会话编辑。两部分做法如下。

## 按工作性质挑选方式

主要是下面几种。Claude Code [自己的对比页面](https://code.claude.com/docs/en/agents)还列出了另外两种用于更大型工作的方式：projects 和 dynamic workflows。

- **子智能体**在一个会话内部工作，返回一份摘要。只关心结果时用它。
- **Agent view**（用 `claude agents` 打开）是一个启动和查看后台会话的界面。默认情况下，每个会话在编辑前会移到自己的 worktree。它是研究预览版。
- **Agent teams** 由一个主导会话把任务分给其他会话。它是实验性功能，默认关闭，并且不会给每个成员单独的 worktree。
- **你自己运行的多个会话**，每个终端或窗口一个，各在一个 worktree 里。协调者是你。

这些方式都比单个会话消耗更多 token。任务相互独立时划算，一个盘根错节的任务则很少划算。

## 切分任务，让会话之间不必互相等待

当你能对一个任务说清以下三点时，它就适合单独开一个会话：

- 做完是什么样子，并且能够检验：某个测试通过、某个页面能加载。
- 它可以改哪些文件夹。
- 哪些东西不许碰，或动之前必须先问。

如果两个任务需要改同一个文件，它们其实是一个任务，或者必须一前一后。如果某个会话需要知道另一个会话的发现，就给这个发现一个落笔的地方。

## 用一个文件写明项目进展到哪里

新会话不知道其他会话学到了什么。你可以重新打开旧对话，但没人会为了弄清还剩什么而去读四个对话。把下面的内容贴进 `docs/STATE.md`，提交它，并保持简短：

```text
## Now
目标：<这周在做什么>
负责人：<唯一编辑本文件的那个会话>

## Open work
| 编号 | 内容 | 分支 | 下一步 |
|---|---|---|---|

## Waiting for me
| 编号 | 问题 | 你会怎么做 |
|---|---|---|

## Decided
| 决定 | 时间 | 原因 |
|---|---|---|
```

三条规则让它保持有用：

1. **只由一个会话来写**。其他会话把需要改动的内容写在结束时留下的笔记里。两个写作者就会出现两个版本，而且哪个都不对。
2. **只写当前成立的事**。做完的就删掉。历史由 git 和笔记保存。
3. **不写 git 本来就知道的事**。“尚未合并”一小时后可能就不成立了。去问 git。

然后每个会话都这样开场：“开始之前先读 docs/STATE.md 和你所在分支的最新笔记。”每个 worktree 都有这个文件的一份副本，新旧程度与其分支一致，所以以 main 上的版本为准。

薄弱环节在第 2 条。这类文件会在不知不觉中过时：某一行对应的分支上周就合并了，某个问题你早已回答。智能体读到了会信以为真。每次打开都要检查一下。

## 把问题攒起来

会话一多，最后它们都在等你。告诉每个会话不要一遇到疑问就停：选可以撤销的做法，把问题连同建议记下来，然后继续。之后你一次性全部回答，不必在窗口之间来回跳。

## 合并之前

一次合并一个分支，每合并一个就跑一次测试。两个分支可能各自通过，合在一起却失败，而且没有任何冲突：一个改了某个函数的名字，另一个新增了一处对旧名字的调用。

想让下一个会话开好头，就在关闭每个会话前让它写一份[交接文档](https://compota334.github.io/relevio/zh-hans/articles/claude-code-handoff-template/)。

## 不想手动做的话

我做了 [relevio](https://compota334.github.io/relevio/zh-hans/)，一个免费的 Claude Code 插件，因为我自己的状态文件总是过时。关闭会话时，智能体写一份交接文档并提交到仓库。团队模式增加一个像上面那样的 `docs/STATE.md`。当用 `/relevio:kickoff` 开启会话时，relevio 会指出其中哪些内容落后了：已经合并的分支、已经过去的日期、负责会话尚未吸收的交接文档。它看不出两个决定是否相互矛盾，也不启动或指挥智能体：那要用上面任一种方式。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

然后开一个新会话，说“打开团队模式”。如果你已经按上文建了 `docs/STATE.md`，先给它改名，比如改为 `docs/STATE-old.md`，再让智能体把其中的行抄到新文件里：relevio 不会改动不是它写的文件。
