<!-- Translated from docs/faq.md 1031ef38da41. If they differ, the English one is right. -->
# 자주 묻는 질문

[relevio](README.ko.md) 문서의 일부입니다. 웹사이트는 이 페이지를 그대로 가져다 씁니다.

## FAQ

### Claude Code는 왜 예전 대화를 지우나요?

Claude Code는 `cleanupPeriodDays`보다 오래된 대화를 모두 지웁니다. 기본값은 30일이고,
아무 알림 없이 컴퓨터에 있는 모든 프로젝트에 적용됩니다. 지워진 대화는
`claude --resume`으로도 열 수 없습니다. `~/.claude/settings.json`에서 직접 값을 늘릴 수
있습니다(예: `"cleanupPeriodDays": 36500`, 100년). relevio는 이 설정을 대신 바꾸고, 원래
값이 무엇이었는지 알려 줍니다. 아직 해결되지 않은 Claude Code 버그 때문에 일부 대화가 여전히
지워질 수 있어서, relevio는 대화마다 사본을 보관하는
[암호화 아카이브](../archive.md)도 제공합니다.

### Claude Code에서 자동 압축(auto-compact)을 끄려면 어떻게 하나요?

Claude Code에는 자동 압축이 세 가지 있습니다. `autoCompactEnabled`(윈도우가 가득 찰 때),
`precomputeCompactionEnabled`, 그리고 `idleCompaction`(긴 대화를 한 시간쯤 방치했을
때)입니다. 설정에서 셋 다 `false`로 바꾸면 꺼집니다. relevio가 대신 설정해 줍니다
([자세히](../reference.md#claude-codes-automatic-compaction-is-turned-off)).
압축을 꺼 두면 오래된 대화도 세부 내용이 그대로 남아, 몇 주 뒤에도 다시 열 수 있습니다.
다른 설정 파일이 압축을 다시 켜면(Claude Code v2.1.334부터는 이 경우 대부분의 1M 모델에서
400K 토큰 부근에 요약합니다), relevio가 어떤 파일인지 알려 주고 요약이 시작되기 전에
경고가 나오도록 시점을 앞당깁니다
([자세히](../reference.md#when-something-turns-it-back-on)).

### 컨텍스트 윈도우가 가득 차면 어떻게 되나요?

자동 압축이 켜져 있으면 Claude Code가 대화를 요약으로 바꿉니다. 무엇을 시도했고, 무엇이
실패했고, 무엇이 하다 만 상태인지 같은 세부 내용은 사라집니다. 에이전트는 자기 윈도우가
얼마나 찼는지 볼 수 없어서, 85%에서 큰 변경을 시작했다가 중간에 한계에 부딪힐 수 있습니다.
relevio는 약 10%마다 에이전트에게 사용량을 토큰 단위로 알려 줍니다. 80%가 되면 아직 제대로
정리할 여유가 있을 때 handoff(핸드오프, 다음 세션에 넘기는 인수인계 문서)를 쓰고 세션을
마무리하게 합니다.

### 컨텍스트를 잃지 않고 내일 이어서 하려면 어떻게 하나요?

핸드오프를 남기고 세션을 끝내세요. `docs/handoff/`에 저장되는 날짜가 붙은 파일로, 무엇을 했는지(커밋 해시 포함), 무엇이 남았는지, 왜 그런지가
담깁니다. 다음 세션은 `/kickoff`로 엽니다. 그러면 코드를 건드리기 전에 그 핸드오프를 읽고
거기서부터 이어 갑니다. 이전 대화 자체도 `claude --resume <session-id>`로 다시 열 수
있고, `/revisit <topic>`이 그 대화를 찾아 줍니다.

### 팀에서도 쓸 수 있나요?

네. 브랜치마다 핸드오프가 따로 쌓이고, 보드에서 누가 어디에 진행 중인 작업이 있는지 볼 수
있습니다. 지금 고치려는 파일을 아직 병합되지 않은 다른 브랜치에서도 바꾸고 있으면 에이전트가
알려 줍니다.
[docs/teams.md](../teams.md)를 보세요.

### ZCode나 GLM 모델에서도 작동하나요?

네. relevio는 [ZCode](../install.md#zcode-zai-support)에서 플러그인으로 실행되며, Claude Code에
연결한 GLM 모델도 실제 윈도우 크기로 인식합니다.

### 제 코드나 대화를 어딘가로 보내나요?

아니요. relevio는 프로젝트 안에서 로컬로 실행되며, 코드나 대화를 어디로도 보내지 않습니다.
기본 설정에서 세션을 열면 네트워크 호출이 두 번 일어납니다. 하나는 프로젝트의 원격 저장소에서 하는 `git
fetch`이고, 다른 하나는 업데이트가 있는지 알려 주기 위해 GitHub에서 relevio의 공개된 버전
번호를 읽는 것입니다. 버전마다 첫 세션에서는 GitHub 릴리스에서 relevio 프로그램도 내려받습니다.
암호화 아카이브는 `~/.relevio/`에만 있습니다. 다른 곳에 사본을 두기로 하거나 타임스탬프를
켠 경우만 예외이며, 타임스탬프는 해시값만 보내고 내용은 절대 보내지 않습니다. relevio는
[MIT](../../LICENSE) 라이선스로 배포되는 무료 오픈 소스입니다.
