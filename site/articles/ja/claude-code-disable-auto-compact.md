<!-- Translated from site/articles/claude-code-disable-auto-compact.md ca74cc852bbd. If they differ, the English one is right. -->
---
title: "Claude Codeの自動コンパクトをオフにする3つの設定"
published: false
description: "Claude Codeの自動コンパクト（auto-compact）は1種類ではなく3種類。すべて無効にする設定と書く場所、無効にした後に起きることを解説します。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ja/articles/claude-code-disable-auto-compact/
---

次の内容を、`~/.claude/settings.json`の既存のキーと並べて追加してください。

```json
{
  "autoCompactEnabled": false,
  "precomputeCompactionEnabled": false,
  "idleCompaction": false
}
```

このファイルは、マシン上のすべてのプロジェクトに適用されます。1つのリポジトリだけに適用したい場合は、代わりにそのプロジェクトの`.claude/settings.json`を使ってください。そのファイルをコミットすれば、リポジトリをクローンした人全員が同じ動作になります。

自分で`/compact`と入力すれば、これまでどおり実行できます。これらのキーが止めるのは、Claude Codeが勝手に行うコンパクトだけです。

## キーが1つではなく3つある理由

よく見かける回答の多くは、`autoCompactEnabled`に触れて終わりです。現在のバージョンでは、それだけで足ります。これをオフにすると、Claude Codeは3つのどれも行いません（v2.1.316で確認しました）。それでも私は残りの2つもオフにしています。誰かが1つ目をオンに戻しても、オフのままにするためです。3つとも、デフォルトではオンです。

- `autoCompactEnabled`は、コンテキストウィンドウがいっぱいになると会話を要約します。
- `precomputeCompactionEnabled`は、その要約を必要になる前にバックグラウンドで書いておきます。「Compacted using a summary written while you were away」（離席中に書かれた要約でコンパクトしました）という表示を見たことがあれば、これです。
- `idleCompaction`（v2.1.290以降）は、約1時間放置された長い会話を、プロンプトキャッシュが切れる少し前にコンパクトします。「Compacted while idle」（アイドル中にコンパクトしました）と表示されます。

お使いのClaude Codeが古く、この中の知らないキーがあっても、追加しておいてください。古いバージョンは認識できないキーを無視します。書いておけば、後のアップデートで、気づかないうちにコンパクトが再開することはありません。

## 失うもの

コンパクトをオフにすると、コンテキストウィンドウがいっぱいになったセッションは、エラーで止まります。要約して先に進んでくれるものはありません。これはトレードオフです。会話は丸ごと残りますが、安全網もなくなります。

問題は、モデルには自分のウィンドウがどれだけ埋まっているかが見えないことです。あなたはステータスラインで確認できます。モデルにはできないので、85%の状態でも平気で大きなリファクタリングを始め、途中で力尽きて、中途半端に適用された変更がセッションの最後に残ることになります。

また、これらのキーをオフにしても、長いセッションで細部がすべて残るとは限りません。これらの設定では制御できない仕組みによって、長いセッションで古いツール結果が消去されたという報告があります（[anthropics/claude-code#42542](https://github.com/anthropics/claude-code/issues/42542)）。

## 自分でセッションを終える

つまり、自動コンパクトの代わりになるのは、上限にぶつかる前に手を止めて、次のセッションへのメモを残すことです。

1. 80%前後まで埋まったら、新しい作業は始めず、手を付けているものを区切りのよいところまで進めます。
2. エージェントに引き継ぎメモを書いてもらいます。何をしたか（コミットハッシュ付き）、何がどの順で残っているか、未完了のものがある理由を含めます。日付入りのファイルとしてリポジトリに保存すれば、コードと一緒に運ばれます。
3. 次のセッションでは、コードに触れる前に、エージェントにそのファイルを読ませます。

古い会話は丸ごとディスクに残るので、`claude --resume`で開き直して、なぜそうしたのかを尋ねられます。ただし、それはClaude Codeが削除するまでの話です。デフォルトでは30日より古い会話が削除され、これは`cleanupPeriodDays`で制御されます（[削除を止める方法](https://compota334.github.io/relevio/ja/articles/claude-code-deletes-conversations/)）。

## この設定を任せたい場合

上の手順がデフォルトになるように、私は[relevio](https://compota334.github.io/relevio/ja/)を書きました。無料でオープンソースの、Claude Codeプラグインです。あなたが同意すれば、3つのキーを`false`にして`cleanupPeriodDays`を引き上げます。変更前の値に戻すこともできます。コンテキストの使用量を約10%ごとにトークン数でエージェントに知らせ、80%になると、引き継ぎメモで締めるためのチェックリストを渡します。`/relevio:handoff`で引き継ぎメモを書き、`/relevio:kickoff`で最新のメモから次のセッションを始めます。すべての会話のコピーを`~/.claude`の外に保存する、オプションの暗号化アーカイブもあります。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

ウィンドウが大きくなるわけではありません。エージェントが警告を無視して進めば、やはりセッションはエラーで終わります。変わるのは、早めに手を止めることが、自分で覚えておくものではなく、いつもの習慣になることです。
