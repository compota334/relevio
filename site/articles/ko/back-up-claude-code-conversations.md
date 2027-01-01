<!-- Translated from site/articles/back-up-claude-code-conversations.md c19541150dd9. If they differ, the English one is right. -->
---
title: "Claude Code 대화 백업 방법: 전부 암호화해서 보관하기"
published: false
description: "Claude Code는 채팅을 평문 파일로 저장하고 30일 뒤 삭제합니다. 손으로, 또는 자동으로 암호화 백업하고 대화 하나를 복원하는 방법을 정리했습니다."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/ko/articles/back-up-claude-code-conversations/
---

Claude Code의 대화는 `~/.claude/projects/`에 있는 평범한 파일입니다. 작은 암호화 도구인 [age](https://age-encryption.org)를 쓰면 명령 한 줄로 모든 대화의 암호화 사본을 만들 수 있습니다(Linux와 macOS).

```bash
tar -czf - -C ~/.claude projects | age -p -o claude-chats-$(date +%F).tar.gz.age
```

암호 문구를 물어보며, 그냥 Enter를 누르면 하나 만들어 줍니다. 암호 문구는 비밀번호 관리자에 보관하세요. 이것이 없으면 아무도 파일을 열 수 없습니다. age는 `sudo apt install age` 또는 `brew install age`로 설치합니다.

이렇게 만든 것은 오늘 시점의 사본입니다. 아래에서는 Claude Code가 원본을 지우지 못하게 하는 법, 사본이 저절로 만들어지게 하는 법, 대화 하나를 복원하는 법, 그리고 이 모든 것을 대신해 주는 플러그인을 설명합니다.

## 먼저, 삭제부터 막기

Claude Code는 터미널과 IDE의 대화를 30일이 지나면 삭제합니다. `~/.claude/settings.json`에 다음을 넣으세요.

```json
{
  "cleanupPeriodDays": 36500
}
```

100년에 해당하는 값입니다. `0`은 절대 쓰지 마세요. 유효하지 않은 값입니다. [이 설정 자세히 보기](https://compota334.github.io/relevio/ko/articles/claude-code-deletes-conversations/). 이렇게 하면 가장 흔한 원인은 사라지지만, 버그나 고장 난 디스크, 지워진 폴더 때문에 파일이 사라지는 일은 여전히 생길 수 있습니다. 사본은 그럴 때를 위한 것입니다.

## 암호화해야 하는 이유

대화에는 Claude가 읽은 것이 그대로 담깁니다. 코드, 명령 출력, 때로는 어떤 파일에 들어 있던 비밀번호까지요. `~/.claude` 안에서는 이 모두가 읽을 수 있는 텍스트입니다. Google Drive나 USB 디스크에 사본을 두면 그 텍스트가 컴퓨터 밖으로 나가므로, 내보내기 전에 암호화하세요.

## 사본이 저절로 만들어지게 하기

암호 문구 방식은 누군가 직접 입력해야 합니다. 아무도 없는 상태에서 사본을 만들려면 키 한 쌍을 사용하세요. 공개 키로 암호화하고, 개인 키로만 열 수 있습니다.

```bash
age-keygen -o claude-backup-key.txt
```

이 명령은 `age1`로 시작하는 공개 키를 출력합니다. 동기화되는 폴더나 git 저장소 바깥에서 실행하세요. `claude-backup-key.txt`는 비밀번호 관리자로 옮기고 컴퓨터에서는 삭제합니다. 그런 다음 `cron`이나 `launchd`로 아래 명령을 매일 실행하되, 공개 키와 폴더는 자신의 것으로 바꾸세요.

```bash
mkdir -p ~/Backups
tar -czf - -C ~/.claude projects | age -r age1yourpublickey -o ~/Backups/claude-chats-$(date +%F).tar.gz.age
```

저장 위치를 Google Drive, Dropbox, Syncthing이 이미 복사하고 있는 폴더로 지정하면 컴퓨터 밖에도 사본이 생깁니다. crontab 안에서는 `%`가 별도의 의미를 가지므로 `%F` 대신 `\%F`라고 써야 합니다. 또 `cron`과 `launchd`는 Homebrew가 프로그램을 설치하는 위치를 찾지 않으므로, `command -v age`가 출력하는 전체 경로를 적어 주세요. 그런 다음 예약 작업을 한 번 실행해 보고 파일이 생겼는지 확인하세요. 이런 작업은 실패해도 아무에게도 알려 주지 않습니다.

약점도 있습니다. 파일 하나하나가 전체 사본이라 용량이 계속 쌓입니다. 오래된 것은 지우고, 가장 최신 파일이 정말 있는지 확인하세요.

## 대화 하나 복원하기

사본은 `~/.claude` 위에 덮어 풀지 말고 새 폴더에 푸세요. 풀려 나오는 내용은 누구나 읽을 수 있으므로, 동기화되는 폴더나 git 저장소 바깥을 고르세요.

```bash
mkdir restored
age -d claude-chats-2026-12-31.tar.gz.age | tar -xzf - -C restored
```

키 쌍을 썼다면 `age -d -i claude-backup-key.txt`를 사용합니다. 그다음 `<session-id>.jsonl` 파일을, 같은 이름의 폴더가 있으면 그 폴더까지, `~/.claude/projects/` 아래의 같은 프로젝트 폴더로 복사하세요. 해당 프로젝트 폴더에서 `claude --resume <session-id>`를 실행하면 대화가 열립니다. 어떤 대화인지 모르겠다면 `grep -l 'a phrase you remember' restored/projects/*/*.jsonl`로 찾을 수 있습니다.

작업이 끝나면 `restored`를 삭제하세요. 이 과정 전체를 필요해지기 전에 한 번 해 보세요. 한 번도 열어 보지 않은 백업은 열릴 거라는 추측일 뿐입니다.

## 알아서 해 주기를 원한다면

저는 Claude Code용 무료 플러그인 [relevio](https://compota334.github.io/relevio/ko/)를 만들고 있습니다. 동의하면 relevio가 30일 제한을 대신 늘려 줍니다. "암호화 사본 설정해 줘"라고 말하면 다음 일도 합니다.

- 이미 있는 대화부터 시작해, 새 대화는 세션이 끝날 때마다 age로 내 컴퓨터에서 암호화해 추가합니다. 서브에이전트와 도구 실행 결과도 포함됩니다.
- 대화마다 파일 하나씩 보관하므로, 하나만 골라 되살릴 수 있습니다.
- 요청하면 내 Google Drive, Dropbox, Backblaze B2 또는 S3에 사본을 보냅니다(동기화되는 폴더를 통하거나 `rclone`을 사용합니다). 이름까지 암호화하며, 온전히 도착했는지 확인합니다.
- 새 컴퓨터에서 전부 다시 가져옵니다.

암호 문구와 복구 키는 내 터미널에서 한 번만 입력하며, 다른 누구도 갖고 있지 않습니다. 둘 다 잃어버리면 사본은 열 수 없습니다. 묶음 파일은 평범한 age 파일이라 relevio 없이도 열 수 있습니다.

Relevio가 하지 않는 일도 있습니다. 예전 대화 안을 검색하지 않고, 대화를 팀과 공유하지 않으며, Codex나 ZCode의 대화는 보관하지 않습니다. 팀을 위해서는 다른 것이 있습니다. 세션마다 저장소에 남기는 [핸드오프](https://compota334.github.io/relevio/ko/articles/claude-code-handoff-template/)입니다.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
