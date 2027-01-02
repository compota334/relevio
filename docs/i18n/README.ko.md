<!-- Translated from README.md 6bb589c0e289. If they differ, the English one is right. -->
# <picture><source media="(prefers-color-scheme: dark)" srcset="../assets/logo-dark.svg"><img src="../assets/logo-light.svg" alt="relevio" height="52"></picture>

**Claude Code를 위한 공유 메모리.** 세션이 끝날 때마다 에이전트가 무엇을 끝냈고, 무엇이
남았고, 왜 그런지를 저장소 안에 적어 둡니다. 다음 세션은 거기서부터 시작합니다. 내 세션이든,
팀원의 세션이든, 다른 에이전트의 세션이든 똑같습니다. Relevio는 두 브랜치가 같은 파일을 바꾸면
경고하고, 모든 대화를 보관하며, 나만 열 수 있는 암호화된 백업도 만들 수 있습니다.

[English](../../README.md) · [Español](README.es.md) · [Português](README.pt-BR.md) · [简体中文](README.zh-Hans.md) · [日本語](README.ja.md) · 한국어 · [Русский](README.ru.md) · [Українська](README.uk.md)

[![Tests](https://github.com/compota334/relevio/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/compota334/relevio/actions/workflows/test.yml) [![Latest release](https://img.shields.io/github/v/release/compota334/relevio)](https://github.com/compota334/relevio/releases/latest) [![License: MIT](https://img.shields.io/github/license/compota334/relevio)](../../LICENSE)

![실제 Claude Code 세션: Relevio가 자신을 소개하고, /kickoff가 이전 세션의 메모를 읽어 남은 일 중 첫 번째를 고치고, 패널이 키 하나로 답할 수 있는 질문 세 개를 합니다](../assets/demo.gif)

## Relevio가 필요한 이유

| 지금 | Relevio를 쓰면 |
|---|---|
| 세션은 매번 직전 세션이 어디서 멈췄는지 모른 채 시작하고, 다시 설명해야 합니다 | 직전 세션이 남긴 기록을 읽고, 작업이 어디까지 왔는지 알려 줍니다 |
| 긴 대화가 요약으로 바뀌고, 합의했던 내용이 사라집니다 | 한 번 동의하면 저절로 요약되는 것은 없습니다. 대화가 가득 차기 전에 에이전트가 중요한 내용을 적어 두고, 새 대화를 열면 거기서부터 이어집니다 |
| Claude Code는 터미널에서 연 대화를 30일 후에 지웁니다 | 한 번 동의하면 그 삭제 기능이 꺼집니다. 그래도 버그나 고장 난 디스크 때문에 대화를 잃어버리면, 암호화 백업으로 되살릴 수 있습니다 |
| 두 사람, 또는 두 에이전트가 서로 모른 채 같은 파일을 바꿉니다 | 에이전트는 첫 수정을 하기 전에, 그 파일에 대한 커밋이 있는 다른 브랜치를 찾아서 알려 줍니다 |
| 자리를 비우면 에이전트가 첫 번째 질문에서 멈춥니다 | 할 수 있는 일은 계속하고, 질문은 한데 모아 둡니다 |

## Relevio가 해 주는 일

- **세션마다 핸드오프 하나.** 핸드오프(handoff, 다음 세션에 넘기는 인수인계 문서)가 바로 그
  기록입니다. 무엇을 끝냈고, 무엇이 남았고, 무엇을 결정했고, 무엇을 다시 시도하면 안 되는지를
  담습니다. 다른 모델이 대신 요약하지 않고, 그 일을 한 에이전트가 직접 적습니다. 다른 파일처럼
  읽고 고칠 수 있습니다. 작업을 마치면 "핸드오프 써 줘"라고 말하거나, 대화 한도의 약 80%에서
  relevio가 요청하게 두세요.
- **모든 대화를 보관합니다.** 몇 주 뒤에 예전 대화를 다시 열어, 왜 그렇게 했는지 물어볼 수
  있습니다. `/relevio:revisit`이 주제로 그 대화를 찾아 줍니다.
- **채팅의 암호화 백업** (선택 사항). "암호화 사본 설정해 줘"라고 말하세요. 이미 있는 대화부터
  시작해서, 새 대화는 세션이 끝날 때마다 추가합니다. 모든 내용은 내 컴퓨터에서 암호화됩니다.
  내 Google Drive, Dropbox, Backblaze B2 또는 S3에도 사본을 보낼지 직접 고를 수 있고(동기화되는 폴더를
  통하거나, 무료 프로그램인 `rclone`을 사용합니다), 거기서는
  이름까지 암호화됩니다. 새 컴퓨터에서 전부 다시 가져올 수도 있습니다. 키는 암호 문구와 복구 키
  두 개이며 나만 갖고 있습니다. 둘 다 잃어버리면 아무도 열 수 없습니다. [작동 방식](../archive.md).
- **프로젝트에 참여하는 모두가 공유하는 하나의 기록.** 핸드오프는 코드와 함께 git에 담겨 이동합니다. 내
  핸드오프가 푸시되면, 팀원은 내 세션이 멈춘 곳부터 이어 갈 수 있습니다. 보드를 보여 달라고
  하면 핸드오프가 남아 있는 열린 브랜치마다 누가, 무엇을, 어디까지 했는지 볼 수 있습니다. 파일에 대한 경고는
  이 컴퓨터의 커밋과 이미 푸시된 커밋을 봅니다. 커밋하지 않은 작업, 팀원이 푸시하지 않은 커밋,
  같은 브랜치에 있는 두 에이전트는 보지 못합니다. [여러 사람이 쓸 때](../teams.md).
- **자리를 비워도 이어지는 작업.** "나 이제 나갈게, 혼자 계속 진행해 줘"라고 말하세요.
  에이전트가 새 권한을 얻는 것은 아니므로, 허락을 받아야 하는 작업에서는 여전히 멈출 수 있습니다.
- **다른 에이전트를 이끄는 에이전트**(팀 모드). 파일 하나가 더 생겨 프로젝트 전체가
  어디까지 왔는지 알려 줍니다. 무엇이 진행 중이고, 누가 이끄는지, 무엇이 결정되었고, 무엇이
  나를 기다리는지 담깁니다. 어떤 줄이 낡았는지는 relevio가 알려 줍니다. 여기서 팀은 사람이 아니라 에이전트를 뜻합니다. [두 가지 작업 방식](#두-가지-작업-방식).
- **남은 공간을 아는 에이전트.** 에이전트는 이것을 스스로 볼 수 없습니다. Relevio가 알려 주므로,
  끝낼 공간이 없는 상태에서 큰 작업을 시작하지 않습니다.

## 핸드오프는 이렇게 생겼습니다

이 프로젝트의 실제 문장들을 줄여서 번역한 것입니다.

> **남은 작업, 순서대로**
> 1. GitHub 원격 저장소가 없는 프로젝트: 첫 `/kickoff`가 멈추고 메인 브랜치가 무엇인지 묻는다.
>    이전에 내린 결정을 바꾸는 일이므로, 손대기 전에 먼저 물어볼 것.
>
> **다시 시도하지 말 것과 그 이유**
> - 실패 사유 안에 URL 넣기: 메시지가 150자에서 잘리기 때문에 URL이 온전하게
>   전달되지 않는다.

다른 파일과 똑같이 읽고, 고치고, 풀 리퀘스트에서 리뷰할 수 있습니다.

## 공유되는 것과 나만 갖는 것

| | 있는 곳 | 읽을 수 있는 사람 | 암호화 |
|---|---|---|---|
| **핸드오프와 프로젝트 상태** | 저장소 안: `docs/handoff/`와 `docs/STATE.md` | 저장소를 읽을 수 있는 누구나. **공개 저장소라면 모두** | 아니요 |
| **대화 전문** | 내 컴퓨터, Claude Code가 보관하는 곳 | 나 | 아니요 |
| **암호화 백업** (선택 사항) | 내 컴퓨터, 원하면 내 클라우드에도 | 내 키를 가진 사람만 | 예. 단, 내 컴퓨터에 있는 폴더 이름과 크기 목록은 암호화되지 않습니다 |

Relevio는 사람들 사이에 대화를 공유하지 않습니다. 팀원이 받는 것은 핸드오프이며, 채팅이
아닙니다. 핸드오프에는 내가 결정한 내용이 말한 그대로 인용될 수 있습니다. 서버도 계정도 없고, 코드와 대화를 누구에게도 보내지 않습니다. 기본 설정에서 네트워크에 접속하는
경우는 내 원격 저장소에서 fetch할 때, 새 버전이 있는지 확인할 때, 그리고 버전마다 한 번
프로그램을 내려받을 때뿐입니다. [더 알아보기](faq.ko.md#내-코드나-대화를-어딘가로-보내나요).

## 빠른 시작

**준비물:** Linux, macOS 또는 Windows, 그리고 git 저장소인 프로젝트(`git init`으로 만들 수
있습니다). Windows에서는 [Git for Windows](https://git-scm.com/downloads/win)가, Linux에서는
`curl`이 필요합니다.

**쉬운 방법:** 아래 내용을 Claude Code에 붙여 넣으면 대신 설치해 줍니다.

```text
relevio 플러그인을 설치해 줘. 먼저 이 명령을 실행해: claude plugin marketplace add compota334/relevio
그다음 이 명령을 실행해: claude plugin install relevio@relevio
이 폴더가 git 저장소가 아니면, 그게 무엇인지 설명하고 저장소로 만들지 물어봐.
```

**또는 단계별로:**

1. Claude Code에 다음을 입력하세요.

   ```
   /plugin marketplace add compota334/relevio
   /plugin install relevio@relevio
   ```

2. **새 세션**을 열고 인사를 건네세요. Relevio가 사용자의 언어로 자기소개를 합니다. 이
   프로젝트에 무엇이 켜져 있는지, 나머지를 켜려면 어떻게 말하면 되는지 알려 줍니다.
3. 평소처럼 작업하세요. 끝나면 "핸드오프 써 줘"라고 말하세요. 다음번에
   `/relevio:kickoff`로 세션을 열면 거기서부터 이어집니다.

대부분의 프로젝트는 이것으로 충분합니다. 원격 저장소가 없는 프로젝트라면 어느 브랜치가
메인인지 에이전트가 한 번만 묻습니다. 한 저장소에서 다른 사람들과 relevio를 함께 쓰거나
ZCode, Codex에서 쓰려면 [docs/install.md](../install.md)를 보세요.

## 내 컴퓨터에서 바뀌는 것

- **모든 프로젝트에 적용되는 Claude Code의 두 가지 동작, 동의할 때만 바뀝니다.** 첫 세션에서
  물어봅니다: Claude Code가 예전 대화를 지우지 않게 할까요? 긴 대화를 요약으로 바꾸지 않게
  할까요? 하나만 동의해도 되고, 나중에 마음을 바꿔도 됩니다. `~/.claude/settings.json`의 네
  줄입니다: [어떤 설정인지](../reference.md#claude-codes-settings-only-if-you-say-yes).
  회사에서 이 설정을 관리한다면, 회사 설정이 우선합니다.
- **자동 요약을 끄면, 가득 찬 대화는 멈춥니다.** 그래서 에이전트에게 훨씬 전에 핸드오프를 쓰라고
  알려 줍니다. 원하면 언제든 `/compact`를 직접 입력할 수 있습니다.
- **약 7 MB 크기의 프로그램** 하나. 이 저장소의 릴리스에서 내려받으며, 지문(체크섬)이 공개된
  값과 같을 때만 사용합니다.
- **저장소의 커밋:** 에이전트가 핸드오프마다 커밋하고, 작업과 함께 푸시합니다. 고객의
  저장소이거나 핸드오프를 나만 갖고 싶다면, 플러그인을 설치하지 말고
  [`--private` 옵션을 붙인 스크립트 설치 프로그램](../install.md#option-2-script-installer-one-repo-shared-with-your-team)을
  사용하세요. `.gitignore`의 몇 줄로 핸드오프를 git에서 제외합니다. 한 프로젝트에서 둘 다 쓰지는
  마세요.
- **제거하려면:** 먼저 세션에서 "relevio 설정을 되돌려 줘"라고 말한 다음
  `claude plugin uninstall relevio@relevio`를 실행하세요. 핸드오프와 백업은 남습니다:
  [그 밖에 남는 것](../install.md#uninstall). Relevio는 MIT 라이선스로 배포되는 무료 오픈 소스입니다.

## 다른 도구와 비교

| | 용도 | Relevio가 더해 주는 것 |
|---|---|---|
| **CLAUDE.md와 자동 메모리** | 규칙, 선호 사항, 프로젝트에 관한 변하지 않는 사실 | 지금 작업이 어디까지 왔는지. 둘 다 쓰세요 |
| **`claude --resume`** | 대화가 있는 컴퓨터에서 대화 하나를 다시 열기 | 어떤 세션이든, 어떤 팀원이든 거기서부터 시작할 수 있는 기록. 대화도 그대로 남아 다시 열 수 있습니다 |
| **claude-mem과 다른 메모리 도구** | 모든 것을 알아서 기록하고 검색하기 | 그 일을 한 당사자가 쓴, 내가 확인할 수 있는 기록 하나. 전체를 검색하는 기능은 없습니다 |

[도구 8개 비교](https://compota334.github.io/relevio/ko/articles/claude-code-session-memory-tools-compared/), 각각을 언제 고르면 좋은지도 담았습니다.

## 두 가지 작업 방식

| | 한 번에 에이전트 하나 | 여러 에이전트(팀 모드) |
|---|---|---|
| **이럴 때** | 나와 세션 하나 | 다른 에이전트를 이끄는 에이전트가 있거나, 여러 세션을 동시에 쓸 때 |
| **시작하는 법** | 처음부터 켜져 있음 | "팀 모드 켜 줘"라고 말하세요. "Relevio가 뭐야?"라고 물으면 이 프로젝트에 팀 모드가 도움이 될지 알려 줍니다 |
| **다음 세션이 아는 것** | 직전 세션이 남긴 내용 | 프로젝트 전체가 어디까지 왔는지, 누가 이끄는지, 무엇이 진행 중이고 무엇이 나를 기다리는지 |
| **추가되는 것** | 세션마다 핸드오프 하나, `docs/handoff/`에 저장 | 파일 하나 더, `docs/STATE.md`. 내용이 낡지 않도록 relevio가 확인합니다 |

설치는 양쪽이 똑같고, 나중에 마음을 바꿔도 됩니다. `docs/STATE.md`를 지우면 팀 모드가 끝납니다.
Relevio는 에이전트를 띄우거나 지시를 내리지 않습니다. 그 일은 사용자나 Claude Code, 또는 이미 쓰고
있는 도구의 몫입니다. Relevio는 에이전트들이 아는 것이 사라지지 않게 지킵니다.
[팀 모드 더 알아보기](../reference.md#team-mode-a-project-led-by-one-agent).

## 지원 환경

| | 핸드오프와 팀 모드 | 컨텍스트 사용량 알림 | 자리를 비운 동안 자율 작업, 암호화 아카이브 |
|---|---|---|---|
| **Claude Code** | 지원 | 지원 | 지원 |
| **ZCode** | 지원. 단, 팀을 이끄는 세션이 아직 열려 있는지는 relevio가 알 수 없음 | 훅을 켜면 지원. `python3` 필요 | 미지원 |
| **Codex** (실험적, Windows 미지원) | 지원. 단, 팀을 이끄는 세션이 아직 열려 있는지는 relevio가 알 수 없음 | 지원 | 미지원 |

## 이런 경우에는 맞지 않습니다

- 세션이 짧고 서로 관련이 없는 경우: 넘겨줄 것이 없습니다.
- 대화가 가득 차도 하나의 대화가 알아서 계속되길 바라는 경우: 자동 요약을 켜 둘 수는 있지만,
  relevio는 핸드오프에서 새 세션을 시작하도록 만들어졌습니다.
- 에이전트 여러 개를 띄우고 지휘하는 도구를 찾는 경우: relevio는 그런 일을 하지 않습니다.
- 지금까지 한 모든 일을 검색하고 싶은 경우: claude-mem 같은 메모리 도구가 그 일을 합니다.

## 문서

- [설치, 업데이트, 제거](../install.md), 그리고 프로젝트에 추가되는 것
- [작동 방식과 일상적인 사용 흐름](../how-it-works.md)
- [팀: 브랜치, 보드, 누가 무엇을 건드렸는지](../teams.md)
- [레퍼런스: 모든 메시지, 설정, 제한](../reference.md)
- [암호화 아카이브](../archive.md)
- [개인정보: 무엇을 읽고, 저장하고, 보내는가](../privacy.md)
- [자주 묻는 질문](faq.ko.md)
- [ZCode 이식 버전의 동작을 어떻게 실측했는지](../2026-08-26_zcode-investigation.md)

Relevio는 relevio로 개발합니다. 이 프로젝트의 [핸드오프](../handoff/)와 [상태 파일](../STATE.md)도
이 저장소에 있으며, 스페인어로 쓰여 있습니다.

## 가이드

더 자세한 답변입니다. 직접 해결하는 방법을 먼저 소개하고, 출처를 링크했습니다.

- [Claude Code 대화 백업 방법: 전부 암호화해서 보관하기](https://compota334.github.io/relevio/ko/articles/back-up-claude-code-conversations/)
- [Claude Code 여러 세션 병렬 작업, 흐름을 놓치지 않는 법](https://compota334.github.io/relevio/ko/articles/run-several-claude-code-sessions/)
- [병렬 AI 에이전트가 서로의 작업을 덮어쓰지 않게 하는 법](https://compota334.github.io/relevio/ko/articles/stop-parallel-ai-agents-overwriting-work/)
- [Claude Code 혼자 작업 시키기: 멈추지 않고 끝내게 하는 법](https://compota334.github.io/relevio/ko/articles/leave-claude-code-working-alone/)
- [Claude Code 대화 30일 후 자동 삭제: 한 줄로 막는 법](https://compota334.github.io/relevio/ko/articles/claude-code-deletes-conversations/)
- [삭제된 Claude Code 대화 복구하는 방법](https://compota334.github.io/relevio/ko/articles/recover-deleted-claude-code-conversations/)
- [Claude Code 자동 압축(auto-compact) 끄는 법: 설정 3개](https://compota334.github.io/relevio/ko/articles/claude-code-disable-auto-compact/)
- [Claude Code Prompt is too long(컨텍스트 한도 초과) 해결법](https://compota334.github.io/relevio/ko/articles/claude-code-context-window-full/)
- [어제의 Claude Code 세션 이어서 하기 (그러지 말아야 할 때)](https://compota334.github.io/relevio/ko/articles/continue-claude-code-session-next-day/)
- [Claude Code 핸드오프 템플릿: 작성법과 좋은 예, 나쁜 예](https://compota334.github.io/relevio/ko/articles/claude-code-handoff-template/)
- [Claude Code 세션 간 메모리 유지: 도구 8개 비교](https://compota334.github.io/relevio/ko/articles/claude-code-session-memory-tools-compared/)

## 라이선스

[MIT](../../LICENSE)
