<!-- Translated from README.md cd73313b5f22. If they differ, the English one is right. -->
# relevio

**Claude Codeの共有メモリ**。セッションが終わるたびに、エージェントが何をしたか、何が残っているか、それはなぜかを、あなたのリポジトリに書き残します。次のセッションはそこから始まります。開くのがあなたでも、チームの仲間でも、別のエージェントでも同じです。relevioは、2つのブランチが同じファイルを変更すると警告もします。そして、すべての会話を残します。希望すれば、暗号化したバックアップも作れます。

[English](../../README.md) · [Español](README.es.md) · [Português](README.pt-BR.md) · [简体中文](README.zh-Hans.md) · 日本語 · [한국어](README.ko.md) · [Русский](README.ru.md) · [Українська](README.uk.md)

![/kickoffで始まる実際のClaude Codeセッション。直前のセッションのメモを読み、何が残っているかを伝え、どこから続けるかを尋ねている](../assets/demo.gif)

## なぜ必要か

| 今 | relevioを使うと |
|---|---|
| セッションは毎回、前回どこで終わったかを知らないまま始まり、あなたはもう一度説明することになる | 前のセッションが残したメモを読み、どこまで進んでいたかを教えてくれる |
| 長い会話は要約に置き換えられ、合意したことが失われる | 何も勝手に要約されない。会話がいっぱいになる前に、エージェントが大事なことを書き残し、あなたは新しい会話を開いて、そこから続ける |
| Claude Codeは、ターミナルの会話を30日後に削除する | その削除はオフになる。それでもバグやディスクの故障で会話が失われた場合は、暗号化バックアップから取り戻せる |
| 2人の人、または2つのエージェントが、知らずに同じファイルを変更する | エージェントは最初の編集の前に、そのファイルに対するコミットがあるほかのブランチを探して、あなたに知らせる |
| あなたが席を外すと、エージェントは最初の質問で止まる | できることを先に進め、あなたへの質問はまとめて残しておく |

## できること

- **セッションごとの引き継ぎメモ**。これがそのメモ（handoff）です。何をしたか、何が残っているか、あなたが何を決めたか、何を二度と試さないかが書かれます。書くのは作業をしたエージェント自身で、別のモデルが要約するのではありません。ほかのファイルと同じように、読んで直せます。作業を終えるときに「引き継ぎメモを書いて」と言うか、会話の上限の約80%でrelevioが書くように求めるのに任せます。
- **すべての会話が残る**。何週間も後で古い会話を開き直して、なぜそうしたのかを尋ねることができます。`/relevio:revisit`が、話題から会話を探します。
- **会話の暗号化バックアップ**（オプション）。「暗号化コピーを設定して」と言います。すでにある会話から始めて、その後は新しい会話を、そのセッションが終わるたびに追加します。すべてあなたのコンピューター上で暗号化されます。自分のGoogle Drive、Dropbox、Backblaze B2、S3にも（同期フォルダー経由か、無料のプログラム`rclone`を使って）コピーを置くかどうかは、あなたが選べます。そこでは名前まで暗号化されます。新しいコンピューターにすべて戻すこともできます。鍵はパスフレーズと復旧キーの2つで、持っているのはあなただけです。両方を失うと、誰も開けません。[しくみ](../archive.md)。
- **チーム全体で1つの履歴**。引き継ぎメモは、コードと一緒にgitで運ばれます。あなたのメモがプッシュされれば、チームの仲間は、あなたのセッションが止まったところから続けられます。チームボードを出すように頼むと、引き継ぎメモのある未完了のブランチごとに、誰が、何を、どこまで進めたかが見えます。ファイルについての警告は、このコンピューターのコミットと、すでにプッシュされたコミットを見ています。コミットされていない作業、チームの仲間のプッシュされていないコミット、同じブランチにいる2つのエージェントは見えません。[チーム向けの説明](../teams.md)。
- **ほかのエージェントを率いるエージェントのための、チームモード**。ファイルがもう1つ増えて、プロジェクト全体の現状を示します。何が片付いていないか、誰が率いているか、何が決まったか、何があなたの対応待ちかです。どの行が古くなっているかは、relevioが知らせます。それぞれが別々に作業する人たちには、必要ありません。[2つの使い方](#2つの使い方)。
- **席を外しても続く作業**。「席を外すから、あとは自分で進めておいて」と言います。エージェントに新しい権限が与えられるわけではないので、許可を求める必要がある操作があれば、そこで止まることはあります。
- **残りの余裕がわかるエージェント**。エージェントは自分ではそれが見えません。relevioが伝えるので、最後まで終える余裕がないのに大きな作業を始めることがなくなります。

## 引き継ぎメモの例

このプロジェクトで実際に書かれた行を、短くして翻訳しました。

> **残っている作業（対応する順）**
> 1. GitHubのリモートがないプロジェクト：最初の`/kickoff`が止まり、メインブランチはどれかを尋ねる。以前の決定を変えることになるので、手を付ける前に確認すること。
>
> **もう試さないことと、その理由**
> - 失敗理由の中にURLを入れること：メッセージは150文字で切られるので、URLが最後まで届くことはない。

ほかのファイルと同じように、読んで、直して、プルリクエストでレビューできます。

## 共有されるものと、あなたの手元に残るもの

| | 置き場所 | 読める人 | 暗号化 |
|---|---|---|---|
| **引き継ぎメモとプロジェクトの状態** | あなたのリポジトリ内：`docs/handoff/`と`docs/STATE.md` | リポジトリを読める人全員。**公開リポジトリでは、誰でも** | なし |
| **会話の全文** | あなたのコンピューターの、Claude Codeが保存している場所 | あなた | なし |
| **暗号化バックアップ**（オプション） | あなたのコンピューター内と、希望すれば自分のクラウド | あなたの鍵を持つ人だけ | あり。あなたのコンピューター上にある、フォルダー名とサイズの一覧は暗号化されません |

relevioは、人と人の間で会話を共有しません。チームの仲間が受け取るのは引き継ぎメモで、会話ではありません。サーバーもアカウントもなく、コードも会話も誰にも送りません。初期設定のままなら、通信するのは、あなた自身のリモートからfetchするとき、新しいバージョンがあるか確認するとき、バージョンごとに1回プログラムをダウンロードするときだけです。[詳しくはこちら](faq.ja.md#コードや会話がどこかに送信されますか)。

## クイックスタート

**必要なもの**：Linux、macOS、Windowsのいずれかと、gitリポジトリになっているプロジェクト（`git init`で作れます）。Windowsでは[Git for Windows](https://git-scm.com/downloads/win)、Linuxでは`curl`も必要です。

**簡単な方法**：次の文をClaude Codeに貼り付けると、代わりにインストールしてくれます。

```
Install the relevio plugin for me. Run: claude plugin marketplace add compota334/relevio
Then run: claude plugin install relevio@relevio
If this folder is not a git repository, explain what that is and offer to make it one.
```

**または、手順どおりに**：

1. Claude Codeで次を入力します。

   ```
   /plugin marketplace add compota334/relevio
   /plugin install relevio@relevio
   ```

2. **新しいセッション**を開いて、あいさつしてみてください。relevioがあなたの言語で自己紹介し、このプロジェクトで何が有効になっているか、残りの機能を使うには何と言えばよいかを伝えます。
3. いつもどおり作業します。終わったら「引き継ぎメモを書いて」と言ってください。次回は`/relevio:kickoff`でセッションを開けば、そこから続きます。

ほとんどのプロジェクトでは、これだけで十分です。リモートがない場合は、どれがメインブランチかをエージェントが一度だけ尋ねます。1つのリポジトリでほかの人とrelevioを共有する場合や、ZCodeやCodexで使う場合は、[docs/install.md](../install.md)をご覧ください。

## あなたのコンピューターで変わること

- **Claude Codeの2つの動作が、すべてのプロジェクトで変わります**：古い会話を削除しなくなり、長い会話を要約に置き換えなくなります。変更するときは、relevioがあなたに伝えます。内容は`~/.claude/settings.json`の4行で、アンインストールしても残ります。[どの行か](../reference.md#claude-codes-automatic-compaction-is-turned-off)。会社がこれらの設定を管理している場合は、会社の設定が優先されます。
- **いっぱいになった会話は、要約されずに止まります**。そのためエージェントは、ずっと手前で引き継ぎメモを書くように指示されます。必要なときは、これまでどおり`/compact`を入力できます。
- **約7 MBのプログラム**が入ります。このリポジトリのリリースからダウンロードし、チェックサムが公開されているものと一致する場合にだけ使います。
- **あなたのリポジトリにコミットが増えます**：エージェントは引き継ぎメモをそのつどコミットし、あなたの作業と一緒にプッシュします。クライアントのリポジトリの場合や、自分だけのものにしておきたい場合は、プラグインをインストールせず、[`--private`を付けたスクリプトインストーラー](../install.md#option-2-script-installer-one-repo-shared-with-your-team)を使ってください。`.gitignore`の数行で、引き継ぎメモをgitの対象外にします。1つのプロジェクトで両方を使わないでください。
- **取り外すには**：`claude plugin uninstall relevio@relevio`。引き継ぎメモとバックアップは残ります。relevioは無料のオープンソースで、MITライセンスです。

## ほかの方法との比較

| | 何のためのものか | relevioが加えるもの |
|---|---|---|
| **CLAUDE.mdと自動メモリ** | ルール、好み、プロジェクトについての長く変わらない事実 | 今日、作業がどこまで進んでいるか。両方使ってください |
| **`claude --resume`** | 1つの会話を、それがあるコンピューターで開き直す | どのセッションでも、どの仲間でも、そこから始められるメモ。会話も残っているので、再開できます |
| **claude-memなどのメモリツール** | すべてを自動で記録し、検索する | 作業をした本人が書く、確認できる1つのメモ。すべてを対象にした検索機能はありません |

[8つのツールの比較](https://compota334.github.io/relevio/articles/claude-code-session-memory-tools-compared/)と、それぞれをどんなときに選ぶか。

## 2つの使い方

| | エージェントを1つずつ | チームモード |
|---|---|---|
| **向いている場面** | あなたと1つのセッション | ほかのエージェントを率いるエージェントがいる、または複数のセッションを同時に動かす |
| **始め方** | 最初から有効 | 「チームモードをオンにして」と言います。「relevioって何？」と聞けば、このプロジェクトに向いているかどうかも教えてくれます |
| **次のセッションにわかること** | 前のセッションが残したこと | プロジェクト全体の現状、誰が率いているか、何が片付いていないか、何があなたの対応待ちか |
| **増えるもの** | セッションごとの引き継ぎメモ（`docs/handoff/`） | さらにファイルが1つ、`docs/STATE.md`。古くならないようにrelevioが確認します |

どちらもインストールするものは同じで、あとから変えられます。`docs/STATE.md`を削除すれば、チームモードは終わります。relevioがエージェントを起動したり、指示を出したりすることはありません。それはあなたや、Claude Code、すでに使っているツールの役割です。relevioは、エージェントが知っていることが失われないようにします。[チームモードの詳細](../reference.md#team-mode-a-project-led-by-one-agent)。

## 対応環境

| | 引き継ぎメモとチームモード | コンテキスト使用量の通知 | 不在時の自律作業、暗号化アーカイブ |
|---|---|---|---|
| **Claude Code** | 対応 | 対応 | 対応 |
| **ZCode** | 対応。ただし、チームを率いるセッションがまだ開いているかどうかをrelevioは判別できません | フックを有効にすれば対応。`python3`が必要です | 非対応 |
| **Codex**（実験的、Windowsは非対応） | 対応。ただし、チームを率いるセッションがまだ開いているかどうかをrelevioは判別できません | 対応 | 非対応 |

## 向いていない場合

- セッションが短く、互いに関係がない場合。引き継ぐものがありません。
- いっぱいになった会話を、そのまま自動で続けたい場合。relevioは自動要約をあえてオフにし、引き継ぎメモから新しいセッションを始めます。
- 多数のエージェントを起動して指揮するツールがほしい場合。relevioはそれをしません。
- これまでの作業すべてを検索したい場合。claude-memのようなメモリツールが向いています。

## ドキュメント

- [インストール、更新、アンインストール](../install.md)と、プロジェクトに追加されるもの
- [しくみと日々の使い方](../how-it-works.md)
- [チーム：ブランチ、ボード、誰が何を変更したか](../teams.md)
- [リファレンス：すべてのメッセージ、設定、制限](../reference.md)
- [暗号化アーカイブ](../archive.md)
- [よくある質問](faq.ja.md)
- [ZCode移植版の動作をどう実測したか](../2026-08-26_zcode-investigation.md)

relevioはrelevio自身を使って開発しています。その[引き継ぎメモ](../handoff/)と[プロジェクトの状態](../STATE.md)も、このリポジトリにあります（スペイン語）。

## ガイド

より詳しい解説です。まず手作業での解決方法を示し、出典へのリンクも付けています（記事は英語です）。

- [How to back up every Claude Code conversation, encrypted](https://compota334.github.io/relevio/articles/back-up-claude-code-conversations/)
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

## ライセンス

[MIT](../../LICENSE)
