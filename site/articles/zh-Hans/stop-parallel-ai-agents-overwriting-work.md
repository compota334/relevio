<!-- Translated from site/articles/stop-parallel-ai-agents-overwriting-work.md dbab20a70f18. If they differ, the English one is right. -->
---
title: "如何防止并行的多个 AI 编程智能体互相覆盖代码"
published: false
description: "两个智能体改同一个文件，一方的成果可能丢失。用 git worktree 分开目录，首次编辑前先检查冲突；而且无冲突合并并不代表代码能用。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/zh-hans/articles/stop-parallel-ai-agents-overwriting-work/
---

给每个智能体单独的 git worktree。同一个文件夹里的两个智能体共享磁盘上的同一批文件，一个可能覆盖掉另一个刚写的内容：

```bash
git worktree add ../myapp-login -b login
git worktree add ../myapp-payments -b payments
```

在每个文件夹里打开一个智能体。Claude Code 可以用 `claude --worktree login` 替你完成这一步，分支名为 `worktree-login`（[文档](https://code.claude.com/docs/en/worktrees)）；其他编程智能体则在你打开的任意文件夹里工作。

现在谁也覆盖不了谁了，但两边都做完后，合并时仍可能撞车。本页其余部分讲如何提前发现。

## 找出两个分支都改过的文件

下面的命令列出两个分支从 `main` 分出后都改过的文件（bash 或 zsh）：

```bash
comm -12 \
  <(git diff --name-only main...login | sort) \
  <(git diff --name-only main...payments | sort)
```

输出为空表示没有文件被双方同时改过。在给智能体派新任务之前就运行它，而不只是在合并之前。它只读取提交：让每个智能体勤提交，否则它的工作在这里看不见。

## 不做合并，直接问 git 会不会冲突

需要 git 2.38 或更高版本：

```bash
git merge-tree --write-tree --name-only login payments
```

它会试着合并，但不动你的文件和分支。第一行总是结果的 ID。如果有冲突，冲突文件列在它下面，退出码为 1。如果没有冲突，输出只有这一行，退出码为 0。它同样只读取提交。

## 没有冲突不等于能正常运行

git 比较的是文本行，不是含义。下面这些情况都能干净地合并，却会出错：

- 一个智能体给函数改了名，另一个在别的文件里新增了对旧名字的调用。
- 两边都添加了编号相同的数据库迁移，但文件名不同。
- 一个移除了原本无人使用的依赖，另一个开始在新文件里用它。
- 一个改变了函数的返回值，另一个仍按旧行为编写代码。

所以要一次合并一个分支，并在每次合并后对合并后的代码跑测试。各分支单独通过测试，并不能证明两者合在一起可用。

## 给每个智能体划定地盘

很多冲突在派活时就能避免。在给每个智能体的第一条消息里告诉它：

```text
你在 login 分支上工作。你可以修改 src/auth/ 及其测试。
另一个智能体正在 src/payments/ 里工作。如果需要改动你负责范围之外的任何东西，
停下来告诉我改什么、为什么。
每完成一个能正常运行的步骤就提交一次。
```

有些文件人人都想碰：路由、翻译、主配置、依赖清单。把它们交给某一个智能体，或者规定只能在最后改。

在 Claude Code 的 agent teams 里这一点更重要，因为各成员并不在独立的 worktree 里。[文档](https://code.claude.com/docs/en/agent-teams)警告说，两个成员编辑同一个文件会导致相互覆盖。

## 让智能体在首次编辑前先检查

为了不必自己记着，把它写进 `CLAUDE.md` 或 `AGENTS.md`：

```text
在你第一次编辑之前，运行 `git fetch`，列出尚未合并进 main 的分支。如果其中
某个分支改动了你即将编辑的文件，先告诉我是哪个分支、哪个文件，再继续。
```

这只是一条指令，不是锁，智能体可能跳过它。它只能看到已提交的内容，对其他电脑上的工作只能看到已推送的部分。

## 如果想让工具替你检查

[relevio](https://compota334.github.io/relevio/zh-hans/) 是我为 Claude Code 做的免费插件，它给智能体一个做这项检查的脚本，并要求它在首次编辑前运行。脚本列出那些有提交改动了相同文件的未合并分支，如果对方留有交接文档，还会显示是谁在上面工作。它比较的是改动内容而不是提交 ID，所以经 rebase 合并的分支通常不会误报；经 squash 合并的仍可能误报。它同样只是指令，因此不会阻止任何操作，也看不到没人提交的工作，或同一分支上的两个智能体。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
