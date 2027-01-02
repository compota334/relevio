<!-- Translated from site/articles/continue-claude-code-session-next-day.md fe0e4d8c6575. If they differ, the English one is right. -->
---
title: "어제의 Claude Code 세션 이어서 하기 (그러지 말아야 할 때)"
published: false
description: "claude --continue는 마지막 세션을, claude --resume은 골라서 다시 엽니다. 무엇이 복원되고 무엇이 사라지는지, 둘째 날을 시작하는 더 나은 방법도 소개합니다."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ko/articles/continue-claude-code-session-next-day/
---

같은 프로젝트 디렉터리에서 터미널을 열고 다음을 실행하세요.

```bash
claude --continue
```

그 디렉터리에서 가장 최근에 나눈 대화가 다시 열립니다. 어제 세션이 마지막 세션이 아니었다면, 대신 `claude --resume`을 실행해 목록에서 고르세요.

대개는 이것으로 충분합니다. 이 글의 나머지 부분에서는 이 방법이 통하지 않는 경우와, 며칠에 걸친 작업에서는 예전 세션을 아예 다시 열지 않는 편이 나을 수도 있는 이유를 다룹니다.

## --continue가 엉뚱한 세션을 열거나 아무것도 열지 않을 때

다음 몇 가지에서 자주 걸립니다. 모두 [세션 문서](https://code.claude.com/docs/en/sessions)와 [CLI 레퍼런스](https://code.claude.com/docs/en/cli-reference)에 나오는 내용입니다.

- **디렉터리가 다른 경우.** `--continue`(또는 `-c`)는 지금 있는 디렉터리의 세션만 봅니다.
- **마지막 실행이 스크립트였던 경우.** `--continue`는 `claude -p`나 Agent SDK로 만든 세션을 건너뜁니다. 그런 세션은 `claude --resume <session-id>`를 사용하세요.
- **이미 Claude Code 안에 있는 경우.** 종료하지 말고 `/resume`(별칭 `/continue`)을 입력해 세션을 전환하세요.
- **대화 기록이 사라진 경우.** 대화 기록은 `~/.claude/projects/<project>/<session-id>.jsonl`에 있으며, `cleanupPeriodDays`(기본 30일)가 지나면 삭제됩니다([자세히](https://code.claude.com/docs/en/sessions#where-transcripts-are-stored)). 그 뒤에는 이어서 열 것이 없습니다. 값을 늘리는 것은 한 줄만 바꾸면 됩니다([삭제를 막는 방법](https://compota334.github.io/relevio/ko/articles/claude-code-deletes-conversations/)).

내일을 편하게 하려면 세션에 이름을 붙이세요. `claude -n auth-refactor`로 시작하거나, 세션 도중에 `/rename auth-refactor`를 실행하세요([명령 레퍼런스](https://code.claude.com/docs/en/commands)). 그러면 다음처럼 열 수 있습니다.

```bash
claude --resume auth-refactor
```

원래 대화를 건드리지 않고 다른 접근을 시도해 보고 싶다면, `claude --continue --fork-session`이 새 세션 ID로 대화를 이어 줍니다.

## 돌아오는 것과 돌아오지 않는 것

세션을 다시 열면 대화 기록(메시지, 도구 호출과 그 결과), 모델, 그리고 터미널에서는 대부분의 경우 권한 모드까지 불러옵니다([재개한 세션이 복원하는 것](https://code.claude.com/docs/en/sessions#what-a-resumed-session-restores)).

`--mcp-config`, `--add-dir`, `--settings`, `--allowedTools` 같은 일부 실행 옵션은 복원하지 않습니다. 다시 지정해야 합니다. 백그라운드 Bash 작업과 모니터 작업도 돌아오지 않습니다.

그리고 압축된 세션이라면 `Conversation compacted` 줄부터 열립니다. 요약된 내용은 다시 불러오지 않습니다. 쓸모 있는 부분은 대개 그 요약 속으로 들어가 버립니다. 무엇을 시도했고, 무엇이 실패했고, 왜 그 방식을 골랐는지 같은 것들 말입니다([자동 압축을 끄는 방법](https://compota334.github.io/relevio/ko/articles/claude-code-disable-auto-compact/)).

## 긴 세션을 다시 열어 일을 시작하면 좋지 않은 이유

컨텍스트 윈도우 상한 근처에서 끝난 세션은 상한 근처인 채로 돌아옵니다. 그 전부를 다시 불러오는 비용을 치르고 나면, 오늘 할 일에 쓸 공간은 얼마 남지 않습니다. 문서에는 오랜만에 긴 대화를 재개할 때 Pro, Max, Ultra 요금제에서 "Resume this conversation?"(이 대화를 이어 갈까요?) 대화 상자가 뜰 수 있으며, 5시간 사용 한도 중 얼마를 쓰게 될지 추정치를 보여 준다는 설명까지 있습니다.

그러니 예전 세션은 무언가 물어보고 싶을 때("큐 방식은 왜 버렸지?") 다시 여세요. 새 작업이라면 새 세션을 시작하고, 지금 어디까지 왔는지 짧게 정리한 글을 건네세요.

## 날짜를 넘어 컨텍스트를 옮기는 두 파일

모든 세션은 빈 컨텍스트 윈도우로 시작합니다. [메모리 문서](https://code.claude.com/docs/en/memory)는 이어져야 할 내용을 담을 곳으로 `CLAUDE.md`를 안내합니다. 아는 것을 두 종류로 나누세요.

**다음 달에도 여전히 맞을 사실**은 `CLAUDE.md`(`./CLAUDE.md` 또는 `./.claude/CLAUDE.md`)에 넣습니다. 빌드와 테스트 명령, 코드 규칙, 아키텍처 결정 같은 것입니다. 문서는 약 200줄 이내로 유지하기를 권합니다. `/init`으로 만들고 `/memory`로 편집합니다.

**오늘 작업이 어디까지 왔는지**는 날짜가 붙은 메모에 넣습니다. 예를 들면 `docs/handoff/2026-12-03_retry-logic.md`입니다. "마이그레이션은 절반쯤 작성했고, 재시도 테스트는 아직 실패하며, 순서 보장 문제 때문에 큐 방식은 제외"라는 내용은 오늘은 맞지만 다음 주에는 틀립니다. `CLAUDE.md`에 넣으면 앞으로의 모든 세션에 불려 옵니다.

핸드오프는 커밋하세요. 그러면 코드와 함께 이동하고, `~/.claude`에 무슨 일이 생기든 영향을 받지 않습니다. 예전 것은 덮어쓰지 마세요. 시작점은 가장 최신 것이고, 나머지는 이력입니다.

## 핸드오프에 담을 것

Claude가 아직 모든 것을 불러온 상태일 때, 세션을 닫기 전에 쓰세요. 다음을 담아 달라고 요청하면 됩니다.

1. 무슨 작업이며 왜 하는지, 두세 문장으로.
2. 무엇을 끝냈는지, 커밋 해시와 함께. 다음 세션이 메모를 그대로 믿지 않고 `git log`와 대조할 수 있습니다.
3. 어떤 파일을 건드렸는지.
4. 실제로 공을 들여 얻은 교훈, 그것만.
5. 남은 작업, 다음에 할 것부터.
6. 열려 있는 각 항목이 왜 아직 열려 있는지.
7. git에 드러나지 않는 모든 것: 실행 중인 서비스, 어느 환경이 기준인지, 이어서 돌릴 수 있는 긴 작업.

시간을 가장 많이 아껴 주는 것은 6번입니다. "재시도 수정 남음"은 다음 세션에게 아무것도 알려 주지 않습니다. "웹훅이 두 번 올 수 있어서, 뻔해 보이는 수정은 멱등성을 깨뜨림"이라고 쓰면 그걸 고생해서 다시 알아내지 않아도 됩니다. 파일을 다시 읽는 것은 싸지만, 막다른 길 세 개를 다시 발견하는 것은 그렇지 않습니다.

다음 날 아침에는 새 세션을 열고 첫 메시지를 이렇게 보내세요. "코드를 건드리기 전에 `docs/handoff/`의 최신 핸드오프를 읽어 줘." 질문이 있으면 어제 대화는 `claude --resume`으로 여전히 열 수 있습니다.

이 글을 쓰는 시점에는 내장 핸드오프 기능이 없습니다. 2025년 11월에 올라온 [anthropics/claude-code#11455](https://github.com/anthropics/claude-code/issues/11455), "Session Handoff / Continuity Support"(세션 인수인계와 연속성 지원)가 그 요청입니다.

## 손으로 하고 싶지 않다면

이 절차를 자동화하려고 무료 오픈 소스 Claude Code 플러그인 [relevio](https://compota334.github.io/relevio/ko/)를 만들었습니다. 하는 일은 이렇습니다.

- 약 10%마다 에이전트에게 컨텍스트 윈도우가 얼마나 찼는지 토큰 단위로 알려 주고, 80%에서는 핸드오프로 세션을 마무리하기 위한 체크리스트를 건넵니다.
- 핸드오프를 `docs/handoff/YYYY-MM-DD_<short-title>.md`에 작성하고 전체 색인을 만듭니다.
- `/relevio:kickoff`는 내 브랜치의 최신 핸드오프에서 세션을 열고, `/relevio:handoff`는 핸드오프를 작성합니다.
- 핸드오프마다 해당 대화의 `claude --resume <session-id>` 명령을 기록하며, `/relevio:revisit <topic>`이 예전 세션을 찾아 줍니다.
- 닫기 전에 에이전트가 자신의 서브에이전트, 타이머, 백그라운드 작업을 멈추게 하거나, 남겨 두기를 원하는 것은 핸드오프에 적게 합니다. Linux에서는 닫힌 세션이 실행 중인 채로 남긴 프로세스도 알려 줍니다.
- Claude Code의 세 가지 자동 압축을 끄고 `cleanupPeriodDays`를 36500으로 늘리며, 원하면 모든 대화의 암호화 사본을 보관합니다.

`--resume`이 복원하는 범위를 바꾸지는 않으며, 핸드오프를 쓰는 것은 여전히 에이전트이므로 세션이 알고 있던 만큼만 쓸모가 있습니다. Relevio가 더하는 것은 타이밍과 절차입니다. 아직 쓸 공간이 남아 있을 때 경고가 옵니다.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
