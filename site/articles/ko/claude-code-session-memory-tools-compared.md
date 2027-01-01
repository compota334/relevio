<!-- Translated from site/articles/claude-code-session-memory-tools-compared.md e57fb7d211f4. If they differ, the English one is right. -->
---
title: "Claude Code 세션 간 메모리 유지: 도구 8개 비교"
published: false
description: "Claude Code는 세션이 바뀌면 모든 것을 잊습니다. 기본 자동 메모리부터 핸드오프 플러그인까지, 이를 해결하는 도구 8개와 상황별 선택 기준을 정리했습니다."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ko/articles/claude-code-session-memory-tools-compared/
---

Claude Code의 새 세션은 항상 빈 컨텍스트 윈도우로 시작합니다. 이를 해결하는 도구는 두 종류입니다. 메모리 도구는 작업하는 동안 일어난 일을 기록하고 알아서 다시 불러옵니다. Claude Code에 내장된 자동 메모리, claude-mem, claude-remember가 여기에 속합니다. 핸드오프 도구는 세션이 끝날 때 에이전트가 메모를 쓰게 하고, 다음 세션은 그 메모에서 시작합니다. claude-handoff, cc-handoff, auto-handoff, handover, relevio가 여기에 속합니다.

아무것도 하지 않아도 알아서 기억해 주기를 원한다면 메모리 도구를 고르세요. 세션이 바뀌는 지점마다 직접 확인하고 고칠 수 있는, 읽기 좋은 메모를 원한다면 핸드오프 도구를 고르세요.

상황별 요약은 다음과 같습니다.

- 설정 없이 쓰고 싶고, 주로 선호 사항과 프로젝트 규칙만 유지되면 되는 경우: Claude Code에 이미 있는 CLAUDE.md와 자동 메모리.
- 자동 기록과 검색을 원하고, Codex, Cursor, OpenCode도 함께 쓰는 경우: claude-mem.
- 프로젝트 폴더 안에 저장되는 일별 자동 요약: claude-remember.
- 다음 세션까지 대신 열어 주는 `/handoff` 명령: claude-handoff.
- 저장소 밖에 보관하고 요청할 때만 불러오는 핸드오프: cc-handoff.
- 세션 도중에 자주 자리를 뜨는 경우: 50분 동안 입력이 없으면 auto-handoff가 핸드오프를 씁니다.
- 배운 점과 막다른 길을 쌓아 가는 문서 하나: handover.
- git에 커밋되는 세션당 핸드오프 하나, 팀을 위한 브랜치별 흐름, 압축과 30일 삭제 해제: relevio.

여덟 가지를 나란히 놓으면 이렇습니다.

| 도구 | 누가, 언제 메모를 쓰는가 | 보관 위치 |
|---|---|---|
| **CLAUDE.md와 자동 메모리** | 앞의 것은 사용자가 쓰고, 뒤의 것은 Claude가 작업하면서 씀 | 저장소 안, 그리고 `~/.claude/projects/<project>/memory/` |
| **claude-mem** | 두 번째 에이전트가 작업 중에 | 데이터베이스 `~/.claude-mem/claude-mem.db` |
| **claude-remember** | Haiku가 일별 요약으로 | 프로젝트 안의 `.remember/` |
| **claude-handoff** | `/handoff`를 입력하면 에이전트가 | `~/.claude/projects/<encoded-cwd>/memory/` |
| **cc-handoff** | `/handoff`를 입력하면 에이전트가 | `~/.claude/handoffs/<project>/` |
| **auto-handoff** | 50분간 입력이 없으면 에이전트가 | `docs/handoffs/`, 커밋하지 않음 |
| **handover** | `/handover`를 입력하면 에이전트가 | 파일 하나, `.claude/handover.md` |
| **relevio** | 세션이 끝날 때 에이전트가 | `docs/handoff/`, git에 커밋 |

미리 밝힙니다. relevio는 제가 만들었습니다. 공정을 기하기 위해, 아래의 모든 설명은 각 도구의 README나 문서에서 가져왔으며 2026년 12월 3일에 읽은 내용입니다(relevio의 설명은 12월 30일에 갱신했습니다). 스타 수는 2026년 12월 GitHub API 기준입니다.

## 기본 내장: CLAUDE.md와 자동 메모리

Claude Code에는 자체 메커니즘이 두 가지 있습니다([문서](https://code.claude.com/docs/en/memory)). CLAUDE.md에는 사용자가 작성하는 지시가 담깁니다. `~/.claude/CLAUDE.md`는 모든 프로젝트용이고, `./CLAUDE.md`는 한 프로젝트용으로 git을 통해 공유합니다. 모든 세션에서 불러옵니다.

자동 메모리에는 사용자의 정정과 선호를 바탕으로 Claude가 직접 쓰는 메모가 담깁니다. `~/.claude/projects/<project>/memory/`에 있고, 내 컴퓨터에 남으며, 한 저장소의 모든 worktree가 공유합니다. 세션을 시작할 때 `MEMORY.md`의 처음 200줄 또는 25KB를 불러옵니다. 로컬 세션에서는 기본으로 켜져 있으며, `/memory`로 켜고 끄거나 `autoMemoryEnabled: false`를 설정합니다.

설치할 것이 없고, 아래의 모든 도구와 함께 쓸 수 있습니다. 사용자와 프로젝트에 관한 오래가는 사실을 위한 것이지, "어제 어디까지 했더라"를 위한 것이 아닙니다.

## claude-mem

스타 121,580개로, 이 중 가장 덩치가 큽니다. README의 표현을 빌리면 "곁에서 두 번째 에이전트를 함께 돌려 작업하는 동안 메모를 하게" 합니다([README](https://github.com/thedotmack/claude-mem)). 훅이 도구 호출을 하나하나 로컬 워커에게 넘기고, 관찰자(observer)가 그 활동을 관찰 기록으로 바꾸며, 에이전트는 MCP 도구와 mem-search 스킬로 이를 검색합니다. 새 세션은 관련 관찰 기록의 간결한 색인을 받고, 세부 내용은 필요할 때 가져옵니다. 메모리 주입은 프로젝트의 두 번째 세션부터 시작됩니다.

저장소는 `~/.claude-mem/claude-mem.db`의 SQLite이며, Chroma가 키워드 검색에 의미 검색을 더합니다. 클라우드 동기화는 선택해야 켜집니다. 익명 사용 통계는 기본으로 켜져 있고 끌 수 있는데, 설치 전에 알아 둘 만한 점입니다.

`npx claude-mem install`로 설치하거나, `/plugin marketplace add thedotmack/claude-mem`에 이어 `/plugin install claude-mem`을 실행합니다. 관찰자는 호스팅 서비스(30일 체험), 자신의 OpenRouter 또는 Gemini 키, 또는 Anthropic 요금제로 구동할 수 있습니다. Codex, Cursor, OpenCode 등 다른 에이전트에서도 작동합니다. Apache-2.0.

## claude-remember

세션을 자동으로 저장하고, Haiku로 압축해 계층형 일별 요약을 만들며, SessionStart 훅이 요청 없이도 다시 불러옵니다([README](https://github.com/Digital-Process-Tools/claude-remember)). 파일은 프로젝트 안의 `.remember/`에 있습니다(외부 저장 모드에서는 `~/.remember/<slug>/`). `remember.md`가 직전 세션의 메모이고, 그다음이 `now.md`, `today-*.md`, `recent.md`, `archive.md`입니다.

`/plugin marketplace add Digital-Process-Tools/claude-marketplace`에 이어 `/plugin install remember@dpt-plugins`로 설치합니다. Python 3.9 이상, `jq`, Haiku를 쓸 수 있는 Claude CLI가 필요합니다. README는 세션 저장 한 번에 0.01달러 미만으로 추산합니다. 라이선스는 자체 "Community License"로, LICENSE 파일에 따르면 개인, 교육, 사내 업무 용도로는 무료이므로 이 점이 중요하다면 읽어 보세요. 스타 219개.

## claude-handoff (392fyc)

대화를 그 자체로 완결된 "Starting Prompt"(시작 프롬프트)로 바꾸는 `/handoff` 스킬입니다([README](https://github.com/392fyc/claude-handoff)). 자동 메모리 폴더 안의 `~/.claude/projects/<encoded-cwd>/memory/session-handoff.md`에 저장합니다. `claude`를 실행하는 새 터미널 탭을 열 수 있고, 거기서 SessionStart 훅이 핸드오프를 주입합니다. `/handoff`를 입력할 때만 실행됩니다.

`claude plugin marketplace add 392fyc/claude-handoff`에 이어 `claude plugin install claude-handoff@claude-handoff`로 설치합니다. Python 3.8 이상, 표준 라이브러리만 사용합니다. MIT.

## cc-handoff (rhuss)

`/handoff`는 Session Summary, Key Decisions, Unfinished Work, Context & Gotchas, Next Steps의 다섯 섹션으로 된 서술형 문서를 씁니다([README](https://github.com/rhuss/cc-handoff)). 핸드오프는 YAML 프런트 매터(프로젝트, 타임스탬프, 브랜치, 요약)를 달고 `~/.claude/handoffs/<project>/`에 저장되므로 저장소에는 들어가지 않습니다. 세션을 시작하면 훅이 대기 중인 핸드오프가 몇 개인지 알려 주고, 사용자가 "load handoff" 또는 "load latest handoff"라고 말합니다. 불러온 것은 `consumed/`로 옮겨지며, 보존 한도는 설정할 수 있습니다.

저장소를 클론한 뒤 `make install`을 실행해 설치합니다. Apache-2.0.

## auto-handoff (obie)

특정한 문제 하나를 해결합니다. 자리를 뜨면 세션이 식어 버리는 문제입니다. 50분 동안 입력이 없으면, 1시간짜리 프롬프트 캐시가 아직 살아 있을 때 핸드오프 명령을 실행합니다([README](https://github.com/obie/auto-handoff)). 함께 제공되는 스킬이 `docs/handoffs/<timestamp>-<slug>.md`(목표, 상태, 결정, 막다른 길, 파일, 다음 단계, 남은 질문)를 작성하며, 아무것도 커밋하지 않습니다. 대기 시간과 명령은 설정할 수 있어서, 다른 도구의 핸드오프를 대신 실행하게 할 수도 있습니다.

`/plugin marketplace add obie/auto-handoff`에 이어 `/plugin install auto-handoff@auto-handoff`로 설치합니다. 함수 훅 플러그인 API를 사용하는데, README는 이를 얼리 액세스라고 밝힙니다. MIT, 스타 106개.

## handover (marcj)

세션마다 파일을 만드는 대신, handover는 살아 있는 문서 하나 `.claude/handover.md`를 유지하며 배운 점, 막다른 길, 세대 기록을 쌓아 갑니다([README](https://github.com/marcj/handover)). 컨텍스트가 80% 정도일 때 `/handover`를 실행하며, 실행할 때마다 WIP 커밋도 만듭니다. 핸드오버 없이 닫힌 세션은 `/takeover`로 복구합니다. 컨텍스트 사용량을 보여 주는 상태 표시줄도 선택해 쓸 수 있습니다. 다음 에이전트는 `.claude/handover.md`를 읽으라고 말하면 시작하며, 이 파일에는 초기화 체크리스트가 들어 있습니다.

Claude에게 저장소에서 설치해 달라고 하거나, 스킬 파일을 `.claude/skills/`에 복사해 설치합니다. README에 따르면 MIT.

## relevio

제가 만든 것이니, 그 점을 감안하고 읽어 주세요([README](https://github.com/compota334/relevio)). 모든 세션은 글로 쓴 핸드오프로 끝나며, 세션당 날짜가 붙은 파일 하나가 `docs/handoff/`에 저장되고 git에 커밋됩니다. 헤더(날짜, 브랜치, 커밋 범위, 건드린 영역, `claude --resume` 명령)는 모델이 쓰는 것이 아니라 git에서 계산하며, 자동 생성되는 색인이 모든 브랜치의 핸드오프를 나열합니다. 이 색인은 커밋에 포함되지 않습니다.

또한 사용자가 동의하면 Claude Code의 기본값 두 가지를 바꿉니다. `cleanupPeriodDays`를 36500으로 설정해 대화가 30일 뒤에 삭제되지 않게 하고, 세 가지 자동 압축을 끕니다. 약 10%마다 에이전트에게 컨텍스트 사용량을 토큰 단위로 알려 주며, 80%가 되면 마무리 체크리스트가 전달됩니다. 선택 사항인 아카이브는 모든 대화의 age 암호화 사본을 `~/.relevio/`에 보관합니다.

시작할 때 `/relevio:kickoff`는 내 브랜치의 최신 핸드오프를 읽고 거기서부터 이어 가며, 마지막 작업이 다른 브랜치에 남아 있을 때만 어느 브랜치를 이어 갈지 묻습니다. 팀에서는 브랜치마다 각자의 흐름이 됩니다([팀 안내](https://github.com/compota334/relevio/blob/main/docs/teams.md)). Linux, macOS, Windows에서 실행되며 git 저장소가 필요합니다. Claude Code 외에 ZCode에서 작동하고, Codex에서는 실험적으로 작동합니다. MIT.

## relevio가 맞지 않는 경우

- 지난 세션을 검색하고 싶은 경우. relevio에는 의미 검색도 전문 검색도 없습니다. `/relevio:revisit`은 핸드오프 색인을 통해 세션을 찾습니다. claude-mem에는 키워드 검색과 의미 검색이 있습니다.
- 저절로 쓰이는 메모리를 원하는 경우. relevio는 세션이 끝날 때만, 사용자가 요청하거나 80% 경고가 에이전트를 재촉할 때 핸드오프를 씁니다. 자동 메모리, claude-mem, claude-remember는 작업하는 동안 기록합니다.
- git 저장소가 아닌 곳에서 작업하는 경우. relevio의 핸드오프는 git 안에 있습니다.
- 긴 세션이 알아서 계속 이어지기를 원하는 경우. relevio는 압축을 끄도록 권하며, 끄면 윈도우가 가득 찬 세션은 요약되지 않고 멈춥니다([이유](https://compota334.github.io/relevio/ko/articles/claude-code-disable-auto-compact/)).
- Claude Code와 ZCode 외에 Cursor, OpenCode 같은 다른 에이전트를 쓰는 경우. relevio의 Codex 지원은 실험적입니다. Linux의 실제 Codex 안에서 모의 모델로 시험해 봤을 뿐 아직 일상 작업에서는 써 보지 않았고, 암호화 아카이브는 Codex 대화를 보관하지 않습니다. claude-mem은 Codex, Cursor, OpenCode 등을 지원합니다.

## 섞어 쓰기

이 도구들은 서로 배타적이지 않습니다. CLAUDE.md는 어느 도구와도 함께 쓸 수 있고, auto-handoff는 다른 플러그인의 핸드오프 명령을 실행할 수 있습니다. 무엇을 고르든, Claude Code의 기본 30일 정리에도 예전 대화가 살아남는지 확인하세요([자세히](https://compota334.github.io/relevio/ko/articles/claude-code-deletes-conversations/)).

relevio를 써 보려면:

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
