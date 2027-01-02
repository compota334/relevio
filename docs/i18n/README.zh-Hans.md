<!-- Translated from README.md 6bb589c0e289. If they differ, the English one is right. -->
# <picture><source media="(prefers-color-scheme: dark)" srcset="../assets/logo-dark.svg"><img src="../assets/logo-light.svg" alt="relevio" height="52"></picture>

**Claude Code 的共享记忆**。每个会话结束时，智能体把做完了什么、还剩什么、为什么，写在你的仓库里。下一个会话从这里接着做：可以是你的会话、队友的会话，或另一个智能体的会话。当两个分支改动了同样的文件时，relevio 还会提醒你；它也会保存每一段对话，还可以做只有你能打开的加密备份。

[English](../../README.md) · [Español](README.es.md) · [Português](README.pt-BR.md) · 简体中文 · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Українська](README.uk.md)

[![Tests](https://github.com/compota334/relevio/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/compota334/relevio/actions/workflows/test.yml) [![Latest release](https://img.shields.io/github/v/release/compota334/relevio)](https://github.com/compota334/relevio/releases/latest) [![License: MIT](https://img.shields.io/github/license/compota334/relevio)](../../LICENSE)

![一段真实的 Claude Code 会话：Relevio 先介绍自己，/kickoff 读取上一个会话留下的笔记并修好第一项待办，面板再提出三个按一个键就能回答的问题](../assets/demo.gif)

## 为什么需要它

| 现在 | 用了 relevio |
|---|---|
| 每个会话开始时都不知道上一个停在哪里，你得重新讲一遍 | 它读取上一个会话留下的记录，告诉你事情进展到哪里了 |
| 长对话被一段摘要替换，之前约定好的事就丢了 | 你同意一次，之后就不会自动做任何摘要。在对话写满之前，智能体把重要的内容写下来，你打开一个新会话，从那里接着做 |
| Claude Code 会在 30 天后删除在终端里进行的对话 | 你同意一次，这种删除就会被关掉。如果因为某个 bug 或磁盘损坏，还是丢了对话，加密备份可以把它找回来 |
| 两个人或两个智能体在彼此不知情的情况下改了同样的文件 | 第一次编辑之前，智能体会查找有提交改动了这些文件的其他分支，并告诉你 |
| 你一走开，智能体遇到第一个问题就停下了 | 它继续做能做的事，把要问你的问题集中留给你 |

## 你能得到什么

- **每个会话一份交接文档。** 就是那份记录：做完了什么、还剩什么、你做了哪些决定、哪些事不要再试。由实际干活的智能体来写，而不是让另一个模型去总结。你可以像对待任何文件一样阅读和修改它。做完时说一句“写交接文档”，或者让 relevio 在对话用到上限的约 80% 时要求写。
- **每一段对话都保留。** 几周后你仍可以重新打开旧对话，问它当时为什么那样做。`/relevio:revisit` 按主题帮你找到它。
- **聊天记录的加密备份**（可选）。说一句“设置加密副本”。它先备份你已有的对话，之后每个会话结束时把新对话加进去。所有内容都在你的电脑上加密。要不要再存一份到你自己的 Google Drive、Dropbox、Backblaze B2 或 S3（通过一个同步文件夹，或用免费程序 `rclone`）由你决定，连文件名也是加密的；换了新电脑，也能把它们全部拿回来。一共有两把密钥，只有你有：一个口令（passphrase）和一个恢复密钥。如果两把都丢了，没有任何人能打开备份。[工作原理](../archive.md)。
- **项目里的每个人共用一份历史。** 交接文档和代码一起存在 git 里。你的交接文档推送之后，队友就能从你会话停下的地方接着做。想看看板时说一声，就能看到每个有交接文档的未合并分支：谁在做、做什么、进展到哪里。“改了同样文件”的提醒看得到这台电脑上的提交，以及已经推送的提交。它看不到没有提交的工作，看不到队友没有推送的提交，也看不到同一个分支上的两个智能体。[多人使用](../teams.md)。
- **你离开后，工作继续。** 说一句“我先走了，你自己继续”。智能体不会获得任何新权限，所以遇到需要向你请求的权限时，它仍可能停下来。
- **由一个智能体带领其他智能体**（团队模式）。 再加一个文件，写明整个项目进展到哪里：哪些事还没完成、由谁带领、做了哪些决定、哪些事在等你。哪些行已经过时，relevio 会告诉你。这里的“团队”指的是智能体，不是人。[两种工作方式](#两种工作方式)。
- **智能体知道自己还剩多少空间。** 它自己看不到这一点。Relevio 会告诉它，免得它开始一件大事，却没有足够的空间做完。

## 交接文档长什么样

下面是本项目里真实的几行内容，有删减，并译成了中文：

> **待办，按顺序**
> 1. 没有 GitHub 远程仓库的项目：第一次 `/kickoff` 会停下来，询问哪个是主分支。这会改变之前的一个决定，动手之前先问。
>
> **不要再试，以及原因**
> - 在失败原因里放 URL：消息会在 150 个字符处截断，URL 不可能完整显示。

你可以阅读它、修改它，也可以像对待其他文件一样，在 pull request 里评审它。

## 哪些会共享、哪些只属于你

| | 存在哪里 | 谁能读 | 是否加密 |
|---|---|---|---|
| **交接文档和项目状态** | 在你的仓库里：`docs/handoff/` 和 `docs/STATE.md` | 任何能读这个仓库的人。**公开仓库里，就是所有人** | 否 |
| **完整对话** | 在你的电脑上，Claude Code 保存它们的位置 | 你 | 否 |
| **加密备份**（可选） | 在你的电脑上，如果你愿意，也在你自己的云盘里 | 只有持有你密钥的人 | 是。在你的电脑上，有一份记录文件夹名称和大小的清单没有加密 |

Relevio 不会在人与人之间共享对话：队友拿到的是交接文档（其中可能引用你做决定时说的话），而不是聊天记录。它没有服务器，也不需要账号，不会把你的代码和对话发给任何人。默认情况下，它联网只是为了：从你自己的远程仓库 fetch、查看有没有新版本，以及为每个版本下载一次它的程序。[了解更多](faq.zh-Hans.md#它会把我的代码或对话发送到别处吗)。

## 快速开始

**你需要**：Linux、macOS 或 Windows，以及一个本身就是 git 仓库的项目（运行 `git init` 即可创建仓库）。Windows 上还需要 [Git for Windows](https://git-scm.com/downloads/win)，Linux 上还需要 `curl`。

**最简单的办法：** 把下面这段话粘贴给 Claude Code，让它替你安装：

```text
替我安装 relevio 插件。运行：claude plugin marketplace add compota334/relevio
然后运行：claude plugin install relevio@relevio
如果当前文件夹不是 git 仓库，向我解释什么是 git 仓库，并提出帮我把它变成一个。
```

**或者一步一步来：**

1. 在 Claude Code 里输入：

   ```
   /plugin marketplace add compota334/relevio
   /plugin install relevio@relevio
   ```

2. 打开一个**新会话**，打声招呼。Relevio 会用你的语言介绍自己：这个项目里已经启用了什么，其余功能要说什么才能打开。
3. 照常工作。做完之后，说一句“写交接文档”。下次用 `/relevio:kickoff` 打开会话，就会从那里继续。

对大多数项目来说，这样就够了。如果你的项目没有远程仓库，智能体会问一次哪个是主分支。想在某个仓库里和其他人共用 relevio，或者在 ZCode、Codex 上使用，请看 [docs/install.md](../install.md)。

## 它会在你的电脑上改动什么

- **Claude Code 的两个习惯（对你的所有项目生效，而且只有你同意才会改）：** 在第一个会话里它会问你：是否让 Claude Code 不再删除旧对话，以及不再用摘要替换长对话？你可以只同意其中一项，以后也可以改主意。具体是 `~/.claude/settings.json` 里的四行设置：[是哪几项](../reference.md#claude-codes-settings-only-if-you-say-yes)。如果这些设置由你的公司管理，以公司的设置为准。
- **关闭自动摘要后，对话写满时会停下来。** 所以智能体会被要求提早写交接文档。想用的时候你仍然可以输入 `/compact`。
- **一个约 7 MB 的程序**，从本仓库的 releases 下载，只有当它的指纹（校验值）与公布的一致时才会使用。
- **你仓库里的提交：** 智能体提交每一份交接文档，并和你的工作一起推送。如果是客户的仓库，或者你想让交接文档只给自己看，不要安装插件：请使用[带 `--private` 的脚本安装器](../install.md#option-2-script-installer-one-repo-shared-with-your-team)，它在 `.gitignore` 里加几行，让交接文档不进入 git。同一个项目里绝不要两种都装。
- **卸载方法：** 先在会话里说“撤销 relevio 的设置”，再运行 `claude plugin uninstall relevio@relevio`。你的交接文档和备份会保留：[还有什么会留下](../install.md#uninstall)。Relevio 免费且开源，采用 MIT 许可证。

## 与其他工具比较

| | 它用来做什么 | Relevio 多做了什么 |
|---|---|---|
| **CLAUDE.md 和自动记忆** | 规则、偏好和关于项目的长期事实 | 记录工作今天进展到哪里。两者一起用 |
| **`claude --resume`** | 在保存着某段对话的那台电脑上重新打开它 | 一份任何会话或队友都能从它开始的记录。而且原对话仍在，可以继续 |
| **claude-mem 和其他记忆工具** | 自动记录一切，并可以搜索 | 一份由实际干活者写下、你可以核对的记录。它不提供对所有内容的搜索 |

[八款工具对比](https://compota334.github.io/relevio/zh-hans/articles/claude-code-session-memory-tools-compared/)，以及各自适合什么时候用。

## 两种工作方式

| | 一次一个智能体 | 多个智能体（团队模式） |
|---|---|---|
| **适合** | 你和一个会话 | 一个智能体带领其他智能体，或者同时开着多个会话 |
| **如何开始** | 默认就是开启的 | 说“打开团队模式”。也可以问“relevio 是什么？”，它会告诉你这个项目用团队模式有没有好处 |
| **下一个会话知道** | 上一个会话留下的内容 | 整个项目进展到哪里、由谁带领、哪些事还没完成、哪些事在等你 |
| **多出什么** | 每个会话一份交接文档，放在 `docs/handoff/` | 再加一个文件 `docs/STATE.md`，relevio 会检查它，避免内容过时 |

两种方式安装的是同一个东西，而且随时可以改主意：删除 `docs/STATE.md` 就退出团队模式。Relevio 不会启动智能体，也不会给它们下指令。这些由你、Claude Code 或你已经在用的工具来做。Relevio 要做的，是让它们掌握的信息不丢失。[进一步了解团队模式](../reference.md#team-mode-a-project-led-by-one-agent)。

## 支持哪些工具

| | 交接文档和团队模式 | 上下文用量提醒 | 你离开后自主工作、加密备份 |
|---|---|---|---|
| **Claude Code** | 支持 | 支持 | 支持 |
| **ZCode** | 支持；但 relevio 无法判断负责带领的会话是否还开着 | 支持，需要先启用它的 hooks；还需要 `python3` | 不支持 |
| **Codex**（实验性，不支持 Windows） | 支持；但 relevio 无法判断负责带领的会话是否还开着 | 支持 | 不支持 |

## 什么情况下不适合你

- 你的会话都很短，彼此也没有关联：没有什么需要交接的。
- 你希望同一个对话在写满之后自动继续：你可以保留自动摘要，但 relevio 的设计是从交接文档开始一个新会话。
- 你想要一个能启动并指挥一大批智能体的工具：relevio 不做这件事。
- 你想搜索自己做过的所有事情：claude-mem 这类记忆工具可以做到。

## 文档

- [安装、更新、卸载](../install.md)，以及它会在你的项目里放些什么
- [工作原理：日常使用流程](../how-it-works.md)
- [团队：分支、看板，以及谁改了什么](../teams.md)
- [参考手册：每条消息、每项设置和每个限制](../reference.md)
- [加密备份](../archive.md)
- [隐私：它读取、保存和发送什么](../privacy.md)
- [常见问题](faq.zh-Hans.md)
- [ZCode 移植版是如何实测的](../2026-08-26_zcode-investigation.md)

Relevio 就是用 relevio 开发的：它自己的[交接文档](../handoff/)和[项目状态](../STATE.md)都在这个仓库里，用西班牙语写成。

## 指南

更详细的解答，先讲手动解决的办法，并附上来源链接：

- [如何加密备份全部 Claude Code 对话记录（聊天记录备份与恢复）](https://compota334.github.io/relevio/zh-hans/articles/back-up-claude-code-conversations/)
- [Claude Code 多开：一个项目同时跑多个会话而不乱套](https://compota334.github.io/relevio/zh-hans/articles/run-several-claude-code-sessions/)
- [如何防止并行的多个 AI 编程智能体互相覆盖代码](https://compota334.github.io/relevio/zh-hans/articles/stop-parallel-ai-agents-overwriting-work/)
- [让 Claude Code 无人值守自动干活，回来时已完成而不是卡住](https://compota334.github.io/relevio/zh-hans/articles/leave-claude-code-working-alone/)
- [Claude Code 30 天后自动删除对话记录：改一行设置就能阻止](https://compota334.github.io/relevio/zh-hans/articles/claude-code-deletes-conversations/)
- [如何恢复已删除的 Claude Code 对话记录（历史会话找回）](https://compota334.github.io/relevio/zh-hans/articles/recover-deleted-claude-code-conversations/)
- [如何关闭 Claude Code 自动压缩 auto-compact（三项设置都要关）](https://compota334.github.io/relevio/zh-hans/articles/claude-code-disable-auto-compact/)
- [Claude Code 上下文已满（Prompt is too long）怎么解决](https://compota334.github.io/relevio/zh-hans/articles/claude-code-context-window-full/)
- [Claude Code 第二天怎么继续昨天的会话（以及何时不该继续）](https://compota334.github.io/relevio/zh-hans/articles/continue-claude-code-session-next-day/)
- [Claude Code 交接文档（handoff）模板：该写什么，附正反示例](https://compota334.github.io/relevio/zh-hans/articles/claude-code-handoff-template/)
- [Claude Code 跨会话记忆怎么办：8 款记忆与交接工具对比](https://compota334.github.io/relevio/zh-hans/articles/claude-code-session-memory-tools-compared/)

## 许可证

[MIT](../../LICENSE)
