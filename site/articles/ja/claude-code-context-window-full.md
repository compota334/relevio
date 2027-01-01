<!-- Translated from site/articles/claude-code-context-window-full.md d7802c929947. If they differ, the English one is right. -->
---
title: "Claude CodeのPrompt is too long（コンテキスト上限）の直し方"
published: false
description: "Claude CodeがPrompt is too longやContext limit reachedで停止したら/compactか/clear。自動コンパクトが効かない理由と予防策も解説します。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ja/articles/claude-code-context-window-full/
---

`/compact`と入力して、メッセージを送り直してください。それでもだめなら、`/clear`と入力して新しい会話を始めます（前の会話は、後で`/resume`で呼び戻せます）。

対処はこれだけです。会話と添付したものを合わせた量がモデルのコンテキストウィンドウを超えたため、リクエストが拒否されたのです。このページの残りでは、この方法が効かないケース、自動コンパクトが防いでくれなかった理由、作業の途中でこのエラーにぶつからないようにする方法を説明します。

## /compactが効かない場合

このエラーにはいくつかの種類があり、文面を見ればどの状況かがわかります。

- `Context limit reached · /compact or /clear to continue`は通常のケースです。コンパクトするか、クリアしてください。
- 同じメッセージの末尾が`auto-compact is off · /config to turn it on`の場合は、設定で自動コンパクトがオフになっています。手動のコンパクトは使えます。
- `Prompt is too long · automatic compaction failed: <some other error>`は、コンパクトは実行されたものの、利用できないモデルや認証の失敗など、別の問題にぶつかったことを意味します。[エラーリファレンス](https://code.claude.com/docs/en/errors)によると、そのエラーを直すまで`/compact`は同じエラーで失敗し続けます。まず、表示されているエラーを直してください。
- 会話を「コンパクトできない」（cannot be compacted）という趣旨のメッセージは、やり取りが1回しかなく、要約できる過去の内容がないことを意味します。`/clear`を使い、貼り付けるテキストを減らすか、添付を小さくするか、ツールを減らして送り直してください。
- `Input is too long for requested model`は、同じエラーのAmazon Bedrock版です。

コンパクトの実行中にClaudeを止めた場合は、何もコンパクトされていません。会話は変わっていないので、やはりコンパクトが必要です。

## 自動コンパクトが動かなかった理由

自動コンパクトはデフォルトでオンになっていて、この状態になる前に会話を要約するはずです。それでも要約されないことがあり、気のせいではありません。公開されている報告があります。

- [#66144](https://github.com/anthropics/claude-code/issues/66144)（未解決、v2.1.168）：コンテキストが100%に達しても自動コンパクトが起きず、手動で`/compact`するまでセッションが止まったままになる。報告者によると、約12のバージョンにわたって発生していて、`CLAUDE.md`に指示を書いても効果がなかった。
- [#63015](https://github.com/anthropics/claude-code/issues/63015)（未解決、v2.1.153）：ステータスラインは使用率100%と表示していたが、報告者が200Kを基準に自分で数えると約90%で、コンパクトは起きなかった。手動の`/compact`は成功した。
- [#46348](https://github.com/anthropics/claude-code/issues/46348)（クローズ済み、v2.1.100）：大きな添付の後、`Prompt is too long`が繰り返し出た。報告者は、大きな貼り付け1回で、しきい値を一気に飛び越えたのではないかと推測している。

混乱の一因は、「100%」が2つの違う意味を持ちうることです。ローカルのセッションでは、ステータスラインの`used_percentage`は、自動コンパクトがオンなら自動コンパクトのウィンドウを基準に、オフならコンテキストウィンドウ全体を基準に計算されます（v2.1.336より前は、常にウィンドウ全体が基準でした）。つまり100%は、「モデルの上限」ではなく「コンパクトが走る地点」を指している場合があります。2つのツールが違う数値を示すときは、何かが壊れていると判断する前に、それぞれが何を基準にしているかを確認してください。

しきい値そのものは、モデルごとに決まっています。[モデル設定のページ](https://code.claude.com/docs/en/model-config)によると、ネイティブで1Mのウィンドウを持つ現行モデルは400Kトークン付近でコンパクトし、拡張コンテキストなしのSonnet 4.6とOpus 4.6（および`CLAUDE_CODE_DISABLE_1M_CONTEXT=1`を指定した任意のモデル）は200Kの境界でコンパクトします。この値は、`/autocompact 500k`、`autoCompactWindow`設定、起動1回だけ有効な`claude --autocompact 500k`、または`CLAUDE_CODE_AUTO_COMPACT_WINDOW`で変更できます。

## 何がウィンドウを圧迫しているかを調べる

`/context`を実行してください。現在の使用状況が色付きのグリッドで表示され、何を削ればよいかが提案されます。すでに上限を超えている場合は、たとえば`Context exceeds the 200k-token limit by 94k tokens`のように、超過量も表示されます。

数値を常に表示しておきたい場合は、`/statusline`でステータスラインを設定します。更新のたびに`context_window.used_percentage`と`context_window.remaining_percentage`が渡されます（[ステータスラインのドキュメント](https://code.claude.com/docs/en/statusline)）。

## 必要な部分を失わずにコンパクトする

ただ`/compact`とだけ入力すると、何が重要かは要約する側の判断になります。もっとうまいやり方があります。以下は[コンテキストウィンドウのガイド](https://code.claude.com/docs/en/context-window)にある方法です。

1. 残したい内容を指定する：`/compact focus on the auth bug fix`。
2. 会話の一部だけを要約する：`/rewind`でメッセージを選び、**Summarize from here**（ここから後を要約）か**Summarize up to here**（ここまでを要約）を選びます。
3. 何も要約せずに空きを作る：使っていないMCPサーバーを`/mcp disable <name>`で無効にし、大きくなりすぎた`CLAUDE.md`ファイルを削ります（どれが重いかは`/context`でわかります）。

何が失われるかも知っておいてください。コンパクト後、Claude Codeはプロジェクトルートの`CLAUDE.md`と自動メモリを読み込み直し、最近変更したファイルを最大5つ再読します。それ以外は、何を試したか、何が失敗したか、その理由は何かも含めて、すべて要約になります。長いセッションでは、コンパクトの通知がまったくないまま、古いツール結果が消去されたという報告もあります（[#42542](https://github.com/anthropics/claude-code/issues/42542)）。

## 作業の途中で上限にぶつからないために

厄介なのは、これが都合のよいタイミングで起きることは決してない、という点です。モデルには自分のコンテキストがどれだけ埋まっているかが見えません。そのため85%の状態でも平気で大きなリファクタリングを始め、途中で力尽きます。

効果があるのは、余裕があるうちに自分でセッションを終えることです。80%前後になったら新しいことは始めず、手を付けているものを仕上げます。それからエージェントに、短い引き継ぎファイルをリポジトリに書いてもらいます。内容は、何が終わったか（コミットハッシュ付き）、何がどの順で残っているか、未完了のものがある理由です。次のセッションでは、コードに触れる前にそのファイルを読ませます。よいメモがある新しいセッションは、たいていコンパクトしたセッションより役に立ちます。

古い会話を`claude --resume`で細部まで含めて開き直せるようにもしたい場合は、[自動コンパクトをオフにし](https://compota334.github.io/relevio/ja/articles/claude-code-disable-auto-compact/)、[Claude Codeが30日後に会話記録を削除しないようにしてください](https://compota334.github.io/relevio/ja/articles/claude-code-deletes-conversations/)。

## 自動で任せたい場合

上の作業を手でやるのに疲れたので、私は[relevio](https://compota334.github.io/relevio/ja/)を作りました。無料でオープンソースの、Claude Codeプラグインです。ウィンドウがどれだけ埋まっているかを、使用済みと空きのトークン数で、最初のツール呼び出しのときと、その後は約10%ごとにエージェントに伝えます。80%になると、日付入りの引き継ぎメモでセッションを締めるためのチェックリストをエージェントに渡し、85%、90%、95%で再び警告し、99%では、あなたが確認するまでエージェントを止めます。また、あなたが同意すれば、Claude Codeの3つの自動コンパクトをオフにして`cleanupPeriodDays`を引き上げます。変更前の値に戻すこともできます。`/relevio:kickoff`を使えば、最新の引き継ぎメモから次のセッションを始められます。

できないこともあります。コンテキストウィンドウを大きくすることと、上で挙げた自動コンパクトのバグを直すことです。セッションが不意に終わるのではなく、意図したタイミングで終わるようにするだけです。

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
