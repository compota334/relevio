<!-- Translated from site/articles/claude-code-deletes-conversations.md 86c17428e01e. If they differ, the English one is right. -->
---
title: "Claude Codeの会話が30日で消える？1行で直す方法"
published: false
description: "claude --resumeに昔の会話が出ないのは、Claude Codeが30日で会話記録を削除するためです。止め方と、この設定では防げないことを解説します。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ja/articles/claude-code-deletes-conversations/
---

`claude --resume`の一覧に先月の会話が出てこないなら、Claude Codeが削除しています。デフォルトでは、30日より古い会話記録はすべて削除されます。これを決めているのが`cleanupPeriodDays`設定です。止めるには、次の内容を`~/.claude/settings.json`に追加します（ファイルがなければ作成してください）。

```json
{
  "cleanupPeriodDays": 36500
}
```

これで100年です。ファイルにほかのキーがある場合は、それらはそのままにして、このキーを追加してください。

つまずきやすい点がいくつかあります。

1. **ユーザー設定に書く必要があります**。プロジェクトの`.claude/settings.json`ではありません。削除処理はマシン上のすべてのプロジェクトが対象なので、1つのプロジェクトに値を設定しても、ほかは守られません。
2. **普通の整数を使ってください**。引用符付きの`"30"`や小数は使えません。`0`は無効な値として拒否されます。
3. **会社がClaude Codeを管理している場合は、会社の値が優先されます**。`managed-settings.json`にある、または管理コンソールから配布された`cleanupPeriodDays`は、自分のファイルに書いた値を上書きします。

Claude Code v2.1.248以降、Claudeデスクトップアプリで開始した、または最後に続きを行ったセッションは、どれだけ古くても保持されます。危ないのは、ターミナルとIDEのセッションです。

## なぜ消えるのか

会話は1つずつ、`~/.claude/projects/<project>/`にある`.jsonl`ファイルになっています。クリーンアップ処理が、`cleanupPeriodDays`より古いファイルを削除します。確認も警告もなく、ゴミ箱もありません。ファイルがなくなれば、`--resume`で開くものは何もありません。

5分で済んだ質問なら、問題ありません。しかし、あるモジュールがなぜそう作られているのかを、エージェントと午後いっぱいかけて突き止めたセッションなら、その理由が1か月後に静かに失効することになります。

今何が残っているかは、次のコマンドで確認できます。

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

1か月を大きく超えて古いものが何もなければ、クリーンアップはきっちり働いています。

## 会話がすでに消えている場合

設定を変えても、何も戻ってきません。唯一の望みは、ファイルが削除される前の`~/.claude/projects`のバックアップです（Time Machine、ディスクのスナップショット、同期フォルダー）。[バックアップを探して復元する方法](https://compota334.github.io/relevio/ja/articles/recover-deleted-claude-code-conversations/)は、別の記事にまとめました。

## この設定は保証ではない

この対処で、30日ごとの定期的な削除は止まります。ただし、すべてを防げるわけではありません。今も未解決の[anthropics/claude-code#41458](https://github.com/anthropics/claude-code/issues/41458)では、値を36500以上にしていても会話記録が削除されたと報告されています。更新や再起動の前後で起きているようです。

本当に大事な会話なら、`~/.claude/projects`の外のどこかにコピーを残してください。Claude Codeのクリーンアップは、`~/.claude/projects`の外を一切見ません。

## 関連する落とし穴：自動コンパクト

残した会話記録が役に立つのは、細部が残っている場合だけです。会話でコンテキストウィンドウがいっぱいになると、Claude Codeの自動コンパクトが会話を要約に置き換えます。何を試したか、何が失敗したか、なぜその方法を選んだかは、そこから消えます。自動コンパクトは3種類（`autoCompactEnabled`、`precomputeCompactionEnabled`、`idleCompaction`）あり、3つすべてを`false`にするとオフになります。[詳しい説明と、代わりにすべきこと](https://compota334.github.io/relevio/ja/articles/claude-code-disable-auto-compact/)。

## 手作業で管理したくない場合

私はこうして何度もセッションを失ったので、[relevio](https://compota334.github.io/relevio/ja/)を作りました。無料でオープンソースの、Claude Codeプラグインです。最初のセッションであなたに尋ね、同意すれば`cleanupPeriodDays`を36500に設定し、3つのコンパクトをオフにします。変更前の値に戻すこともできます。また、各セッションの終わりに、エージェントが日付入りの引き継ぎメモをリポジトリに残し、次のセッションはまずそれを読みます。さらに、すべての会話の暗号化コピーを`~/.claude`の外に保存することもでき、復元すれば`claude --resume`でまた開けます。

できないこともあります。組織がmanaged settingsで指定した値を上書きすることと、アーカイブを設定する前に削除された会話を取り戻すことです。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

どちらの方法をとるにしても、設定は今すぐ変えてください。いちばん古い会話の30日のカウントダウンは、もう進んでいます。
