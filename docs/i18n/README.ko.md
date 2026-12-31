<!-- Translated from README.md ea6eb39abb20. If they differ, the English one is right. -->
# relevio

**에이전트 팀을 위한 공유 메모리.** relevio는 Claude Code 세션들이
작업을 인수인계할 수 있는 하나의 공간을 마련해 줍니다. 무엇이 끝났고 무엇이 남았는지, 누가 무엇을 맡고 있는지,
사용자의 답을 기다리는 일은 무엇인지가 여기에 모입니다. 그 일을 한 에이전트가 직접 저장소 안에
Markdown으로 적습니다. 세션이 하나여도, 여러 개여도 됩니다. 별도의 모델도, 데이터베이스도,
계속 떠 있는 서비스도 필요 없습니다.

[English](../../README.md) · [Español](README.es.md) · [Português](README.pt-BR.md) · [简体中文](README.zh-Hans.md) · [日本語](README.ja.md) · 한국어 · [Русский](README.ru.md) · [Українська](README.uk.md)

![/kickoff로 시작하는 실제 Claude Code 세션: 마지막 핸드오프를 읽고, 브랜치, 버전, 아카이브를 확인한 뒤, 남은 작업을 나열하고 어디서부터 이어 갈지 묻습니다](../assets/demo.gif)

## relevio가 필요한 이유

세션은 매번 백지상태에서 시작합니다. 에이전트가 하나라면 어제 세션이 알던 것을 오늘 다시 설명해야
합니다. 여럿이라면 서로 했던 일을 또 하고, 같은 파일을 고치고, 이미 닫아 버린 창에 질문을
남겨 둡니다.

relevio를 쓰면 모든 세션이 **handoff**(핸드오프, 다음 세션에 넘기는 인수인계 문서)를 남기고
끝납니다. 무엇을 했고, 무엇이 남았고, 왜 그런지를 적은 짧은 파일입니다. 다음 세션은 누가 열든
거기서부터 시작합니다.

## 핸드오프는 이렇게 생겼습니다

이 프로젝트의 실제 핸드오프를 줄여서 번역한 것입니다.

> **남은 작업, 순서대로**
> 1. GitHub 원격 저장소가 없는 프로젝트: 첫 `/kickoff`가 멈추고 메인 브랜치가 무엇인지 묻는다.
>    이전에 내린 결정을 바꾸는 일이므로, 손대기 전에 먼저 물어볼 것.
>
> **다시 시도하지 말 것과 그 이유**
> - 실패 사유 안에 URL 넣기: 메시지가 150자에서 잘리기 때문에 URL이 온전하게
>   전달되지 않는다.

다른 파일과 똑같이 읽고, 고치고, 풀 리퀘스트에서 리뷰할 수 있습니다.

## 빠른 시작

**준비물**: Linux, macOS 또는 Windows, 그리고 git 저장소인 프로젝트(아니라면 `git init`으로
만들 수 있습니다). Windows에서는 [Git for Windows](https://git-scm.com/downloads/win)가,
Linux에서는 `curl`이 필요합니다.

1. Claude Code에서 다음을 실행하세요.

   ```
   /plugin marketplace add compota334/relevio
   /plugin install relevio@relevio
   ```

2. **새 세션**을 열고 인사를 건네세요. relevio가 사용자의 언어로 자기소개를 합니다. 이
   프로젝트에 무엇이 켜져 있는지, 나머지를 켜려면 어떻게 말하면 되는지 알려 줍니다.
3. 평소처럼 작업하세요. 끝나면 "핸드오프 써 줘"라고 말하세요. 다음번에
   `/relevio:kickoff`로 세션을 열면 거기서부터 이어집니다.

대부분의 프로젝트는 이것으로 충분합니다. 원격 저장소가 없는 프로젝트라면 어느 브랜치가 메인인지 에이전트가 한 번만
묻습니다. 한 저장소에서 다른 사람들과 relevio를 함께 쓰거나 ZCode, Codex에서 쓰려면
[docs/install.md](../install.md)를 보세요.

## 두 가지 작업 방식

| | 한 번에 에이전트 하나 | 팀 모드 |
|---|---|---|
| **이럴 때** | 사용자와 세션 하나 | 다른 에이전트를 이끄는 에이전트가 있거나, 여러 세션을 동시에 쓸 때 |
| **시작하는 법** | 처음부터 켜져 있음 | "팀 모드 켜 줘"라고 말하세요. "relevio가 뭐야?"라고 물으면 이 프로젝트에 팀 모드가 도움이 될지 알려 줍니다 |
| **다음 세션이 아는 것** | 직전 세션이 남긴 내용 | 프로젝트 전체가 어디까지 왔는지, 누가 이끄는지, 무엇이 진행 중이고 무엇이 사용자를 기다리는지 |
| **추가되는 것** | 세션마다 핸드오프 하나, `docs/handoff/`에 저장 | 파일 하나 더, `docs/STATE.md`. 내용이 낡지 않도록 relevio가 확인합니다 |

설치는 양쪽이 똑같고, 나중에 마음을 바꿔도 됩니다. `docs/STATE.md`를 지우면 팀 모드가 끝납니다.
relevio는 에이전트를 띄우거나 지시를 내리지 않습니다. 그 일은 사용자나 Claude Code, 또는 이미 쓰고
있는 도구의 몫입니다. relevio는 에이전트들이 아는 것이 사라지지 않게 지킵니다.
[팀 모드 더 알아보기](../reference.md#team-mode-a-project-led-by-one-agent).

## relevio가 해 주는 일

- **가장 잘 아는 에이전트가 쓰는 핸드오프**: 대화가 80% 찼을 때, 또는 사용자가 요청할 때, 그 일을 한
  에이전트가 직접 적습니다. 다른 모델이 대신 요약하지 않습니다.
- **줄어드는 충돌**: 에이전트는 첫 수정을 하기 전에, 아직 병합되지 않은 다른 브랜치에 같은 파일을 바꾼
  커밋이 있는지 확인합니다. 세션마다 브랜치를 하나씩 쓸 때 가장 효과적입니다. 보드에는 핸드오프가 있는
  브랜치가 누가, 무엇을, 어디까지 했는지와 함께 표시됩니다.
- **남은 공간을 아는 에이전트**: 에이전트는 자기 컨텍스트 윈도우를 볼 수 없습니다.
  relevio가 알려 줍니다.
- **자리를 비워도 이어지는 작업**: "나 이제 나갈게, 혼자 계속 진행해 줘"라고 말하세요. 사용자에게 할 질문은
  한데 모아 두고 기다립니다(Claude Code).
- **사라지지 않는 대화**: Claude Code는 터미널에서 연 세션을 30일 후에 지우고, 긴 대화는 요약으로
  바꿉니다. relevio는 이 두 설정을 바꾸고, 바꿨다고 알려 줍니다. 암호화
  아카이브는 선택 사항입니다.

## 지원 환경

| | 핸드오프와 팀 모드 | 컨텍스트 사용량 알림 | 자리를 비운 동안 자율 작업, 암호화 아카이브 |
|---|---|---|---|
| **Claude Code** | 지원 | 지원 | 지원 |
| **ZCode** | 지원. 단, 팀을 이끄는 세션이 아직 열려 있는지는 relevio가 알 수 없음 | 훅을 켜면 지원. `python3` 필요 | 미지원 |
| **Codex** (실험적, Windows 미지원) | 지원. 단, 팀을 이끄는 세션이 아직 열려 있는지는 relevio가 알 수 없음 | 지원 | 미지원 |

## 이런 경우에는 맞지 않습니다

- 세션이 짧고 서로 관련이 없는 경우: 넘겨줄 것이 없습니다.
- 대화가 가득 차도 하나의 대화가 알아서 계속되길 바라는 경우: relevio는 자동 요약을 일부러 끄고,
  핸드오프에서 새 세션을 시작합니다.
- 에이전트 여러 개를 띄우고 지휘하는 도구를 찾는 경우: relevio는 그런 일을 하지 않습니다.
- 지금까지 한 모든 일을 검색하고 싶은 경우: claude-mem 같은 메모리 도구가 그 일을 합니다.

## 내 데이터

relevio에는 서버가 없으며, 코드와 대화를 누구에게도 보내지 않습니다. 핸드오프는 저장소 안의
파일입니다. 에이전트가 커밋해서 사용자의 원격 저장소에 푸시하므로, **공개 저장소라면 핸드오프도 공개됩니다**.
relevio가 네트워크에 접속하는 경우는 원격 저장소에서 fetch할 때, 새 버전이 있는지 확인할 때, 그리고 버전마다
한 번 프로그램을 내려받을 때입니다. 내려받은 프로그램은 공개된 체크섬과 대조해 확인합니다. 선택 사항인
아카이브는 원하는 곳에 암호화된 사본을 하나 더 둘 수도 있습니다. [더 알아보기](faq.ko.md#제-코드나-대화를-어딘가로-보내나요).

## 문서

- [설치, 업데이트, 제거](../install.md), 그리고 프로젝트에 추가되는 것
- [작동 방식과 일상적인 사용 흐름](../how-it-works.md)
- [팀: 브랜치, 보드, 누가 무엇을 건드렸는지](../teams.md)
- [레퍼런스: 모든 메시지, 설정, 제한](../reference.md)
- [암호화 아카이브](../archive.md)
- [자주 묻는 질문](faq.ko.md)
- [ZCode 이식 버전의 동작을 어떻게 실측했는지](../2026-08-26_zcode-investigation.md)

relevio는 relevio로 개발합니다. 이 프로젝트의 [핸드오프](../handoff/)와 [상태 파일](../STATE.md)도
이 저장소에 있으며, 스페인어로 쓰여 있습니다.

## 가이드

더 자세한 답변입니다. 직접 해결하는 방법을 먼저 소개하고, 출처를 링크했습니다. 글은 영어로 되어 있습니다.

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

## 라이선스

[MIT](../../LICENSE)
