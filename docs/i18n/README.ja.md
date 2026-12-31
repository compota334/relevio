<!-- Translated from README.md ea6eb39abb20. If they differ, the English one is right. -->
# relevio

**エージェントチームの共有メモリ**。relevioは、Claude Codeのセッションが作業を引き継ぐための場所を1か所用意します。何が終わったか、何が残っているか、誰が何を担当しているか、何があなたの対応待ちかを、実際に作業したエージェントがMarkdownで書き、リポジトリの中に残します。セッションが1つでも、たくさんあっても使えます。別のモデルもデータベースも、動かし続けるサービスも必要ありません。

[English](../../README.md) · [Español](README.es.md) · [Português](README.pt-BR.md) · [简体中文](README.zh-Hans.md) · 日本語 · [한국어](README.ko.md) · [Русский](README.ru.md) · [Українська](README.uk.md)

![/kickoffで始まる実際のClaude Codeセッション。直前の引き継ぎメモを読み、ブランチ、バージョン、アーカイブを確認し、残っている作業を一覧にして、どこから続けるかを尋ねている](../assets/demo.gif)

## なぜ必要か

セッションは毎回ゼロから始まります。エージェントが1つなら、昨日のセッションが知っていたことをもう一度説明することになります。複数なら、互いの作業をやり直し、同じファイルを変更し、あなたへの質問をもう閉じたウィンドウに残していきます。

relevioを使うと、どのセッションも**handoff**（引き継ぎメモ）を残して終わります。何をしたか、何が残っているか、それはなぜかを書いた短いファイルです。次のセッションは、誰が開いてもそこから始まります。

## 引き継ぎメモの例

このプロジェクトで実際に書かれたものを、短くして翻訳しました。

> **残っている作業（対応する順）**
> 1. GitHubのリモートがないプロジェクト：最初の`/kickoff`が止まり、メインブランチはどれかを尋ねる。以前の決定を変えることになるので、手を付ける前に確認すること。
>
> **もう試さないことと、その理由**
> - 失敗理由の中にURLを入れること：メッセージは150文字で切られるので、URLが最後まで届くことはない。

ほかのファイルと同じように、読んで、直して、プルリクエストでレビューできます。

## クイックスタート

**必要なもの**：Linux、macOS、Windowsのいずれかと、gitリポジトリになっているプロジェクト（`git init`で作れます）。Windowsでは[Git for Windows](https://git-scm.com/downloads/win)、Linuxでは`curl`も必要です。

1. Claude Codeで次を実行します。

   ```
   /plugin marketplace add compota334/relevio
   /plugin install relevio@relevio
   ```

2. **新しいセッション**を開いて、あいさつしてみてください。relevioがあなたの言語で自己紹介し、このプロジェクトで何が有効になっているか、残りの機能を使うには何と言えばよいかを伝えます。
3. いつもどおり作業します。終わったら「引き継ぎメモを書いて」と言ってください。次回は`/relevio:kickoff`でセッションを開けば、そこから続きます。

ほとんどのプロジェクトでは、これだけで十分です。リモートがない場合は、どれがメインブランチかをエージェントが一度だけ尋ねます。1つのリポジトリでほかの人とrelevioを共有する場合や、ZCodeやCodexで使う場合は、[docs/install.md](../install.md)をご覧ください。

## 2つの使い方

| | エージェントを1つずつ | チームモード |
|---|---|---|
| **向いている場面** | あなたと1つのセッション | ほかのエージェントを率いるエージェントがいる、または複数のセッションを同時に動かす |
| **始め方** | 最初から有効 | 「チームモードをオンにして」と言います。「relevioって何？」と聞けば、このプロジェクトに向いているかどうかも教えてくれます |
| **次のセッションにわかること** | 前のセッションが残したこと | プロジェクト全体の現状、誰が率いているか、何が片付いていないか、何があなたの対応待ちか |
| **増えるもの** | セッションごとの引き継ぎメモ（`docs/handoff/`） | さらにファイルが1つ、`docs/STATE.md`。古くならないようにrelevioが確認します |

どちらもインストールするものは同じで、あとから変えられます。`docs/STATE.md`を削除すれば、チームモードは終わります。relevioがエージェントを起動したり、指示を出したりすることはありません。それはあなたや、Claude Code、すでに使っているツールの役割です。relevioは、エージェントが知っていることが失われないようにします。[チームモードの詳細](../reference.md#team-mode-a-project-led-by-one-agent)。

## できること

- **作業をいちばんよく知るエージェントが引き継ぎメモを書く**。会話が80%まで埋まったとき、またはあなたが頼んだときに、作業をしたエージェント自身が書き残します。別のモデルが要約することはありません。
- **衝突が減る**。最初の編集の前に、ほかの未マージのブランチに同じファイルを変更したコミットがないかをエージェントが確認します。1セッションにつき1ブランチで使うと、いちばん効果があります。引き継ぎメモのあるブランチはボードに表示され、誰が、何を、どこまで進めたかがわかります。
- **コンテキストの残量がわかるエージェント**。エージェントには自分のコンテキストウィンドウが見えません。relevioがそれを伝えます。
- **席を外しても作業が進む**。「席を外すから、あとは自分で進めておいて」と言えば、あなたへの質問は1か所にまとめて残しておきます（Claude Codeのみ）。
- **会話が残る**。Claude Codeはターミナルで開いたセッションを30日後に削除し、長い会話を要約に置き換えます。relevioはこの両方の設定を変更し、そのことをあなたに伝えます。暗号化アーカイブもオプションで使えます。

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

## データの扱い

relevioにはサーバーがなく、コードも会話も誰にも送りません。引き継ぎメモはリポジトリ内のファイルです。エージェントがコミットし、あなた自身のリモートにプッシュするので、**公開リポジトリでは引き継ぎメモも公開されます**。relevioは、リモートからのfetch、新しいバージョンの確認、バージョンごとに1回のプログラムのダウンロードのために通信します。ダウンロードしたプログラムは、公開されているチェックサムと照合します。オプションのアーカイブは、暗号化したコピーをあなたが選んだ場所にも保存できます。[詳しくはこちら](faq.ja.md#コードや会話がどこかに送信されますか)。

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
