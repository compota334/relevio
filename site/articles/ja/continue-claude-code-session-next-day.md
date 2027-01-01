<!-- Translated from site/articles/continue-claude-code-session-next-day.md fe0e4d8c6575. If they differ, the English one is right. -->
---
title: "昨日のClaude Codeセッションを続ける方法と注意点"
published: false
description: "claude --continueは直前の会話を再開、claude --resumeは一覧から選択。復元されるものと失われるもの、翌日のよりよい始め方を解説。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ja/articles/continue-claude-code-session-next-day/
---

同じプロジェクトのディレクトリでターミナルを開き、次を実行します。

```bash
claude --continue
```

そのディレクトリのいちばん新しい会話が再開されます。昨日のセッションが最後のものではない場合は、代わりに`claude --resume`を実行して、一覧から選んでください。

たいていは、これで十分です。このページの残りでは、これがうまくいかないケースと、数日にわたる作業では古いセッションを開き直さないほうがよい場合がある理由を説明します。

## --continueで違うセッションが開く、または何も開かない場合

つまずきやすい点がいくつかあります。いずれも[セッションのドキュメント](https://code.claude.com/docs/en/sessions)と[CLIリファレンス](https://code.claude.com/docs/en/cli-reference)に書かれています。

- **ディレクトリが違う**。`--continue`（または`-c`）は、今いるディレクトリのセッションしか見ません。
- **直前の実行がスクリプトだった**。`--continue`は、`claude -p`やAgent SDKで作られたセッションを飛ばします。それらには`claude --resume <session-id>`を使ってください。
- **すでにClaude Codeの中にいる**。`/resume`（別名`/continue`）と入力すると、終了せずにセッションを切り替えられます。
- **会話記録がもうない**。会話記録は`~/.claude/projects/<project>/<session-id>.jsonl`にあり、`cleanupPeriodDays`（デフォルトは30日）を過ぎると削除されます（[詳細](https://code.claude.com/docs/en/sessions#where-transcripts-are-stored)）。それを過ぎると、再開できるものはありません。設定は1行で引き上げられます（[削除を止める方法](https://compota334.github.io/relevio/ja/articles/claude-code-deletes-conversations/)）。

明日を楽にするには、セッションに名前を付けましょう。`claude -n auth-refactor`で始めるか、セッションの途中で`/rename auth-refactor`を実行します（[コマンドリファレンス](https://code.claude.com/docs/en/commands)）。そうすれば、次のように再開できます。

```bash
claude --resume auth-refactor
```

元の会話に手を加えずに別の方法を試したい場合は、`claude --continue --fork-session`で、新しいセッションIDとして再開できます。

## 復元されるものと、されないもの

再開すると、会話の履歴（メッセージ、ツール呼び出しとその結果）、モデル、そしてターミナルではたいていの場合、権限モードが読み込まれます（[再開したセッションで復元されるもの](https://code.claude.com/docs/en/sessions#what-a-resumed-session-restores)）。

`--mcp-config`、`--add-dir`、`--settings`、`--allowedTools`など、一部の起動フラグは復元されません。指定し直してください。バックグラウンドのBashタスクや監視タスクも戻りません。

また、そのセッションがコンパクトされていた場合は、`Conversation compacted`の行から開きます。要約された内容は、もう読み込まれません。有用な部分は、その要約に消えていることがよくあります。何を試したか、何が失敗したか、なぜその方法を選んだかです（[自動コンパクトをオフにする方法](https://compota334.github.io/relevio/ja/articles/claude-code-disable-auto-compact/)）。

## 長いセッションの再開が、作業の出発点に向かない理由

コンテキストウィンドウの上限近くで終わったセッションは、上限近くの状態で戻ってきます。そのすべてを読み込み直すコストを払ったうえに、今日の作業に使える余地はわずかです。ドキュメントには、長い間を空けて長い会話を再開すると、Pro、Max、Ultraの各プランで「Resume this conversation?」というダイアログが表示される場合があり、5時間の使用上限をどのくらい消費するかの見積もりが示される、とも書かれています。

ですから、古いセッションを再開するのは、何かを尋ねたいときです（「キューを使う方法はなぜやめたんだっけ？」など）。新しい作業には新しいセッションを始めて、現状を短くまとめた文章を渡してください。

## 日をまたいでコンテキストを運ぶ2つのファイル

どのセッションも、空のコンテキストウィンドウから始まります。[メモリのドキュメント](https://code.claude.com/docs/en/memory)では、引き継ぎたい内容の置き場所として`CLAUDE.md`が挙げられています。知っていることは、2種類に分けてください。

**来月も変わらない事実**は、`CLAUDE.md`（`./CLAUDE.md`または`./.claude/CLAUDE.md`）に書きます。ビルドやテストのコマンド、規約、アーキテクチャ上の決定などです。ドキュメントは、約200行以内に収めることを勧めています。`/init`で作成し、`/memory`で編集します。

**今日の作業の現状**は、日付入りのメモに書きます。たとえば`docs/handoff/2026-12-03_retry-logic.md`です。「マイグレーションは書きかけで、再試行のテストはまだ失敗していて、キュー方式は順序の問題で却下」は、今日は正しくても、来週は違います。`CLAUDE.md`に書くと、今後のすべてのセッションに読み込まれてしまいます。

引き継ぎメモはコミットしてください。そうすればコードと一緒に運ばれ、`~/.claude`がどうなっても影響を受けません。古いメモは上書きしないでください。最新のものが出発点で、残りは履歴です。

## 引き継ぎメモに書くこと

セッションを閉じる前、Claudeがまだすべてを読み込んでいるうちに書きます。次の内容を含めるように頼んでください。

1. 何の作業で、なぜ行うのかを2～3文で。
2. 何が終わったか。コミットハッシュを付けて、次のセッションがメモを鵜呑みにせず、`git log`と照合できるようにします。
3. どのファイルに触れたか。
4. 本当に苦労して得た教訓。それだけを書きます。
5. 残っている作業。次の一手を先頭に。
6. 未完了の各項目が、なぜ未完了なのか。
7. gitではわからないこと：動いているサービス、どの環境が正なのか、再開できる長時間のジョブ。

いちばん時間の節約になるのは6番です。「再試行の修正が残っている」では、次のセッションには何も伝わりません。「すぐ思いつく修正は、webhookが2回届くことがあるため、冪等性が壊れる」と書けば、痛い目を見て再発見せずに済みます。ファイルの読み直しは安くつきますが、3つの行き止まりの再発見は高くつきます。

翌朝は新しいセッションを開き、最初のメッセージで「コードに触れる前に、`docs/handoff/`の最新の引き継ぎメモを読んで」と伝えます。昨日の会話は、質問があれば`claude --resume`でいつでも開けます。

本稿の執筆時点では、引き継ぎの標準機能はありません。要望は、2025年11月に立てられた[anthropics/claude-code#11455](https://github.com/anthropics/claude-code/issues/11455)「Session Handoff / Continuity Support」です。

## 手作業でやりたくない場合

この習慣を自動化するために、私は[relevio](https://compota334.github.io/relevio/ja/)を書きました。無料でオープンソースの、Claude Codeプラグインです。することは次のとおりです。

- コンテキストウィンドウがどれだけ埋まっているかを、約10%ごとにトークン数でエージェントに伝え、80%で、引き継ぎメモを書いてセッションを締めるためのチェックリストを渡します。
- 引き継ぎメモを`docs/handoff/YYYY-MM-DD_<short-title>.md`に書き、全体の索引を作ります。
- `/relevio:kickoff`は自分のブランチの最新の引き継ぎメモからセッションを始め、`/relevio:handoff`は引き継ぎメモを書きます。
- 各引き継ぎメモには、その会話の`claude --resume <session-id>`コマンドが記録され、`/relevio:revisit <topic>`で古いセッションを探せます。
- 閉じる前に、サブエージェント、タイマー、バックグラウンドタスクをエージェントに停止させるか、残したいものは引き継ぎメモに書き留めさせます。Linuxでは、閉じたセッションが動かしたままのプロセスがあれば、その名前も挙げます。
- Claude Codeの3つの自動コンパクトをオフにし、`cleanupPeriodDays`を36500に引き上げます。希望すれば、すべての会話の暗号化コピーも保存できます。

`--resume`が復元する内容は変わりません。また、引き継ぎメモを書くのはエージェントなので、その質はセッションが知っていたことを超えません。relevioが加えるのは、タイミングと習慣です。書く余裕がまだあるうちに、警告が届きます。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
