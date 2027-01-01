<!-- Translated from site/articles/claude-code-disable-auto-compact.md ca74cc852bbd. If they differ, the English one is right. -->
---
title: "Claude Code 자동 압축(auto-compact) 끄는 법: 설정 3개"
published: false
description: "Claude Code의 자동 압축은 하나가 아니라 세 가지입니다. 셋 다 끄는 설정, 설정을 넣을 위치, 그리고 끄고 나면 무엇이 문제가 되는지 설명합니다."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ko/articles/claude-code-disable-auto-compact/
---

`~/.claude/settings.json`에 이미 있는 키들 옆에 다음을 넣으세요.

```json
{
  "autoCompactEnabled": false,
  "precomputeCompactionEnabled": false,
  "idleCompaction": false
}
```

이 파일은 컴퓨터의 모든 프로젝트에 적용됩니다. 저장소 하나에만 적용하려면 대신 그 프로젝트의 `.claude/settings.json`을 사용하세요. 그 파일을 커밋하면 저장소를 클론하는 모든 사람에게 같은 동작이 적용됩니다.

`/compact`를 직접 입력하는 것은 그대로 됩니다. 이 키들은 Claude Code가 스스로 압축하는 것만 막습니다.

## 키가 하나가 아니라 셋인 이유

검색해서 나오는 답변 대부분은 `autoCompactEnabled`만 말하고 끝납니다. 현재 버전에서는 그것만으로 충분합니다. 이 설정을 끄면 Claude Code는 셋 중 어느 것도 하지 않습니다(v2.1.316에서 확인했습니다). 저는 나머지 둘도 함께 끕니다. 누군가 첫 번째를 다시 켜더라도 꺼진 상태로 남게 하기 위해서입니다. 셋 다 기본으로 켜져 있습니다.

- `autoCompactEnabled`는 컨텍스트 윈도우가 가득 차면 대화를 요약합니다.
- `precomputeCompactionEnabled`는 필요해지기 전에 백그라운드에서 그 요약을 미리 작성합니다. "Compacted using a summary written while you were away"라는 문구를 본 적이 있다면, 바로 이것입니다.
- `idleCompaction`(v2.1.290부터)은 한 시간쯤 방치한 긴 대화를 프롬프트 캐시가 만료되기 직전에 압축합니다. "Compacted while idle"이라고 표시됩니다.

사용 중인 Claude Code가 구버전이라 이 키 중 하나를 모르더라도 그냥 추가해 두세요. 구버전은 모르는 키를 무시하며, 미리 넣어 두면 나중에 업데이트가 슬그머니 압축을 다시 시작하는 일이 없습니다.

## 끄면 잃는 것

압축을 끄면, 컨텍스트 윈도우가 가득 찬 세션은 오류를 내고 멈춥니다. 무언가가 요약해서 계속 이어 가 주지 않습니다. 이것이 맞바꾸는 조건입니다. 대화 전체를 지키는 대신 안전망도 잃습니다.

문제는 모델이 자기 윈도우가 얼마나 찼는지 볼 수 없다는 점입니다. 사용자는 상태 표시줄(statusline)에서 볼 수 있지만 모델은 볼 수 없어서, 85%에서 태연히 큰 리팩터링을 시작했다가 중간에 공간이 떨어지고, 절반만 적용된 변경이 세션의 마지막 작업으로 남습니다.

또 이 키들을 끈다고 해서 긴 세션의 모든 세부 내용이 반드시 보존되는 것은 아닙니다. 긴 세션에서 이 설정들로 제어되지 않는 메커니즘이 오래된 도구 실행 결과를 지운다는 보고가 있습니다([anthropics/claude-code#42542](https://github.com/anthropics/claude-code/issues/42542)).

## 세션을 직접 마무리하기

그러므로 자동 압축을 대신하는 방법은 한계에 닿기 전에 멈추고 다음 세션을 위한 메모를 남기는 것입니다.

1. 80% 부근이 되면 새 일을 시작하지 말고, 벌여 놓은 작업을 말이 되는 지점까지 마무리하세요.
2. 에이전트에게 핸드오프(handoff, 인수인계 문서)를 요청하세요. 무엇을 했는지(커밋 해시 포함), 무엇이 어떤 순서로 남았는지, 무엇이 왜 열린 채로 남았는지를 담습니다. 날짜가 붙은 파일로 저장소에 저장해서 코드와 함께 이동하게 하세요.
3. 다음 세션은 코드를 건드리기 전에 에이전트가 그 파일부터 읽게 하며 시작하세요.

예전 대화는 디스크에 온전히 남으므로, `claude --resume`으로 다시 열어 왜 그렇게 했는지 물어볼 수 있습니다. 단, Claude Code가 삭제하기 전까지입니다. 기본적으로 30일이 지난 대화는 삭제되며, 이는 `cleanupPeriodDays`로 조절합니다([삭제를 막는 방법](https://compota334.github.io/relevio/ko/articles/claude-code-deletes-conversations/)).

## 설정까지 맡기고 싶다면

위의 절차가 기본 동작이 되도록 무료 오픈 소스 Claude Code 플러그인 [relevio](https://compota334.github.io/relevio/ko/)를 만들었습니다. 사용자가 동의하면 세 키를 `false`로 설정하고 `cleanupPeriodDays`를 늘리며, 원래 값으로 되돌릴 수도 있습니다. 약 10%마다 에이전트에게 컨텍스트 사용량을 토큰 단위로 알리고, 80%가 되면 핸드오프로 마무리하기 위한 체크리스트를 건넵니다. `/relevio:handoff`는 핸드오프를 작성하고, `/relevio:kickoff`는 최신 핸드오프에서 다음 세션을 시작합니다. 모든 대화의 사본을 `~/.claude` 바깥에 보관하는 암호화 아카이브도 선택해서 쓸 수 있습니다.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

윈도우가 더 커지는 것은 아닙니다. 에이전트가 경고를 무시하고 계속 밀어붙이면 세션은 여전히 오류로 끝납니다. 달라지는 것은, 일찍 멈추는 일이 기억해 둬야 할 일이 아니라 일상적인 절차가 된다는 점입니다.
