<!-- Translated from site/articles/continue-claude-code-session-next-day.md fe0e4d8c6575. If they differ, the English one is right. -->
---
title: "Claude Code 第二天怎么继续昨天的会话（以及何时不该继续）"
published: false
description: "claude --continue 打开最近一次会话，claude --resume 让你从列表挑选。本文讲它们能恢复什么、会丢什么，以及第二天更好的开工方式。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/zh-hans/articles/continue-claude-code-session-next-day/
---

在同一个项目目录下打开终端，运行：

```bash
claude --continue
```

它会重新打开该目录里最近的一个对话。如果昨天那个会话不是最后一个，改用 `claude --resume`，从列表里挑。

通常这样就够了。本页其余部分讲的是它不奏效的情况，以及为什么做跨越多天的工作时，你可能根本不该重新打开旧会话。

## 如果 --continue 打开了错误的会话，或什么都没打开

有几处容易踩坑，依据都来自[会话文档](https://code.claude.com/docs/en/sessions)和 [CLI 参考](https://code.claude.com/docs/en/cli-reference)：

- **目录不对**。`--continue`（或 `-c`）只查找你当前所在目录的会话。
- **上一次运行的是脚本**。`--continue` 会跳过用 `claude -p` 或 Agent SDK 创建的会话。这类会话要用 `claude --resume <session-id>`。
- **你已经在 Claude Code 里面**。输入 `/resume`（别名 `/continue`）即可不退出就切换会话。
- **对话记录已经没了**。对话记录位于 `~/.claude/projects/<project>/<session-id>.jsonl`，超过 `cleanupPeriodDays`（默认 30 天）就会删除（[详情](https://code.claude.com/docs/en/sessions#where-transcripts-are-stored)）。过了这个期限就没有东西可恢复了。调大这项设置只需改一行（[如何阻止删除](https://compota334.github.io/relevio/zh-hans/articles/claude-code-deletes-conversations/)）。

想让明天省事一点，就给会话起个名字。启动时用 `claude -n auth-refactor`，或在会话中途运行 `/rename auth-refactor`（[命令参考](https://code.claude.com/docs/en/commands)）。之后：

```bash
claude --resume auth-refactor
```

如果想换一种做法又不影响原对话，`claude --continue --fork-session` 会以新的会话 ID 恢复它。

## 哪些能回来，哪些回不来

恢复会话会加载对话历史（消息、工具调用及其结果）、模型，在终端里多数情况下还包括权限模式（[恢复的会话会还原什么](https://code.claude.com/docs/en/sessions#what-a-resumed-session-restores)）。

有些启动参数不会恢复，例如 `--mcp-config`、`--add-dir`、`--settings` 和 `--allowedTools`，需要重新传入。后台的 Bash 任务和监控任务也不会回来。

另外，如果会话被压缩过，打开时会停在一行 `Conversation compacted` 处。被总结掉的内容不会再加载。有用的部分往往正是进了那段摘要：试过什么、什么失败了、为什么选这个方案而不是那个（[如何关闭自动压缩](https://compota334.github.io/relevio/zh-hans/articles/claude-code-disable-auto-compact/)）。

## 为什么不宜在长会话里接着开工

一个在上下文窗口接近顶部时结束的会话，恢复时也接近顶部。全部重新加载要花成本，之后留给今天任务的空间又所剩无几。文档甚至提到，在 Pro、Max 和 Ultra 套餐上，长时间中断后恢复一个长对话时，可能弹出“Resume this conversation?”对话框，并估计这会用掉你 5 小时用量限额中的多少。

所以：想向旧会话问点什么时（“当时为什么放弃了队列方案？”），就恢复它。要做新工作，则开一个新会话，给它一份简短的现状书面摘要。

## 跨天传递上下文的两类文件

每个会话都从空白的上下文窗口开始。哪些内容需要延续下去，[记忆文档](https://code.claude.com/docs/en/memory)的建议是写进 `CLAUDE.md`。把你知道的东西分成两类：

**下个月仍然成立的事实**放进 `CLAUDE.md`（位于 `./CLAUDE.md` 或 `./.claude/CLAUDE.md`）：构建和测试命令、代码约定、架构决定。文档建议控制在大约 200 行以内。`/init` 生成它，`/memory` 编辑它。

**今天工作进展到哪里**放进带日期的笔记，例如 `docs/handoff/2026-12-03_retry-logic.md`。“迁移写了一半，重试测试仍然失败，队列方案因为顺序问题被否决”这样的话今天成立，下周就错了。写进 `CLAUDE.md`，它会被加载到以后的每个会话里。

把交接文档提交进仓库。这样它们跟着代码走，不受 `~/.claude` 变动的影响。不要覆盖旧的；从最新的那份开始，其余都是历史。

## 交接文档里写什么

趁会话还没关、Claude 脑子里什么都还在的时候写。让它覆盖以下几点：

1. 在做什么、为什么，两三句话。
2. 做完了什么，附提交哈希，好让下一个会话对照 `git log` 核实，而不是盲信笔记。
3. 动过哪些文件。
4. 费了不少力气才得到的经验，只写这类。
5. 待办工作，下一步排最前。
6. 每个未结事项为什么还没结。
7. git 看不出来的一切：正在运行的服务、哪个环境是事实来源、可以续跑的长任务。

第 6 项最省时间。“重试修复待办”等于什么都没告诉下一个会话。“显而易见的修法会破坏幂等性，因为 webhook 可能到达两次”能让它免于吃一番苦头才重新发现。重读一个文件很便宜，把三条死胡同重走一遍可不便宜。

第二天早上开一个新会话，第一条消息写：“动任何代码之前，先读 `docs/handoff/` 里最新的交接文档。”昨天的对话仍在，有问题可以用 `claude --resume` 去问。

截至本文撰写时，还没有内置的交接功能。相关请求是 2025 年 11 月提出的 [anthropics/claude-code#11455](https://github.com/anthropics/claude-code/issues/11455)，标题为“Session Handoff / Continuity Support”。

## 不想手动做的话

我写了 [relevio](https://compota334.github.io/relevio/zh-hans/)，一个免费、开源的 Claude Code 插件，让这套流程自动进行。它做这些事：

- 大约每 10% 以 token 数告诉智能体上下文窗口用了多少，到 80% 时给它用交接文档结束会话的检查清单。
- 把交接文档写到 `docs/handoff/YYYY-MM-DD_<short-title>.md`，并为全部交接文档生成索引。
- `/relevio:kickoff` 从你当前分支最新的交接文档开启会话；`/relevio:handoff` 写一份交接文档。
- 每份交接文档记录其对话的 `claude --resume <session-id>` 命令，`/relevio:revisit <topic>` 帮你找到旧会话。
- 让智能体在结束前停掉它的子智能体、定时器和后台任务，或把你希望保留的写进交接文档。在 Linux 上，它还会指出已关闭的会话遗留下的仍在运行的进程。
- 关闭 Claude Code 的三种自动压缩，把 `cleanupPeriodDays` 调到 36500，并可选地为每个对话保留一份加密副本。

它不改变 `--resume` 恢复的内容，交接文档仍由智能体来写，所以质量取决于那个会话掌握了多少。Relevio 增加的是时机和固定流程：提醒在还有余地写的时候到来。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
