<!-- Translated from site/articles/claude-code-session-memory-tools-compared.md 1a860a2d724f. If they differ, the English one is right. -->
---
title: "Claude Codeのセッション間メモリ：8ツールを比較"
published: false
description: "Claude Codeはセッションをまたぐと何も覚えていません。標準の自動メモリから引き継ぎプラグインまで8つのツールを比較し、選び方を紹介します。"
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ja/articles/claude-code-session-memory-tools-compared/
---

Claude Codeの新しいセッションは、いつも空のコンテキストウィンドウから始まります。これを解決するツールは、2種類に分けられます。メモリツールは、作業中の出来事を記録し、自動で読み込み直します。Claude Code標準の自動メモリ、claude-mem、claude-rememberがこれにあたります。引き継ぎ（handoff）ツールは、セッションの終わりにエージェントにメモを書かせ、次のセッションはそのメモから始まります。claude-handoff、cc-handoff、auto-handoff、handover、relevioがこちらです。

手間をかけず、とにかく覚えていてほしいなら、メモリツールを選んでください。セッションの区切りごとに、読んで確認し、直せるメモがほしいなら、引き継ぎツールを選んでください。

状況別の簡単なまとめです。

- 設定なしで使いたく、主に好みやプロジェクトのルールを定着させたい：CLAUDE.mdと自動メモリ。Claude Codeに最初から入っています。
- 自動記録と検索がほしく、Codex、Cursor、OpenCodeも使う：claude-mem。
- 毎日の要約を自動で作り、プロジェクトフォルダー内に保存したい：claude-remember。
- 次のセッションも開いてくれる`/handoff`コマンドがほしい：claude-handoff。
- 引き継ぎメモをリポジトリの外に置き、頼んだときだけ読み込みたい：cc-handoff。
- セッションの途中で席を外すことが多い：auto-handoffは、50分間操作がないと引き継ぎメモを書きます。
- 学んだことと行き止まりを、1つの文書に蓄積していきたい：handover。
- セッションごとの引き継ぎメモをgitにコミットし、チーム向けにブランチごとのレーンを持ち、コンパクトと30日後の削除をオフにしたい：relevio。

8つを並べて比較します。

| ツール | 誰が、いつメモを書くか | 保存場所 |
|---|---|---|
| **CLAUDE.mdと自動メモリ** | 前者はあなたが、後者はClaudeが作業中に書く | リポジトリ内と`~/.claude/projects/<project>/memory/` |
| **claude-mem** | 2つ目のエージェントが、作業中に | データベース`~/.claude-mem/claude-mem.db` |
| **claude-remember** | Haikuが、毎日の要約として | プロジェクト内の`.remember/` |
| **claude-handoff** | エージェントが、`/handoff`と入力したときに | `~/.claude/projects/<encoded-cwd>/memory/` |
| **cc-handoff** | エージェントが、`/handoff`と入力したときに | `~/.claude/handoffs/<project>/` |
| **auto-handoff** | エージェントが、50分間の無操作の後に | `docs/handoffs/`（コミットしない） |
| **handover** | エージェントが、`/handover`と入力したときに | 1つのファイル`.claude/handover.md` |
| **Relevio** | エージェントが、セッションの終わりに | `docs/handoff/`（gitにコミット） |

利害関係の開示：relevioは私が作りました。公平を期すため、以下の説明はすべて、各ツール自身のREADMEやドキュメントに基づいています。2026年12月3日に確認しました（relevioの説明は12月30日に更新）。スター数はGitHub APIによる2026年12月の値です。

## 標準機能：CLAUDE.mdと自動メモリ

Claude Codeには、独自の仕組みが2つあります（[ドキュメント](https://code.claude.com/docs/en/memory)）。CLAUDE.mdには、あなたが指示を書きます。`~/.claude/CLAUDE.md`はすべてのプロジェクト向け、`./CLAUDE.md`は1つのプロジェクト向けで、gitで共有されます。どのセッションでも読み込まれます。

自動メモリは、あなたの訂正や好みをもとに、Claude自身が書くメモです。`~/.claude/projects/<project>/memory/`にあり、あなたのマシンに残り、リポジトリのすべてのworktreeで共有されます。セッション開始時に、`MEMORY.md`の最初の200行または25KBが読み込まれます。ローカルのセッションではデフォルトでオンです。`/memory`で切り替えるか、`autoMemoryEnabled: false`を設定します。

インストールは不要で、以下のどのツールとも併用できます。あなたやプロジェクトについての長く変わらない事実のための仕組みで、「昨日どこまで進んだか」のためのものではありません。

## claude-mem

この中の大物で、スター数は121,580です。[README](https://github.com/thedotmack/claude-mem)の言葉を訳すと、「隣で2つ目のエージェントを動かし、作業中にメモを取らせる」ツールです。フックが各ツール呼び出しをローカルのワーカーに渡し、オブザーバーがその活動を観察記録に変え、エージェントはMCPツールとmem-searchスキルでそれを検索します。新しいセッションは、関連する観察記録のコンパクトな索引を受け取り、詳細は必要に応じて取得します。メモリの注入は、プロジェクトの2回目のセッションから始まります。

保存先はSQLiteの`~/.claude-mem/claude-mem.db`で、キーワード検索に加えて、Chromaによる意味検索も使えます。クラウド同期はオプトインです。匿名の利用統計はデフォルトでオンですが、オフにできます。インストール前に知っておくとよい点です。

`npx claude-mem install`、または`/plugin marketplace add thedotmack/claude-mem`の後に`/plugin install claude-mem`でインストールします。オブザーバーは、ホスティングサービス（30日間の試用）、自分のOpenRouterやGeminiのキー、Anthropicのプランのいずれかで動かせます。Codex、Cursor、OpenCodeなどのエージェントにも対応しています。Apache-2.0。

## claude-remember

セッションを自動で保存し、Haikuを使って階層的な日次の要約に圧縮します。頼まなくても、SessionStartフックが読み込み直します（[README](https://github.com/Digital-Process-Tools/claude-remember)）。ファイルはプロジェクト内の`.remember/`（外部保存モードでは`~/.remember/<slug>/`）に置かれます。`remember.md`が前回のセッションのメモで、ほかに`now.md`、`today-*.md`、`recent.md`、`archive.md`があります。

`/plugin marketplace add Digital-Process-Tools/claude-marketplace`の後に`/plugin install remember@dpt-plugins`でインストールします。Python 3.9以上、`jq`、Haikuを使えるClaude CLIが必要です。READMEによる見積もりでは、セッションの保存1回あたり0.01ドル未満です。ライセンスは独自の「Community License」で、LICENSEファイルによれば個人、教育、社内業務での利用は無料です。気になる場合は目を通してください。スター数は219です。

## claude-handoff (392fyc)

会話を、それだけで完結する「Starting Prompt」（開始プロンプト）に変える`/handoff`スキルです（[README](https://github.com/392fyc/claude-handoff)）。自動メモリのフォルダー内の`~/.claude/projects/<encoded-cwd>/memory/session-handoff.md`に保存します。`claude`を実行する新しいターミナルタブを開くこともでき、そこではSessionStartフックが引き継ぎ内容を注入します。動くのは、`/handoff`と入力したときだけです。

`claude plugin marketplace add 392fyc/claude-handoff`の後に`claude plugin install claude-handoff@claude-handoff`でインストールします。Python 3.8以上で、標準ライブラリのみを使います。MIT。

## cc-handoff (rhuss)

`/handoff`で、5つのセクション（Session Summary、Key Decisions、Unfinished Work、Context & Gotchas、Next Steps）を持つ叙述形式の文書を書きます（[README](https://github.com/rhuss/cc-handoff)）。引き継ぎメモはYAMLフロントマター（プロジェクト、タイムスタンプ、ブランチ、概要）付きで`~/.claude/handoffs/<project>/`に保存されるため、リポジトリには入りません。セッション開始時にフックが未処理の件数を知らせ、「load handoff」か「load latest handoff」と言って読み込みます。読み込んだものは`consumed/`に移動します。保持の上限は設定できます。

リポジトリをクローンして`make install`を実行し、インストールします。Apache-2.0。

## auto-handoff (obie)

特定の問題を解決するツールです。席を離れて、セッションが冷めてしまう問題です。50分間操作がないと、1時間有効のプロンプトキャッシュがまだ温かいうちに、引き継ぎコマンドを実行します（[README](https://github.com/obie/auto-handoff)）。同梱のスキルが`docs/handoffs/<timestamp>-<slug>.md`（目標、状況、決定事項、行き止まり、ファイル、次の手順、未解決の質問）を書き、何もコミットしません。無操作時間とコマンドは設定できるので、代わりに別のツールの引き継ぎを起動することもできます。

`/plugin marketplace add obie/auto-handoff`の後に`/plugin install auto-handoff@auto-handoff`でインストールします。function hooksのプラグインAPIを使っており、READMEはこれを早期アクセス版と呼んでいます。MIT、スター数は106です。

## handover (marcj)

handoverは、セッションごとに1ファイルではなく、`.claude/handover.md`という1つの文書を育て続けます。そこに、学んだこと、行き止まり、世代ごとのログが蓄積されます（[README](https://github.com/marcj/handover)）。コンテキストが80%前後になったら`/handover`を実行します。実行のたびにWIPコミットも作られます。実行せずに閉じたセッションは、`/takeover`で回復できます。コンテキスト使用量を表示するオプションのステータスラインもあります。次のエージェントは、`.claude/handover.md`を読むように指示すると始まります。このファイルには初期化のチェックリストも含まれます。

リポジトリからインストールするようClaudeに頼むか、スキルのファイルを`.claude/skills/`にコピーします。READMEによるとMITです。

## Relevio

私が作ったものなので、そのつもりで読んでください（[README](https://github.com/compota334/relevio)）。どのセッションも、書かれた引き継ぎメモで終わります。セッションごとに日付入りのファイルが`docs/handoff/`に1つでき、gitにコミットされます。ヘッダー（日付、ブランチ、コミット範囲、触れた領域、`claude --resume`コマンド）は、モデルが書くのではなくgitから算出します。生成される索引はコミットの対象外で、すべてのブランチの引き継ぎメモが一覧になります。

あなたが同意すれば、Claude Codeのデフォルトも2つ変えます。会話が30日後に削除されないように`cleanupPeriodDays`を36500に設定し、3つの自動コンパクトをオフにします。コンテキストの使用量は約10%ごとにトークン数でエージェントに伝え、80%で締めのチェックリストを渡します。オプションのアーカイブは、すべての会話をageで暗号化したコピーを`~/.relevio/`に保存します。

始めるときは、`/relevio:kickoff`が自分のブランチの最新の引き継ぎメモを読み、そこから続けます。どのブランチを続けるかを尋ねるのは、直近の作業が別のブランチに残っている場合だけです。チームでは、ブランチごとに独立したレーンになります（[チーム向け](https://github.com/compota334/relevio/blob/main/docs/teams.md)）。Linux、macOS、Windowsで動き、gitリポジトリが必要です。Claude Codeのほか、ZCodeで使え、Codexには実験的に対応しています。MIT。

## Relevioが向かないケース

- 過去のセッションを検索したい場合。Relevioには、意味検索も全文検索もありません。`/relevio:revisit`は、引き継ぎメモの索引からセッションを探します。claude-memには、キーワード検索と意味検索があります。
- ひとりでに書かれるメモリがほしい場合。Relevioが引き継ぎメモを書くのは、セッションの終わりだけです。あなたが頼むか、80%の警告がエージェントに促します。自動メモリ、claude-mem、claude-rememberは、作業しながら記録します。
- gitリポジトリで作業していない場合。Relevioの引き継ぎメモはgitの中にあります。
- 長いセッションをそのまま自動で続けたい場合。Relevioはコンパクトをオフにすることを勧めていて、オフにすると、ウィンドウがいっぱいになったセッションは、要約されずに停止します（[理由](https://compota334.github.io/relevio/ja/articles/claude-code-disable-auto-compact/)）。
- Claude CodeとZCode以外に、CursorやOpenCodeなどのエージェントを使う場合。RelevioのCodex対応は実験的です。Linux上の本物のCodexを模擬モデルで動かして試しただけで、日常の作業ではまだ使っていません。暗号化アーカイブは、Codexの会話を保存しません。claude-memは、Codex、Cursor、OpenCodeなどに対応しています。

## 組み合わせて使う

これらのツールは、排他的ではありません。CLAUDE.mdはどれとも併用でき、auto-handoffは別のプラグインの引き継ぎコマンドを起動できます。どれを選ぶにしても、古い会話がClaude Codeのデフォルトである30日後のクリーンアップで消えないかを確認してください（[詳細](https://compota334.github.io/relevio/ja/articles/claude-code-deletes-conversations/)）。

Relevioを試すには：

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
