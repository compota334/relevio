<!-- Translated from site/articles/claude-code-session-memory-tools-compared.md 1a860a2d724f. If they differ, the English one is right. -->
---
title: "Claude Code 跨会话记忆怎么办：8 款记忆与交接工具对比"
published: false
description: "Claude Code 换个会话就全忘了。本文对比八款解决办法，从内置自动记忆、claude-mem 到交接文档插件，帮你挑出适合自己场景的一款。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/zh-hans/articles/claude-code-session-memory-tools-compared/
---

每个新的 Claude Code 会话，都从一个空白的上下文窗口开始。解决这个问题的工具分两类。记忆类工具在你干活时记录发生的事，并自动加载回来：Claude Code 内置的自动记忆、claude-mem 和 claude-remember。交接类工具让智能体在会话结束时写一份笔记，下一个会话从它开始：claude-handoff、cc-handoff、auto-handoff、handover 和 relevio。

如果你只想让它自己记住、完全不用操心，选记忆类。如果你更希望在每个会话交界处有一份可读、可核对、可修改的笔记，选交接类。

按场景的简明结论：

- 零配置，主要是想让个人偏好和项目规则不丢：CLAUDE.md 加自动记忆，Claude Code 里已经有了。
- 要自动记录并能搜索，而且你还用 Codex、Cursor 或 OpenCode：claude-mem。
- 要自动生成每日摘要并存在项目文件夹里：claude-remember。
- 要一个还能替你开启下一个会话的 `/handoff` 命令：claude-handoff。
- 交接文档放在仓库之外，只在你要求时加载：cc-handoff。
- 你经常中途走开：auto-handoff 在闲置 50 分钟后自动写一份。
- 只要一份持续累积经验和死胡同的文档：handover。
- 每个会话一份提交进 git 的交接文档，团队里每个分支各走一条线，并关闭压缩和 30 天删除：relevio。

八款工具并排比较：

| 工具 | 笔记由谁写、何时写 | 存在哪里 |
|---|---|---|
| **CLAUDE.md 和自动记忆** | 前者你写；后者 Claude 在工作中写 | 仓库里，以及 `~/.claude/projects/<project>/memory/` |
| **claude-mem** | 第二个智能体，边干活边记 | 数据库 `~/.claude-mem/claude-mem.db` |
| **claude-remember** | Haiku，按日摘要 | 项目里的 `.remember/` |
| **claude-handoff** | 智能体，在你输入 `/handoff` 时 | `~/.claude/projects/<encoded-cwd>/memory/` |
| **cc-handoff** | 智能体，在你输入 `/handoff` 时 | `~/.claude/handoffs/<project>/` |
| **auto-handoff** | 智能体，闲置 50 分钟后 | `docs/handoffs/`，不提交 |
| **handover** | 智能体，在你输入 `/handover` 时 | 单个文件 `.claude/handover.md` |
| **Relevio** | 智能体，会话结束时 | `docs/handoff/`，提交进 git |

利益声明：relevio 是我做的。为求公平，下面每段介绍都出自各工具自己的 README 或文档，查阅日期为 2026 年 12 月 3 日（relevio 部分更新于 12 月 30 日）。star 数取自 GitHub API，时间为 2026 年 12 月。

## 内置功能：CLAUDE.md 和自动记忆

Claude Code 自带两套机制（[文档](https://code.claude.com/docs/en/memory)）。CLAUDE.md 存放你写的指令：`~/.claude/CLAUDE.md` 用于你的所有项目，`./CLAUDE.md` 用于单个项目并通过 git 共享。每个会话都会加载。

自动记忆存放 Claude 根据你的纠正和偏好自己写的笔记。它位于 `~/.claude/projects/<project>/memory/`，只留在你的机器上，并由同一仓库的所有 worktree 共享。会话开始时加载 `MEMORY.md` 的前 200 行或 25KB。本地会话默认开启；用 `/memory` 开关，或设置 `autoMemoryEnabled: false`。

无需安装任何东西，可以和下面任何工具一起用。它是为记录关于你和项目的长期事实而设计的，而不是为了回答“昨天做到哪儿了”。

## claude-mem

这一组里的重量级选手，有 121,580 个 star。按它自己的说法，它“在智能体旁边运行第二个智能体，趁前者干活时做笔记”（[README](https://github.com/thedotmack/claude-mem)）。hooks 把每次工具调用交给本地 worker，一个观察者把这些活动转成观察记录，智能体通过 MCP 工具和 mem-search 技能检索它们。新会话会拿到相关观察记录的精简索引，需要时再取详情。记忆注入从项目里的第二个会话开始。

存储用的是位于 `~/.claude-mem/claude-mem.db` 的 SQLite，由 Chroma 在关键词搜索之上增加语义搜索。云同步需主动开启。匿名使用统计默认开启，可以关闭，安装前值得了解这一点。

安装用 `npx claude-mem install`，或先 `/plugin marketplace add thedotmack/claude-mem` 再 `/plugin install claude-mem`。观察者可以运行在托管服务（30 天试用）、你自己的 OpenRouter 或 Gemini 密钥，或你的 Anthropic 套餐上。它也支持 Codex、Cursor、OpenCode 等智能体。Apache-2.0 许可证。

## claude-remember

自动保存会话，经 Haiku 压缩成分层的每日摘要，再由一个 SessionStart hook 在你不必开口的情况下加载回来（[README](https://github.com/Digital-Process-Tools/claude-remember)）。文件位于项目内的 `.remember/`（外部存储模式下为 `~/.remember/<slug>/`）：`remember.md` 是上一个会话留下的笔记，其后是 `now.md`、`today-*.md`、`recent.md` 和 `archive.md`。

安装：先 `/plugin marketplace add Digital-Process-Tools/claude-marketplace`，再 `/plugin install remember@dpt-plugins`。需要 Python 3.9+、`jq` 以及可访问 Haiku 的 Claude CLI；README 估计每次保存会话的费用低于 0.01 美元。许可证是自定义的“Community License”，按其 LICENSE 文件，个人、教育和企业内部业务用途免费，如果这点对你重要请自行阅读。219 个 star。

## claude-handoff (392fyc)

一个 `/handoff` 技能，把对话变成一份自成一体的“Starting Prompt”（[README](https://github.com/392fyc/claude-handoff)）。它把内容保存到自动记忆文件夹里的 `~/.claude/projects/<encoded-cwd>/memory/session-handoff.md`。它可以打开一个运行 `claude` 的新终端标签页，由一个 SessionStart hook 在那里注入交接内容。只有当你输入 `/handoff` 时它才运行。

安装：先 `claude plugin marketplace add 392fyc/claude-handoff`，再 `claude plugin install claude-handoff@claude-handoff`。需要 Python 3.8+，只用标准库。MIT 许可证。

## cc-handoff (rhuss)

`/handoff` 写一份叙述式文档，分五节：Session Summary、Key Decisions、Unfinished Work、Context & Gotchas 和 Next Steps（[README](https://github.com/rhuss/cc-handoff)）。交接文档放在 `~/.claude/handoffs/<project>/`，带 YAML 前置元数据（项目、时间戳、分支、摘要），因此不会进入你的仓库。会话开始时，一个 hook 告诉你有多少份待处理，你说“load handoff”或“load latest handoff”。已加载的会移到 `consumed/`；保留上限可配置。

安装方法是克隆仓库后运行 `make install`。Apache-2.0 许可证。

## auto-handoff (obie)

它解决一个特定问题：你走开了，会话就凉了。闲置 50 分钟后，趁一小时有效期的提示缓存还没过期，它运行一条交接命令（[README](https://github.com/obie/auto-handoff)）。自带的技能写出 `docs/handoffs/<timestamp>-<slug>.md`（目标、状态、决定、死胡同、文件、下一步、未决问题），并且不提交任何东西。闲置时长和命令都可配置，因此也可以让它触发另一个工具的交接命令。

安装：先 `/plugin marketplace add obie/auto-handoff`，再 `/plugin install auto-handoff@auto-handoff`。它使用 function hooks 插件 API，README 称该 API 处于抢先体验阶段。MIT 许可证，106 个 star。

## handover (marcj)

handover 不是每个会话一个文件，而是维护一份持续更新的文档 `.claude/handover.md`，累积经验、死胡同和一份逐代记录（[README](https://github.com/marcj/handover)）。你在上下文用到 80% 左右时运行 `/handover`；每次运行还会做一个 WIP 提交。如果某个会话没写就关掉了，`/takeover` 可以补救。另有一个可选的状态栏显示上下文用量。下一个智能体在你让它读 `.claude/handover.md` 时开始工作，该文件包含一份初始化清单。

安装方法是让 Claude 从仓库安装它，或把技能文件复制到 `.claude/skills/`。按 README 所述，为 MIT 许可证。

## Relevio

这是我自己的，阅读时请把这一点考虑进去（[README](https://github.com/compota334/relevio)）。每个会话以一份书面交接文档结束，每个会话一个带日期的文件，放在 `docs/handoff/`，提交进 git。文件头（日期、分支、提交范围、涉及区域、`claude --resume` 命令）由 git 计算得出，而不是模型写的；另有一个自动生成、不进入你提交的索引，列出每个分支上的每份交接文档。

你同意后，它还会改动 Claude Code 的两项默认行为：把 `cleanupPeriodDays` 设为 36500，使对话不会在 30 天后被删除；并关闭三种自动压缩。它大约每 10% 以 token 数告诉智能体一次上下文用量，收尾检查清单在 80% 时送达。可选的加密备份功能在 `~/.relevio/` 里为每个对话保存一份 age 加密副本。

开始时，`/relevio:kickoff` 读取你当前分支最新的交接文档并接着做，只有当你上次的工作留在另一个分支上时，才询问要继续哪个分支。在团队里，每个分支各成一线（[团队使用](https://github.com/compota334/relevio/blob/main/docs/teams.md)）。可在 Linux、macOS 和 Windows 上运行；需要 git 仓库。除 Claude Code 外，它也支持 ZCode，对 Codex 的支持为实验性。MIT 许可证。

## 什么时候不该选 relevio

- 你想搜索过去的会话。Relevio 没有语义搜索或全文搜索；`/relevio:revisit` 通过交接文档索引查找会话。claude-mem 有关键词和语义搜索。
- 你想要不用管、自动写好的记忆。Relevio 只在会话结束时写交接文档，触发条件是你开口要求，或 80% 提醒促使智能体去写。自动记忆、claude-mem 和 claude-remember 则是边做边记。
- 你的工作目录不是 git 仓库。Relevio 的交接文档存在 git 里。
- 你希望长会话自己一直跑下去。Relevio 建议关闭压缩；关闭后，填满窗口的会话会停下来，而不是被总结（[原因](https://compota334.github.io/relevio/zh-hans/articles/claude-code-disable-auto-compact/)）。
- 你用 Cursor、OpenCode 或 Claude Code 与 ZCode 之外的其他智能体。Relevio 对 Codex 的支持是实验性的：在 Linux 上的真实 Codex 里用模拟模型试过，尚未用于日常工作，而且加密备份不保存 Codex 的对话。claude-mem 覆盖 Codex、Cursor、OpenCode 等。

## 组合使用

这些工具并不互斥。CLAUDE.md 可以和任何一款搭配，auto-handoff 可以触发另一个插件的交接命令。无论选哪款，都要确认你的旧对话能躲过 Claude Code 默认的 30 天清理（[详情](https://compota334.github.io/relevio/zh-hans/articles/claude-code-deletes-conversations/)）。

试用 relevio：

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
