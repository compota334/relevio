<!-- Translated from site/articles/claude-code-deletes-conversations.md 86c17428e01e. If they differ, the English one is right. -->
---
title: "Claude Code 대화 30일 후 자동 삭제: 한 줄로 막는 법"
published: false
description: "claude --resume에 예전 세션이 안 보이나요? Claude Code는 기본적으로 30일이 지난 대화 기록을 삭제합니다. 막는 방법과 그래도 남는 빈틈을 정리했습니다."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ko/articles/claude-code-deletes-conversations/
---

`claude --resume` 목록에서 지난달 대화가 더 이상 보이지 않는다면, Claude Code가 삭제한 것입니다. 기본적으로 30일이 지난 대화 기록(transcript)을 모두 지우며, 이 동작은 `cleanupPeriodDays` 설정이 결정합니다. 막으려면 `~/.claude/settings.json`에 다음을 추가하세요(파일이 없으면 만드세요).

```json
{
  "cleanupPeriodDays": 36500
}
```

100년에 해당하는 값입니다. 파일에 이미 다른 키가 있다면 그대로 두고 이 항목만 추가하세요.

자주 실수하는 부분이 몇 가지 있습니다.

1. **반드시 사용자 설정에 넣어야 합니다.** 프로젝트의 `.claude/settings.json`이 아닙니다. 삭제 작업은 컴퓨터의 모든 프로젝트를 대상으로 실행되므로, 한 프로젝트에만 값을 설정하면 다른 프로젝트들은 보호되지 않습니다.
2. **따옴표 없는 정수를 쓰세요.** 따옴표로 감싼 `"30"`이나 소수는 안 됩니다. `0`은 유효하지 않은 값으로 거부됩니다.
3. **회사에서 Claude Code를 관리한다면 회사 값이 우선합니다.** `managed-settings.json`에 있거나 관리 콘솔에서 배포한 `cleanupPeriodDays`는 내 파일에 적은 값을 덮어씁니다.

Claude 데스크톱 앱에서 시작했거나 마지막으로 이어서 작업한 세션은 Claude Code v2.1.248부터 오래돼도 보관됩니다. 삭제 위험이 있는 것은 터미널과 IDE 세션입니다.

## 왜 이런 일이 생기나

각 대화는 `~/.claude/projects/<project>/` 아래의 `.jsonl` 파일 하나입니다. 정리 단계에서 `cleanupPeriodDays`보다 오래된 파일을 삭제합니다. 묻지도, 경고하지도 않고, 휴지통도 없습니다. 파일이 사라지면 `--resume`이 열 수 있는 것도 없습니다.

5분짜리 질문이라면 상관없습니다. 하지만 어떤 모듈이 왜 그렇게 만들어졌는지 에이전트와 함께 오후 내내 파헤친 세션이라면, 그 추론 과정이 한 달 뒤에 소리 없이 만료된다는 뜻입니다.

아직 남아 있는 것을 확인하려면 다음을 실행하세요.

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

한 달보다 훨씬 오래된 것이 하나도 없다면, 정리 기능이 계속 일해 온 것입니다.

## 대화가 이미 사라졌다면

설정을 바꿔도 지워진 것은 돌아오지 않습니다. 현실적인 방법은 파일이 삭제되기 전에 만들어 둔 `~/.claude/projects` 백업(Time Machine, 디스크 스냅샷, 동기화 폴더)뿐입니다. [백업을 찾아 복원하는 방법](https://compota334.github.io/relevio/ko/articles/recover-deleted-claude-code-conversations/)은 따로 정리해 두었습니다.

## 이 설정이 완벽한 보장은 아닙니다

이 방법은 30일마다 일어나는 정기 삭제를 막습니다. 모든 경우를 막지는 못합니다. 아직 열려 있는 [anthropics/claude-code#41458](https://github.com/anthropics/claude-code/issues/41458)에는 값을 36500 이상으로 설정했는데도 대화 기록이 삭제됐다는 보고가 있으며, 업데이트와 재시작 무렵에 일어난 것으로 보입니다.

그러니 정말 중요한 대화라면 `~/.claude/projects` 바깥 어딘가에 사본을 두세요. Claude Code의 정리 기능은 그 밖의 곳은 절대 건드리지 않습니다.

## 함께 걸리기 쉬운 함정: 자동 압축

남겨 둔 대화 기록도 세부 내용이 살아 있어야 쓸모가 있습니다. 대화가 컨텍스트 윈도우를 가득 채우면 Claude Code의 자동 압축(auto-compact)이 대화를 요약으로 바꾸고, 무엇을 시도했는지, 무엇이 실패했는지, 왜 그 방법을 골랐는지가 거기서 빠집니다. 자동 압축은 세 가지(`autoCompactEnabled`, `precomputeCompactionEnabled`, `idleCompaction`)이며, 셋 다 `false`로 설정하면 꺼집니다. [자세한 내용과 대신 할 일](https://compota334.github.io/relevio/ko/articles/claude-code-disable-auto-compact/).

## 손으로 관리하고 싶지 않다면

저는 이런 식으로 세션을 계속 잃다가 무료 오픈 소스 Claude Code 플러그인 [relevio](https://compota334.github.io/relevio/ko/)를 만들었습니다. 첫 세션에서 먼저 물어보고, 동의하면 `cleanupPeriodDays`를 36500으로 설정하고 세 가지 압축을 끕니다. 원래 값으로 되돌릴 수도 있습니다. 또 에이전트가 세션을 끝낼 때마다 저장소에 날짜가 적힌 핸드오프(handoff, 인수인계) 메모를 남기게 해서 다음 세션이 그것부터 읽게 하며, 모든 대화의 암호화 사본을 `~/.claude` 바깥에 보관할 수도 있습니다. 이 사본을 복원하면 `claude --resume`으로 다시 열립니다.

할 수 없는 일도 있습니다. 조직이 관리 설정에 지정한 값을 덮어쓰거나, 아카이브를 설정하기 전에 삭제된 대화를 복구할 수는 없습니다.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

어느 쪽이든 설정은 지금 바꾸세요. 가장 오래된 대화에는 이미 30일 카운트다운이 돌아가고 있습니다.
