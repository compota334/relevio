<!-- Translated from site/articles/back-up-claude-code-conversations.md c19541150dd9. If they differ, the English one is right. -->
---
title: "Claude Codeの全会話を暗号化してバックアップする方法"
published: false
description: "Claude Codeの会話はただのファイルとして保存され、30日後に削除されます。手動または自動で暗号化バックアップを取り、復元する手順を解説します。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ja/articles/back-up-claude-code-conversations/
---

会話の実体は、`~/.claude/projects/`にあるただのファイルです。小さな暗号化ツール[age](https://age-encryption.org)を使えば、コマンド1つで、すべての会話の暗号化コピーを作れます（LinuxとmacOS）。

```bash
tar -czf - -C ~/.claude projects | age -p -o claude-chats-$(date +%F).tar.gz.age
```

パスフレーズの入力を求められます。何も入力せずにEnterを押すと、ageが自動で生成します。パスワードマネージャーに保管してください。これがないと、誰もファイルを開けません。ageは`sudo apt install age`か`brew install age`でインストールできます。

これで作れるのは、今日の時点のコピーです。以下では、Claude Codeに元のファイルを削除させない方法、コピーを自動で作る方法、会話を1つだけ復元する方法、そしてこのすべてをまとめて行うプラグインを紹介します。

## まず、削除を止める

Claude Codeは、ターミナルとIDEの会話を30日後に削除します。次の内容を`~/.claude/settings.json`に書いてください。

```json
{
  "cleanupPeriodDays": 36500
}
```

これで100年です。`0`は絶対に使わないでください。無効な値です。[この設定について詳しくはこちら](https://compota334.github.io/relevio/ja/articles/claude-code-deletes-conversations/)。これでいちばん多い原因はなくなりますが、バグ、ディスクの故障、フォルダーの削除でファイルが失われることは、まだありえます。コピーはそのためのものです。

## 暗号化する理由

会話には、Claudeが読んだものが含まれています。あなたのコード、コマンドの出力、ときにはファイルに書かれていたパスワードもです。`~/.claude`の中では、そのすべてが読めるテキストのままです。Google DriveやUSBディスクにコピーすると、そのテキストがコンピューターの外に出ます。外に出す前に暗号化してください。

## コピーを自動で作る

パスフレーズは、誰かが入力しなければなりません。人がいない状態でコピーするには、鍵のペアを使います。暗号化は公開鍵で行い、開けるのは秘密鍵だけです。

```bash
age-keygen -o claude-backup-key.txt
```

実行すると、`age1`で始まる公開鍵が表示されます。このコマンドは、同期フォルダーやgitリポジトリの外で実行してください。`claude-backup-key.txt`はパスワードマネージャーに移し、コンピューターからは削除します。そのうえで、公開鍵とフォルダーを自分のものに置き換えて、次のコマンドを`cron`か`launchd`で毎日実行します。

```bash
mkdir -p ~/Backups
tar -czf - -C ~/.claude projects | age -r age1yourpublickey -o ~/Backups/claude-chats-$(date +%F).tar.gz.age
```

保存先をGoogle Drive、Dropbox、Syncthingがすでに同期しているフォルダーにすれば、コンピューターの外にもコピーができます。crontabでは`%`に特別な意味があるため、`%F`ではなく`\%F`と書いてください。また、`cron`と`launchd`は、Homebrewがプログラムを入れる場所を探しません。`command -v age`で表示されるフルパスを書いてください。設定したら、定期ジョブを一度実行して、ファイルができていることを確認します。この種のジョブは、失敗しても誰にも知らせません。

弱点は、毎回すべてを丸ごとコピーするので、ファイルがどんどん増えることです。古いものは削除し、最新のファイルが本当にあるかを確認してください。

## 会話を1つだけ復元する

コピーは、`~/.claude`に上書きせず、新しいフォルダーに展開します。展開した中身はそのまま読めるので、場所は同期フォルダーやgitリポジトリの外にしてください。

```bash
mkdir restored
age -d claude-chats-2026-12-31.tar.gz.age | tar -xzf - -C restored
```

鍵のペアを使った場合は、`age -d -i claude-backup-key.txt`です。次に、ファイル`<session-id>.jsonl`と、同じ名前のフォルダーがあればそれも、`~/.claude/projects/`内の同じプロジェクトのフォルダーにコピーします。そのプロジェクトのフォルダーで`claude --resume <session-id>`を実行すると、会話が開きます。どれがその会話かわからない場合は、`grep -l 'a phrase you remember' restored/projects/*/*.jsonl`で、覚えている言葉から探せます。

終わったら`restored`を削除してください。必要になる前に、一度ここまでの手順を試しておきましょう。一度も開いたことのないバックアップが使えるかどうかは、推測でしかありません。

## 自動で任せたい場合

私は[relevio](https://compota334.github.io/relevio/ja/)という、Claude Code向けの無料プラグインを作っています。30日という期限は、あなたが同意すれば、これが代わりに引き上げます。さらに「暗号化コピーを設定して」と言えば、次のこともします。

- すでにある会話から始めて、その後は新しい会話を、そのセッションが終わるたびに追加します。暗号化はageを使い、あなたのコンピューター上で行います。サブエージェントとツールの結果も含まれます。
- 会話ごとに1つのファイルを保存するので、1つだけを取り戻すこともできます。
- 希望すれば、自分のGoogle Drive、Dropbox、Backblaze B2、S3にも（同期フォルダー経由か`rclone`を使って）コピーを送ります。名前も暗号化し、欠けることなく届いたかも確認します。
- 新しいコンピューターにすべてを復元できます。

パスフレーズと復旧キーは、自分のターミナルで一度だけ入力します。ほかに知る人はいません。両方を失うと、コピーは開けません。保存されるのは普通のageファイルなので、relevioがなくても開けます。

できないこともあります。古い会話の中身を検索すること、チームと会話を共有すること、CodexやZCodeの会話を保存することです。チーム向けには別の仕組みがあります。各セッションがリポジトリに残す[引き継ぎメモ](https://compota334.github.io/relevio/ja/articles/claude-code-handoff-template/)です。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
