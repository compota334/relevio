<!-- Translated from README.md ea6eb39abb20. If they differ, the English one is right. -->
# relevio

**智能体团队的共享记忆**。relevio 为 Claude Code 会话提供一个统一的地方来交接工作：做完了什么、还剩什么、谁在做哪一块、哪些事在等你。内容由实际干活的智能体用 Markdown 写成，就放在你的仓库里。一个会话能用，多个会话也能用。不需要第二个模型，不需要数据库，也没有常驻后台的服务。

[English](../../README.md) · [Español](README.es.md) · [Português](README.pt-BR.md) · 简体中文 · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Українська](README.uk.md)

![一个真实的 Claude Code 会话，以 /kickoff 开场：读取上一份交接文档，检查分支、版本和归档，列出待办工作，然后询问从哪里继续](../assets/demo.gif)

## 为什么需要它

每个会话都从零开始。只用一个智能体时，昨天的会话已经知道的事，你今天得重新讲一遍。同时用几个时，它们会重复彼此的工作，改到同样的文件，还把要问你的问题留在你早已关掉的窗口里。

relevio 让每个会话都以一份 **handoff**（交接文档）收尾：一个简短的文件，写明做了什么、还剩什么、为什么。下一个会话从这里接着做，不管是谁打开的。

## 交接文档长什么样

下面是本项目里一份真实的交接文档，有删减，并译成了中文：

> **待办，按顺序**
> 1. 没有 GitHub 远程仓库的项目：第一次 `/kickoff` 会停下来，询问哪个是主分支。这会改变之前的一个决定，动手之前先问。
>
> **不要再试，以及原因**
> - 在失败原因里放 URL：消息会在 150 个字符处截断，URL 不可能完整显示。

你可以阅读它、修改它，也可以像对待其他文件一样，在 pull request 里评审它。

## 快速开始

**你需要**：Linux、macOS 或 Windows，以及一个本身就是 git 仓库的项目（运行 `git init` 即可创建仓库）。Windows 上还需要 [Git for Windows](https://git-scm.com/downloads/win)，Linux 上还需要 `curl`。

1. 在 Claude Code 里运行：

   ```
   /plugin marketplace add compota334/relevio
   /plugin install relevio@relevio
   ```

2. 打开一个**新会话**，打声招呼。relevio 会用你的语言介绍自己：这个项目里已经启用了什么，其余功能要说什么才能打开。
3. 照常工作。做完之后，说一句“写交接文档”。下次用 `/relevio:kickoff` 打开会话，就会从那里继续。

对大多数项目来说，这样就够了。如果你的项目没有远程仓库，智能体会问一次哪个是主分支。想在某个仓库里和其他人共用 relevio，或者在 ZCode、Codex 上使用，请看 [docs/install.md](../install.md)。

## 两种工作方式

| | 一次一个智能体 | 团队模式 |
|---|---|---|
| **适合** | 你和一个会话 | 一个智能体带领其他智能体，或者同时开着多个会话 |
| **如何开始** | 默认就是开启的 | 说“打开团队模式”。也可以问“relevio 是什么？”，它会告诉你这个项目用团队模式有没有好处 |
| **下一个会话知道** | 上一个会话留下的内容 | 整个项目进展到哪里、由谁带领、哪些事还没完成、哪些事在等你 |
| **多出什么** | 每个会话一份交接文档，放在 `docs/handoff/` | 再加一个文件 `docs/STATE.md`，relevio 会检查它，避免内容过时 |

两种方式安装的是同一个东西，而且随时可以改主意：删除 `docs/STATE.md` 就退出团队模式。relevio 不会启动智能体，也不会给它们下指令。这些由你、Claude Code 或你已经在用的工具来做。relevio 要做的，是让它们掌握的信息不丢失。[进一步了解团队模式](../reference.md#team-mode-a-project-led-by-one-agent)。

## 你能得到什么

- **交接文档由最了解情况的智能体来写**。对话用到 80% 时，或者你提出要求时，由做这项工作的那个智能体亲自写下来，不会交给别的模型去总结。
- **更少的冲突**。第一次编辑之前，智能体会检查其他未合并的分支里，是否有提交改动了同样的文件。每个会话用一个分支时效果最好。还有一个看板，列出有交接文档的分支：谁在做、做什么、进展到哪里。
- **智能体知道自己还剩多少空间**。它看不到自己的上下文窗口，relevio 会告诉它。
- **你离开后，工作继续**。说一句“我先走了，你自己继续”，要问你的问题会集中放在一起，等你回来（仅限 Claude Code）。
- **对话不会消失**。Claude Code 会在 30 天后删除在终端里进行的会话，还会用摘要替换过长的对话。relevio 会修改这两项设置，并告诉你。另有可选的加密归档。

## 支持哪些工具

| | 交接文档和团队模式 | 上下文用量提醒 | 你离开后自主工作、加密归档 |
|---|---|---|---|
| **Claude Code** | 支持 | 支持 | 支持 |
| **ZCode** | 支持；但 relevio 无法判断负责带领的会话是否还开着 | 支持，需要先启用它的 hooks；还需要 `python3` | 不支持 |
| **Codex**（实验性，不支持 Windows） | 支持；但 relevio 无法判断负责带领的会话是否还开着 | 支持 | 不支持 |

## 什么情况下不适合你

- 你的会话都很短，彼此也没有关联：没有什么需要交接的。
- 你希望同一个对话在写满之后自动继续：relevio 有意关闭了自动摘要，改为从交接文档开始一个新会话。
- 你想要一个能启动并指挥一大批智能体的工具：relevio 不做这件事。
- 你想搜索自己做过的所有事情：claude-mem 这类记忆工具可以做到。

## 你的数据

relevio 没有服务器，也不会把你的代码和对话发给任何人。交接文档就是你仓库里的文件：智能体会提交它们，并推送到你自己的远程仓库，所以**在公开仓库里，它们也是公开的**。relevio 会联网从你的远程仓库 fetch、查看有没有新版本，并为每个版本下载一次它的程序，再用公布的校验和进行验证。可选的归档还可以在你指定的位置保存一份加密副本。[了解更多](faq.zh-Hans.md#它会把我的代码或对话发送到别处吗)。

## 文档

- [安装、更新、卸载](../install.md)，以及它会在你的项目里放些什么
- [工作原理：日常使用流程](../how-it-works.md)
- [团队：分支、看板，以及谁改了什么](../teams.md)
- [参考手册：每条消息、每项设置和每个限制](../reference.md)
- [加密归档](../archive.md)
- [常见问题](faq.zh-Hans.md)
- [ZCode 移植版是如何实测的](../2026-08-26_zcode-investigation.md)

relevio 就是用 relevio 开发的：它自己的[交接文档](../handoff/)和[项目状态](../STATE.md)都在这个仓库里，用西班牙语写成。

## 指南

更详细的解答，先讲手动解决的办法，并附上来源链接（文章为英文）：

- [How to run several Claude Code sessions on one project without losing track](https://compota334.github.io/relevio/articles/run-several-claude-code-sessions/)
- [How to stop parallel AI agents from overwriting each other's work](https://compota334.github.io/relevio/articles/stop-parallel-ai-agents-overwriting-work/)
- [How to leave Claude Code working on its own and find it done, not stuck](https://compota334.github.io/relevio/articles/leave-claude-code-working-alone/)
- [Claude Code deletes conversations after 30 days: the one-line fix](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/)
- [How to recover deleted Claude Code conversations](https://compota334.github.io/relevio/articles/recover-deleted-claude-code-conversations/)
- [How to disable auto-compact in Claude Code (all three settings)](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/)
- [Claude Code context limit reached (Prompt is too long): how to fix it](https://compota334.github.io/relevio/articles/claude-code-context-window-full/)
- [How to continue yesterday's Claude Code session (and when you shouldn't)](https://compota334.github.io/relevio/articles/continue-claude-code-session-next-day/)
- [Claude Code handoff template: what to write, with good and bad examples](https://compota334.github.io/relevio/articles/claude-code-handoff-template/)
- [Claude Code memory between sessions: 8 tools compared](https://compota334.github.io/relevio/articles/claude-code-session-memory-tools-compared/)

## 许可证

[MIT](../../LICENSE)
