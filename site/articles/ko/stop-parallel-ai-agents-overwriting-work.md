<!-- Translated from site/articles/stop-parallel-ai-agents-overwriting-work.md 501160545590. If they differ, the English one is right. -->
---
title: "병렬 AI 에이전트가 서로의 작업을 덮어쓰지 않게 하는 법"
published: false
description: "에이전트 둘이 파일 하나를 고치면 한쪽 작업이 사라질 수 있습니다. 폴더 분리, 첫 수정 전 확인, 그리고 충돌 없는 병합이 말해 주지 않는 것을 다룹니다."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ko/articles/stop-parallel-ai-agents-overwriting-work/
---

에이전트마다 각자의 git worktree를 주세요. 한 폴더에 있는 두 에이전트는 디스크의 같은 파일을 공유하므로, 한쪽이 다른 쪽이 방금 쓴 것을 덮어쓸 수 있습니다.

```bash
git worktree add ../myapp-login -b login
git worktree add ../myapp-payments -b payments
```

각 폴더에서 에이전트를 하나씩 여세요. Claude Code는 `claude --worktree login`으로 이 작업을 대신해 주며, 브랜치 이름은 `worktree-login`이 됩니다([문서](https://code.claude.com/docs/en/worktrees)). 다른 코딩 에이전트도 열어 주는 어느 폴더에서나 작동합니다.

이제 아무도 서로를 덮어쓰지 않지만, 둘 다 작업을 마친 뒤 병합할 때 충돌이 생길 수는 있습니다. 이 글의 나머지 부분은 그 전에 충돌을 찾아내는 방법입니다.

## 두 브랜치가 함께 바꾼 파일 확인하기

`main`에서 갈라진 뒤 두 브랜치가 모두 바꾼 파일을 나열합니다(bash 또는 zsh).

```bash
comm -12 \
  <(git diff --name-only main...login | sort) \
  <(git diff --name-only main...payments | sort)
```

결과가 비어 있으면 둘 다 바꾼 파일이 없다는 뜻입니다. 병합 전뿐 아니라 에이전트에게 새 작업을 주기 전에도 실행하세요. 이 명령은 커밋만 읽습니다. 각 에이전트에게 자주 커밋하라고 하세요. 그러지 않으면 작업이 여기에 보이지 않습니다.

## 병합하지 않고 충돌이 날지 git에게 물어보기

git 2.38 이상에서:

```bash
git merge-tree --write-tree --name-only login payments
```

파일이나 브랜치를 건드리지 않고 병합을 시도합니다. 첫 줄은 항상 결과의 ID입니다. 충돌이 있으면 그 아래에 파일이 나열되고 종료 코드는 1입니다. 충돌이 없으면 그 한 줄만 나오고 종료 코드는 0입니다. 이 명령도 커밋만 읽습니다.

## 충돌이 없다고 제대로 작동하는 것은 아닙니다

git은 의미가 아니라 줄을 비교합니다. 다음과 같은 경우는 깔끔하게 병합되고도 깨질 수 있습니다.

- 한 에이전트가 함수 이름을 바꿉니다. 다른 에이전트는 다른 파일에서 옛 이름을 호출하는 코드를 새로 추가합니다.
- 둘 다 같은 번호의 데이터베이스 마이그레이션을 이름이 다른 파일로 추가합니다.
- 한쪽이 아무것도 쓰지 않던 의존성을 제거합니다. 다른 쪽은 새 파일에서 그것을 쓰기 시작합니다.
- 한쪽이 함수의 반환값을 바꿉니다. 다른 쪽은 예전 동작을 전제로 코드를 만듭니다.

그러니 브랜치는 하나씩 병합하고, 병합할 때마다 병합된 코드에서 테스트를 돌리세요. 각 브랜치에서 테스트가 통과한다고 해서 둘이 함께 작동한다는 증거는 되지 않습니다.

## 에이전트마다 담당 영역 정해 주기

작업을 나눠 줄 때 많은 충돌을 피할 수 있습니다. 각 에이전트에게 첫 메시지에서 이렇게 말하세요.

```text
너는 login 브랜치에서 작업해. src/auth/ 와 그 테스트는 바꿔도 돼.
다른 에이전트가 src/payments/ 에서 작업 중이야. 네 폴더 밖의 것을 바꿔야
하면 멈추고, 무엇을 왜 바꿔야 하는지 말해 줘.
작동하는 단계마다 커밋해.
```

어떤 파일은 모두가 건드리게 됩니다. 라우트, 번역, 주 설정 파일, 패키지 목록 같은 것입니다. 이런 파일은 한 에이전트에게 맡기거나, 마지막에만 바꾸게 하세요.

Claude Code의 에이전트 팀에서는 구성원이 별도의 worktree에 배치되지 않으므로 이 점이 더 중요합니다. [문서](https://code.claude.com/docs/en/agent-teams)는 두 구성원이 한 파일을 편집하면 덮어쓰기가 일어난다고 경고합니다.

## 첫 수정 전에 에이전트가 확인하게 하기

매번 기억하지 않아도 되도록 `CLAUDE.md`나 `AGENTS.md`에 넣어 두세요.

```text
첫 수정을 하기 전에 `git fetch`를 실행하고, main에 병합되지 않은 브랜치를
나열해. 그중 하나가 네가 수정하려는 파일을 바꾸고 있으면, 진행하기 전에
어느 브랜치의 어느 파일인지 나에게 알려 줘.
```

이것은 잠금이 아니라 지시이므로 에이전트가 건너뛸 수 있습니다. 또 커밋된 것만, 다른 컴퓨터의 작업은 푸시된 것만 볼 수 있습니다.

## 이 확인을 맡기고 싶다면

제가 Claude Code용으로 만드는 무료 플러그인 [relevio](https://compota334.github.io/relevio/ko/)는 에이전트에게 이 확인용 스크립트를 주고, 첫 수정 전에 실행하라고 알려 줍니다. 같은 파일을 바꾸는 커밋이 있는 열린 브랜치를 나열하고, 핸드오프를 남겼다면 누가 작업 중인지도 보여 줍니다. 커밋 ID가 아니라 변경 내용을 비교하므로, rebase로 병합한 브랜치는 보통 오탐을 내지 않습니다. squash로 병합한 브랜치는 여전히 낼 수 있습니다. 이것도 지시일 뿐이라 아무것도 차단하지 않으며, 아무도 커밋하지 않은 작업이나 같은 브랜치에 있는 두 에이전트는 볼 수 없습니다.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
