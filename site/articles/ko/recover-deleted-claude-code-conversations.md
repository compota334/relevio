<!-- Translated from site/articles/recover-deleted-claude-code-conversations.md d141cad0a356. If they differ, the English one is right. -->
---
title: "삭제된 Claude Code 대화 복구하는 방법"
published: false
description: "claude --resume에서 예전 세션을 찾을 수 없나요? Claude Code 정리 기능에 지워진 뒤 무엇을 복구할 수 있는지, 사본을 어디서 찾고 어떻게 되돌리는지 안내합니다."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ko/articles/recover-deleted-claude-code-conversations/
---

결론부터 말하면, 파일 사본이 다른 어딘가에 있을 때만 가능합니다. Claude Code의 정리 기능이 삭제한 대화 기록에는 휴지통도, 되돌리기도 없습니다. 삭제되기 전에 백업이나 파일 시스템 스냅샷, 동기화 폴더가 파일을 담아 두었다면 다시 가져다 놓을 수 있고, `claude --resume`으로 열립니다. 아무것도 담아 두지 않았다면, 어떤 목록에 여전히 보이더라도 그 대화는 사라진 것입니다.

찾아 나서기 전에, 정리 기능이 더 지우지 못하게 막으세요. `~/.claude/settings.json`에 다음을 추가하세요(파일이 없으면 만드세요).

```json
{
  "cleanupPeriodDays": 36500
}
```

100년에 해당하는 값입니다. 프로젝트의 `.claude/settings.json`이 아니라 사용자 설정에 넣어야 합니다. 정리 기능은 컴퓨터의 모든 프로젝트를 대상으로 실행되기 때문입니다. 조직에서 관리 설정에 `cleanupPeriodDays`를 지정했다면 그 값이 우선합니다.

## 대화가 사라진 이유

Claude Code는 대화 하나를 세션 ID를 이름으로 한 평범한 파일 `~/.claude/projects/<project>/<session>.jsonl`에 저장합니다. 그 옆의 `<session>/` 폴더에는 해당 세션의 `subagents/`와 `tool-results/`가 있습니다.

정리 단계는 `cleanupPeriodDays`보다 오래된 파일을 삭제합니다. 기본값은 30일입니다. 최솟값은 1이며, `0`은 유효하지 않은 값으로 거부됩니다([Claude Code 문서: 애플리케이션 데이터](https://code.claude.com/docs/en/claude-directory#application-data)). 경고는 없습니다. Simon Willison은 2025년 10월에 이를 "고약한 기본 동작"이라고 불렀습니다([Claude Code가 세션 로그를 지우게 두지 마세요(원제: Don't let Claude Code delete your session logs)](https://simonwillison.net/2025/Oct/22/claude-code-logs/)).

Claude Code v2.1.248부터는 Claude 데스크톱 앱에서 시작했거나 마지막으로 이어서 작업한 세션은, 관리 설정이 `cleanupPeriodDays`를 지정하지 않는 한 오래돼도 보관됩니다. 삭제되는 것은 터미널과 IDE 세션입니다.

## 목록에는 있는데 "session not found"라고 나오는 경우

목록의 항목은 메타데이터입니다. 대화 자체는 `.jsonl` 파일에 있었고, 목록은 그 파일이 사라져도 알아채지 못합니다. 이 문제가 어디까지 가는지 보여 주는 보고가 두 건 있습니다.

- [anthropics/claude-code#62959](https://github.com/anthropics/claude-code/issues/62959)(Windows의 Claude Desktop, Claude Code 2.1.149)에서는 사이드바에 30일 정리로 삭제된 세션이 계속 표시됐고, 하나를 클릭하면 "session not found on disk"(디스크에서 세션을 찾을 수 없음)가 나왔습니다. 보고자가 센 바로는 38개 중 26개 항목이 깨져 있었습니다. 이 이슈는 활동이 없어 봇이 닫았으며, 수정된 것은 아닙니다.
- [#41458](https://github.com/anthropics/claude-code/issues/41458)에서는 `sessions-index.json` 파일에 세션 490개가 여전히 나열되어 있었지만, `.jsonl` 파일은 하나도 남아 있지 않았습니다.

파일이 디스크에 없다면 목록 항목으로는 되살릴 수 없습니다.

## 디스크에 무엇이 남아 있는지 확인하기

대화 기록이 몇 개이고 용량이 얼마인지 확인합니다.

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

각 프로젝트의 폴더 이름은 경로의 구분자를 대시로 바꾼 것입니다. `/home/user/work/my-repo`는 `-home-user-work-my-repo`가 됩니다. 한 프로젝트의 대화 기록을 오래된 것부터 나열하려면 다음을 실행하세요.

```bash
ls -ltr ~/.claude/projects/-home-user-work-my-repo/*.jsonl | head
```

가장 오래된 것이 30일쯤 됐다면 정리 기능이 돌아가고 있었던 것입니다. 기억나는 내용으로 대화를 찾으려면:

```bash
grep -l 'a phrase you remember' ~/.claude/projects/*/*.jsonl
```

정리 기능이 건드리지 않는 파일이 하나 있습니다. `~/.claude/history.jsonl`입니다. 입력한 프롬프트를 타임스탬프, 프로젝트 경로와 함께, 사용자가 지우기 전까지 보관합니다(문서에는 예외가 하나 있는데, HIPAA 구성에서는 이 파일도 잘라 냅니다). Claude의 답변이나 도구 출력은 전혀 없지만, 어떤 세션이 있었고 거기서 무엇을 물었는지는 알 수 있어서 백업을 뒤질 때 도움이 됩니다.

```bash
grep 'my-repo' ~/.claude/history.jsonl | tail -20
```

## 백업에서 사본 찾기

삭제되기 전에 홈 폴더를 복사한 것이라면 무엇이든 파일을 갖고 있을 수 있습니다.

- macOS의 Time Machine, Windows의 파일 히스토리나 이전 버전, Linux의 파일 시스템 스냅샷.
- 직접 돌리는 백업 프로그램이나 dotfiles 저장소.
- `~/.claude`나 그 사본이 들어 있던 클라우드 동기화 폴더.

필요한 것은 대화가 30일(또는 설정돼 있던 `cleanupPeriodDays`)을 넘기기 전의 `~/.claude/projects/<project>/`입니다. `.claude`는 숨김 폴더이므로, 먼저 백업에 포함되기는 했는지 확인하세요. `~/.claude`에 바로 복원하지 말고 임시 위치에 복원하세요.

## claude --resume으로 열리도록 파일 되돌려 놓기

1. 먼저 `cleanupPeriodDays`를 늘렸는지 확인하세요(이 글 맨 위). 30일 기본값인 상태에서 오래된 파일을 되돌려 놓으면 다음 정리 때 다시 삭제 대상이 됩니다.
2. 원래 이름 그대로 해당 프로젝트 폴더에 복사하세요: `~/.claude/projects/<project>/<session>.jsonl`. 백업에 `<session>/` 폴더가 있으면 함께 가져오세요.
3. 같은 세션 ID를 가진 파일이 두 개가 되지 않게 하세요. `--resume`이 깨집니다. 같은 ID의 다른 파일이 이미 있다면, 삭제하지 말고 다른 곳으로 옮겨 두세요.
4. 프로젝트 디렉터리에서 이어서 여세요.

```bash
cd ~/work/my-repo && claude --resume <session-id>
```

## 이 설정이 완벽한 보장은 아닙니다

`cleanupPeriodDays`를 늘리면 30일마다 일어나는 정기 삭제는 멈춥니다. 하지만 모든 삭제가 멈춘 것은 아닙니다.

- 아직 열려 있는 [#41458](https://github.com/anthropics/claude-code/issues/41458)은 `~/.claude/settings.json`에 `cleanupPeriodDays: 99999`가 내내 설정돼 있었는데도 그 490개 세션이 삭제됐다고 보고하며, 파일을 매시간 git으로 백업한 기록을 증거로 제시합니다. 보고자가 추정하는 원인 하나는 버전 업그레이드 과정에서 사용자 설정을 읽지 않은 채 정리가 실행되어 30일로 되돌아갔다는 것입니다. 확인된 사실은 아닙니다.
- 역시 열려 있는 [#62476](https://github.com/anthropics/claude-code/issues/62476)은 기본값 변경, 삭제 전 경고, 휴지통을 요청합니다.

그러니 중요한 대화라면 정리 기능이 절대 들여다보지 않는 `~/.claude/projects` 바깥에 사본을 두고, 정리 기능이 삭제하는 주기보다 더 자주 사본을 만드세요. 위에 든 백업 방법 중 어느 것이든 됩니다.

정리 기능 자체에 대한 자세한 내용: [Claude Code 대화 30일 후 자동 삭제: 한 줄로 막는 법](https://compota334.github.io/relevio/ko/articles/claude-code-deletes-conversations/). 잃은 것이 아직 남아 있는 세션 안의 컨텍스트라면, 그것은 다른 문제인 자동 압축입니다: [자동 압축 끄는 법](https://compota334.github.io/relevio/ko/articles/claude-code-disable-auto-compact/).

## 자동화하고 싶다면

미리 밝히자면, 저는 이런 식으로 대화를 잃은 뒤 MIT 라이선스의 무료 Claude Code 플러그인 [relevio](https://compota334.github.io/relevio/ko/)를 만들었습니다. 이 문제에 대해서는 두 가지를 합니다.

동의하면 사용자 설정의 `cleanupPeriodDays`를 36500으로 바꾸며, 원래 값으로 되돌릴 수도 있습니다.

또 원하면 `~/.claude` 바깥인 `~/.relevio/`에 모든 대화를 [age](https://age-encryption.org)로 암호화해 보관하는 아카이브를 제공합니다. 세션이 끝날 때마다 보관하고, 세션을 시작할 때마다 빠진 것이 없는지 훑어서 챙깁니다. `restore <id>`는 무엇이든 옮기기 전에 모든 파일을 검사하고, 위 목록의 규칙을 지키며, 실행할 `cd ... && claude --resume <id>` 줄을 출력합니다([아카이브 작동 방식](https://github.com/compota334/relevio/blob/main/docs/archive.md)).

하지 못하는 일: 아카이브가 생기기 전에 삭제된 것은 되살리지 못합니다. 그리고 아카이브는 직접 설정하기 전까지 꺼져 있으며, 설정 방법은 두 가지입니다. 암호 문구 방식은 내 터미널에서 암호 문구를 정하고, 한 번만 표시되는 복구 키를 받습니다. 둘 다 잃어버리면 relevio를 포함해 누구도 아카이브를 열 수 없습니다. `setup --keychain` 방식은 입력할 것이 없습니다. 키가 컴퓨터의 키체인에 보관되기 때문입니다. 대신 컴퓨터를 잃으면 아카이브도 잃습니다. 직접 만든 키를 먼저 저장해 두고 다른 곳에 사본을 설정해 둔 경우는 예외입니다.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
