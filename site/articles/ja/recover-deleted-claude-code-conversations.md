<!-- Translated from site/articles/recover-deleted-claude-code-conversations.md d141cad0a356. If they differ, the English one is right. -->
---
title: "削除されたClaude Codeの会話を復元する方法"
published: false
description: "claude --resumeに昔の会話が出ないとき、自動削除された会話は復元できるのか。コピーを探す場所と、元に戻して開く手順を解説します。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ja/articles/recover-deleted-claude-code-conversations/
---

結論から言うと、ファイルのコピーがどこか別の場所にある場合に限り、復元できます。Claude Codeのクリーンアップが削除した会話記録には、ゴミ箱も取り消し機能もありません。削除される前のファイルが、バックアップ、ファイルシステムのスナップショット、同期フォルダーのどれかに残っていれば、元に戻して`claude --resume`で開けます。どこにも残っていなければ、何かの一覧にまだ表示されていても、その会話は失われています。

探し始める前に、これ以上削除されないようにしてください。次の内容を`~/.claude/settings.json`に追加します（ファイルがなければ作成します）。

```json
{
  "cleanupPeriodDays": 36500
}
```

これで100年です。プロジェクトの`.claude/settings.json`ではなく、ユーザー設定に書く必要があります。クリーンアップは、マシン上のすべてのプロジェクトが対象だからです。組織がmanaged settingsで`cleanupPeriodDays`を指定している場合は、そちらが優先されます。

## 会話が消えた理由

Claude Codeは、会話を1つずつ、セッションIDを名前にした普通のファイル`~/.claude/projects/<project>/<session>.jsonl`として保存します。隣の`<session>/`フォルダーには、そのセッションの`subagents/`と`tool-results/`が入ります。

クリーンアップ処理は、`cleanupPeriodDays`より古くなったこれらのファイルを削除します。デフォルトは30日です。最小値は1で、`0`は無効な値として拒否されます（[Claude Codeのドキュメント：アプリケーションデータ](https://code.claude.com/docs/en/claude-directory#application-data)）。警告はありません。Simon Willison氏は2025年10月、これを「たちの悪いデフォルト動作」と呼びました（[Don't let Claude Code delete your session logs](https://simonwillison.net/2025/Oct/22/claude-code-logs/)）。

Claude Code v2.1.248以降、Claudeデスクトップアプリで開始した、または最後に続きを行ったセッションは、managed settingsで`cleanupPeriodDays`が指定されていない限り、どれだけ古くても保持されます。削除されるのは、ターミナルとIDEのセッションです。

## 一覧にはあるのに「session not found」になる場合

一覧の項目は、メタデータにすぎません。会話の中身は`.jsonl`ファイルにあり、一覧はそのファイルがなくなったことに気づきません。どれほど深刻かを示す報告が2つあります。

- [anthropics/claude-code#62959](https://github.com/anthropics/claude-code/issues/62959)（Windows版Claude Desktop、Claude Code 2.1.149）では、30日のクリーンアップで削除されたセッションがサイドバーに表示され続け、クリックすると「session not found on disk」と出ました。報告者によると、38件中26件の項目が壊れていました。このissueは、活動がないためボットによってクローズされました。修正されたわけではありません。
- [#41458](https://github.com/anthropics/claude-code/issues/41458)では、`sessions-index.json`ファイルに490件のセッションが載ったままなのに、その`.jsonl`ファイルはすべてなくなっていました。

ディスクにファイルがなければ、一覧の項目から取り戻すことはできません。

## ディスクに残っているものを確認する

会話記録の数と、使っている容量は次のとおり調べます。

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

プロジェクトごとに、パスの区切り文字をハイフンに置き換えた名前のフォルダーができます。`/home/user/work/my-repo`なら`-home-user-work-my-repo`です。1つのプロジェクトの会話記録を古い順に表示するには：

```bash
ls -ltr ~/.claude/projects/-home-user-work-my-repo/*.jsonl | head
```

いちばん古いものが約30日前なら、クリーンアップが動いています。覚えている言葉から会話を探すには：

```bash
grep -l 'a phrase you remember' ~/.claude/projects/*/*.jsonl
```

クリーンアップが手を付けないファイルが1つあります。`~/.claude/history.jsonl`です。入力したプロンプトが、タイムスタンプとプロジェクトのパス付きで、あなたが削除するまで残ります（ドキュメントには例外が1つ挙げられています。HIPAA構成では、これも切り詰められます）。Claudeの回答やツールの出力は含まれませんが、どんなセッションがあり、そこで何を尋ねたかがわかるので、バックアップを探し回るときに役立ちます。

```bash
grep 'my-repo' ~/.claude/history.jsonl | tail -20
```

## バックアップの中にコピーを探す

削除の前にホームフォルダーをコピーしたものがあれば、そこに残っているかもしれません。

- macOSのTime Machine、Windowsのファイル履歴や「以前のバージョン」、Linuxのファイルシステムスナップショット。
- 自分で動かしているバックアップソフトや、dotfilesのリポジトリ。
- `~/.claude`やそのコピーがクラウド同期フォルダーに入っていた場合は、そのフォルダー。

必要なのは、会話が30日（または設定していた`cleanupPeriodDays`の日数）を超える前の`~/.claude/projects/<project>/`です。`.claude`は隠しフォルダーなので、まずバックアップの対象に含まれていたかを確認してください。`~/.claude`に直接ではなく、一時的な場所に復元します。

## claude --resumeで開けるようにファイルを戻す

1. 先に`cleanupPeriodDays`を引き上げてあることを確認します（このページの冒頭）。デフォルトの30日のままで古いファイルを戻すと、次のクリーンアップの対象になります。
2. 元の名前のまま、そのプロジェクトのフォルダーにコピーします：`~/.claude/projects/<project>/<session>.jsonl`。バックアップに`<session>/`フォルダーがあれば、それも戻します。
3. 同じセッションIDのファイルが2つある状態にしないでください。`--resume`が壊れます。そのIDの別のファイルがすでにある場合は、削除せずに別の場所へ移します。
4. プロジェクトのディレクトリから再開します。

```bash
cd ~/work/my-repo && claude --resume <session-id>
```

## この設定は保証ではない

`cleanupPeriodDays`を引き上げると、30日ごとの定期的な削除は止まります。しかし、すべての削除が止まったわけではありません。

- 今も未解決の[#41458](https://github.com/anthropics/claude-code/issues/41458)では、`~/.claude/settings.json`にずっと`cleanupPeriodDays: 99999`が書かれていたのに、その490件のセッションが削除されたと報告されています。証拠は、そのファイルを1時間ごとにgitでバックアップした記録です。報告者が原因の1つとして挙げるのは、バージョンアップ時にユーザー設定を読まずにクリーンアップが走り、30日が適用された可能性です。これは確認されていません。
- 同じく未解決の[#62476](https://github.com/anthropics/claude-code/issues/62476)では、デフォルト値の変更、削除前の警告、ゴミ箱フォルダーが要望されています。

ですから、大事な会話は、クリーンアップが決して見ない`~/.claude/projects`の外にコピーを残してください。そして、そのコピーは、クリーンアップの削除より短い間隔で取るようにします。上で挙げたどのバックアップでもかまいません。

クリーンアップそのものについては、[Claude Codeの会話が30日で消える？1行で直す方法](https://compota334.github.io/relevio/ja/articles/claude-code-deletes-conversations/)をご覧ください。失ったのが、まだ残っているセッションの中のコンテキストなら、それは自動コンパクトという別の問題です：[自動コンパクトをオフにする方法](https://compota334.github.io/relevio/ja/articles/claude-code-disable-auto-compact/)。

## 自動化したい場合

利害関係の開示：私はこうして会話を失った経験から、[relevio](https://compota334.github.io/relevio/ja/)を作りました。無料の、MITライセンスのClaude Codeプラグインです。この問題に対しては、2つのことをします。

あなたが同意すれば、ユーザー設定の`cleanupPeriodDays`を36500にします。変更前の値に戻すこともできます。

また、すべての会話を、`~/.claude`の外の`~/.relevio/`に[age](https://age-encryption.org)で暗号化して保存する、オプションのアーカイブも用意しています。各セッションは終了時にアーカイブされ、取りこぼしがあれば、セッション開始のたびに拾い上げます。`restore <id>`は、何かを移動する前にすべてのファイルを検査し、上の手順のルールに従い、実行すべき`cd ... && claude --resume <id>`の行を表示します（[アーカイブのしくみ](https://github.com/compota334/relevio/blob/main/docs/archive.md)）。

できないこともあります。アーカイブができる前に削除されたものは、取り戻せません。また、アーカイブは、設定するまでオフです。設定方法は2つあります。パスフレーズを使う方法では、自分のターミナルでパスフレーズを決め、一度だけ表示される復旧キーを受け取ります。両方を失うと、relevioを含め、誰もアーカイブを開けません。`setup --keychain`を使う方法では、鍵がコンピューターのキーチェーンに保管されるので、何も入力する必要がありません。ただし、コンピューターを失うとアーカイブも失われます。事前に自分の鍵を保存し、別の場所へのコピーを設定していれば別です。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
