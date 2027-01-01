<!-- Translated from site/articles/claude-code-context-window-full.md d7802c929947. If they differ, the English one is right. -->
---
title: "Claude Code Prompt is too long(컨텍스트 한도 초과) 해결법"
published: false
description: "Claude Code가 Prompt is too long, Context limit reached로 멈췄나요? /compact나 /clear를 실행하세요. 자동 압축이 안 걸리는 이유와 예방법도 설명합니다."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ko/articles/claude-code-context-window-full/
---

`/compact`를 입력하고 메시지를 다시 보내세요. 그래도 실패하면 `/clear`를 입력해 새 대화를 시작하세요(예전 대화는 나중에 `/resume`으로 다시 불러올 수 있습니다).

해결법은 이게 전부입니다. 대화와 첨부한 내용을 합친 크기가 모델의 컨텍스트 윈도우보다 커져서 요청이 거부된 것입니다. 이 글의 나머지 부분에서는 이 방법이 통하지 않는 경우, 자동 압축이 왜 막아 주지 못했는지, 그리고 작업 도중에 이 문제를 겪지 않는 방법을 다룹니다.

## /compact가 통하지 않을 때

이 오류에는 몇 가지 변형이 있고, 문구를 보면 어떤 상황인지 알 수 있습니다.

- `Context limit reached · /compact or /clear to continue`는 일반적인 경우입니다. 압축하거나 비우면 됩니다.
- 같은 메시지가 `auto-compact is off · /config to turn it on`으로 끝나면, 설정에서 자동 압축이 꺼져 있다는 뜻입니다. 수동 압축은 그대로 됩니다.
- `Prompt is too long · automatic compaction failed: <some other error>`는 압축은 실행됐지만 모델을 사용할 수 없거나 인증에 실패하는 등 다른 문제에 부딪혔다는 뜻입니다. [오류 레퍼런스](https://code.claude.com/docs/en/errors)에 따르면, 그 오류를 해결하기 전까지 `/compact`는 같은 오류로 계속 실패하므로 메시지에 나온 오류부터 고치세요.
- 대화를 압축할 수 없다("cannot be compacted")는 메시지는 주고받은 것이 한 번뿐이라 요약할 이전 내용이 없다는 뜻입니다. `/clear`를 실행한 뒤, 붙여 넣는 텍스트나 첨부 파일, 도구를 줄여서 다시 보내세요.
- `Input is too long for requested model`은 같은 문제의 Amazon Bedrock 버전입니다.

압축하는 도중에 Claude를 중단했다면 아무것도 압축되지 않은 것입니다. 대화는 그대로이고, 여전히 압축이 필요합니다.

## 자동 압축이 작동하지 않은 이유

자동 압축은 기본으로 켜져 있으며, 이 지점에 이르기 전에 대화를 요약하게 되어 있습니다. 그런데 가끔 그러지 않습니다. 착각이 아닙니다. 공개된 보고가 있습니다.

- [#66144](https://github.com/anthropics/claude-code/issues/66144) (열림, v2.1.168): 컨텍스트가 100%가 됐는데 자동 압축이 되지 않고, 수동으로 `/compact`를 할 때까지 세션이 멈춥니다. 보고자에 따르면 약 12개 버전에 걸쳐 발생했고, `CLAUDE.md`의 지시도 소용이 없었습니다.
- [#63015](https://github.com/anthropics/claude-code/issues/63015) (열림, v2.1.153): 상태 표시줄은 100% 사용이라고 했지만, 보고자가 200K 기준으로 직접 계산하면 약 90%였고 압축은 일어나지 않았습니다. 수동 `/compact`는 작동했습니다.
- [#46348](https://github.com/anthropics/claude-code/issues/46348) (닫힘, v2.1.100): 큰 첨부 파일을 넣은 뒤 `Prompt is too long`이 반복됐습니다. 보고자는 큰 붙여넣기 한 번이 단숨에 임계값을 넘어 버린 것으로 추정합니다.

혼란스러운 이유 중 하나는 "100%"가 서로 다른 두 가지를 뜻할 수 있기 때문입니다. 로컬 세션에서 상태 표시줄의 `used_percentage`는 자동 압축이 켜져 있으면 자동 압축 윈도우를 기준으로, 꺼져 있으면 전체 컨텍스트 윈도우를 기준으로 계산됩니다(v2.1.336 이전에는 항상 전체 윈도우 기준이었습니다). 따라서 100%는 "모델의 한계"가 아니라 "압축 시점"일 수 있습니다. 두 도구가 서로 다른 숫자를 보여 준다면, 무엇이 고장 났는지 판단하기 전에 각각 무엇을 재고 있는지 확인하세요.

임계값 자체는 모델별로 정해집니다. [모델 설정 문서](https://code.claude.com/docs/en/model-config)에 따르면, 기본적으로 1M 윈도우를 가진 현행 모델은 400K 토큰 부근에서 압축하고, 확장 컨텍스트를 쓰지 않는 Sonnet 4.6과 Opus 4.6(그리고 `CLAUDE_CODE_DISABLE_1M_CONTEXT=1`을 설정한 모든 모델)은 200K 경계에서 압축합니다. 이 지점은 `/autocompact 500k`, `autoCompactWindow` 설정, 한 번의 실행에만 적용되는 `claude --autocompact 500k`, 또는 `CLAUDE_CODE_AUTO_COMPACT_WINDOW`로 옮길 수 있습니다.

## 무엇이 윈도우를 차지하는지 확인하기

`/context`를 실행하세요. 현재 사용량을 색칠한 격자로 보여 주고 무엇을 줄이면 좋을지 제안하며, 이미 한도를 넘었다면 얼마나 넘었는지도 알려 줍니다. 예를 들면 `Context exceeds the 200k-token limit by 94k tokens`처럼요.

이 숫자를 항상 보고 싶다면 `/statusline`으로 상태 표시줄을 설정하세요. 갱신될 때마다 `context_window.used_percentage`와 `context_window.remaining_percentage`를 받습니다([상태 표시줄 문서](https://code.claude.com/docs/en/statusline)).

## 필요한 부분을 잃지 않고 압축하기

아무 지시 없이 `/compact`를 하면 무엇이 중요한지는 요약기가 정합니다. 더 나은 방법이 있습니다. 다음은 [컨텍스트 윈도우 가이드](https://code.claude.com/docs/en/context-window)에서 가져온 것입니다.

1. 남길 것을 지정하세요: `/compact focus on the auth bug fix`.
2. 대화의 일부만 요약하세요: `/rewind`에서 메시지를 고른 다음 **Summarize from here**(여기부터 요약) 또는 **Summarize up to here**(여기까지 요약)를 선택합니다.
3. 아무것도 요약하지 않고 공간 확보하기: 쓰지 않는 MCP 서버는 `/mcp disable <name>`으로 끄고, 지나치게 큰 `CLAUDE.md` 파일은 줄이세요(`/context`를 보면 어떤 것이 무거운지 나옵니다).

무엇을 잃는지도 알아 두세요. 압축 후에 Claude Code는 프로젝트 루트의 `CLAUDE.md`와 자동 메모리를 다시 불러오고, 최근 수정한 파일을 최대 5개까지 다시 읽습니다. 무엇을 시도했고, 무엇이 왜 실패했는지를 포함한 나머지는 모두 요약이 됩니다. 긴 세션에서 압축 알림이 전혀 없는데도 오래된 도구 실행 결과가 지워졌다는 보고도 있습니다([#42542](https://github.com/anthropics/claude-code/issues/42542)).

## 작업 도중에 한계에 부딪히지 않으려면

짜증 나는 점은 이 일이 좋은 타이밍에 일어나는 법이 없다는 것입니다. 모델은 자기 컨텍스트가 얼마나 찼는지 볼 수 없어서, 85%에서 태연히 큰 리팩터링을 시작했다가 중간에 공간이 바닥납니다.

효과가 있는 방법은 아직 여유가 있을 때 직접 세션을 마무리하는 것입니다. 80% 부근이 되면 새 일은 시작하지 말고 벌여 놓은 것을 끝내세요. 그런 다음 에이전트에게 저장소 안에 짧은 핸드오프 파일을 쓰게 하세요. 무엇을 끝냈는지(커밋 해시 포함), 무엇이 어떤 순서로 남았는지, 무엇이 왜 열린 채로 남았는지를 담습니다. 다음 세션은 코드를 건드리기 전에 그 파일부터 읽게 하며 시작하세요. 대개는 좋은 메모를 갖고 시작한 새 세션이 압축된 세션보다 낫습니다.

예전 대화도 `claude --resume`으로 모든 세부 내용까지 다시 열 수 있기를 원한다면, [자동 압축을 끄고](https://compota334.github.io/relevio/ko/articles/claude-code-disable-auto-compact/) [Claude Code가 30일 뒤에 대화 기록을 삭제하지 못하게](https://compota334.github.io/relevio/ko/articles/claude-code-deletes-conversations/) 설정하세요.

## 알아서 해 주기를 원한다면

위의 일을 손으로 하는 데 지쳐서, 무료 오픈 소스 Claude Code 플러그인 [relevio](https://compota334.github.io/relevio/ko/)를 만들었습니다. relevio는 에이전트의 첫 도구 호출 때, 그 뒤로는 약 10%마다 윈도우가 얼마나 찼는지 사용한 토큰과 남은 토큰으로 알려 줍니다. 80%가 되면 날짜가 적힌 핸드오프로 마무리하기 위한 체크리스트를 건네고, 85, 90, 95%에서 다시 경고하며, 99%에서는 사용자가 확인할 때까지 에이전트를 멈춥니다. 또한 사용자가 동의하면 Claude Code의 세 가지 자동 압축을 끄고 `cleanupPeriodDays`를 늘리며, 원래 값으로 되돌릴 수도 있습니다. 다음 세션은 `/relevio:kickoff`로 열면 최신 핸드오프에서 시작합니다.

relevio가 하지 않는 일도 있습니다. 컨텍스트 윈도우를 키우거나 위의 자동 압축 버그를 고치지는 않습니다. 세션이 느닷없이 끝나는 대신 의도한 대로 끝나게 해 줄 뿐입니다.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
