<!-- Translated from site/articles/back-up-claude-code-conversations.md c19541150dd9. If they differ, the English one is right. -->
---
title: "Como fazer backup criptografado das conversas do Claude Code"
published: false
description: "O Claude Code guarda os chats em arquivos comuns e os apaga depois de 30 dias. Faça backup criptografado, à mão ou automático, e restaure um deles."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/pt-br/articles/back-up-claude-code-conversations/
---

Suas conversas são arquivos comuns em `~/.claude/projects/`. Com o [age](https://age-encryption.org), uma pequena ferramenta de criptografia, um único comando faz uma cópia criptografada de todas elas (Linux e macOS):

```bash
tar -czf - -C ~/.claude projects | age -p -o claude-chats-$(date +%F).tar.gz.age
```

Ele pede uma frase secreta, ou inventa uma se você apertar Enter. Guarde-a em um gerenciador de senhas: sem ela, ninguém consegue abrir o arquivo. Instale o age com `sudo apt install age` ou `brew install age`.

Isso é só a cópia de hoje. A seguir: como impedir o Claude Code de apagar os originais, como automatizar a cópia, como restaurar uma conversa e um plugin que faz tudo isso.

## Primeiro, pare a exclusão

O Claude Code apaga as conversas do terminal e da IDE depois de 30 dias. Coloque isto em `~/.claude/settings.json`:

```json
{
  "cleanupPeriodDays": 36500
}
```

São 100 anos. Nunca use `0`: não é um valor válido. [Mais sobre essa configuração](https://compota334.github.io/relevio/pt-br/articles/claude-code-deletes-conversations/). Ela elimina a causa mais comum, mas um arquivo ainda pode sumir por causa de um bug, de um disco quebrado ou de uma pasta apagada. É para isso que serve a cópia.

## Por que criptografar

Uma conversa contém o que o Claude leu: seu código, a saída de comandos, às vezes uma senha que estava em um arquivo. Em `~/.claude`, tudo isso é texto legível. Uma cópia no Google Drive ou em um disco USB leva esse texto para fora do seu computador, então criptografe antes que ele saia.

## Automatize a cópia

Uma frase secreta precisa de alguém para digitá-la. Para uma cópia feita sem ninguém por perto, use um par de chaves. A pública criptografa, e só a privada abre:

```bash
age-keygen -o claude-backup-key.txt
```

O comando imprime a chave pública, que começa com `age1`. Faça isso fora de qualquer pasta sincronizada ou repositório git. Leve `claude-backup-key.txt` para o seu gerenciador de senhas e apague-o do computador. Depois execute isto todos os dias, com `cron` ou `launchd`, usando a sua própria chave pública e a sua pasta:

```bash
mkdir -p ~/Backups
tar -czf - -C ~/.claude projects | age -r age1yourpublickey -o ~/Backups/claude-chats-$(date +%F).tar.gz.age
```

Aponte para uma pasta que o Google Drive, o Dropbox ou o Syncthing já copiam, e você terá uma cópia fora do computador também. Em um crontab, escreva `\%F` em vez de `%F`, porque ali o `%` tem um significado próprio. O `cron` e o `launchd` não procuram programas onde o Homebrew os instala, então escreva o caminho completo que `command -v age` mostra. Depois rode a tarefa agendada uma vez e confira se o arquivo está lá: uma tarefa assim falha sem avisar ninguém.

O ponto fraco: cada arquivo é uma cópia inteira, então eles vão se acumulando. Apague os antigos e confira se o mais recente está mesmo lá.

## Restaurar uma conversa

Abra a cópia em uma pasta nova, e não por cima de `~/.claude`. Escolha um lugar fora de qualquer pasta sincronizada ou repositório git, porque o que sai de lá é legível:

```bash
mkdir restored
age -d claude-chats-2026-12-31.tar.gz.age | tar -xzf - -C restored
```

Com um par de chaves, é `age -d -i claude-backup-key.txt`. Depois copie o arquivo `<session-id>.jsonl`, e a pasta de mesmo nome, se houver, para a mesma pasta de projeto em `~/.claude/projects/`. A partir da pasta desse projeto, `claude --resume <session-id>` a abre. Se você não sabe qual é, `grep -l 'a phrase you remember' restored/projects/*/*.jsonl` a encontra.

Apague `restored` quando terminar. Experimente tudo isso uma vez antes de precisar. Um backup que ninguém abriu é um palpite.

## Se você quer que façam isso por você

Eu desenvolvo o [relevio](https://compota334.github.io/relevio/pt-br/), um plugin gratuito para o Claude Code. Se você disser que sim, ele aumenta os 30 dias para você. Se você disser "configure a cópia criptografada", ele também:

- começa pelas conversas que você já tem e adiciona cada nova quando a sessão dela termina, com age, no seu computador, incluindo os subagentes e os resultados de ferramentas;
- guarda um arquivo para cada conversa, para você poder trazer de volta só uma;
- envia uma cópia para o seu próprio Google Drive, Dropbox, Backblaze B2 ou S3, se você pedir (por uma pasta sincronizada, ou com `rclone`), com os nomes também criptografados, e confere se ela chegou inteira;
- traz tudo de volta em um computador novo.

Você digita uma frase secreta e uma chave de recuperação uma única vez, no seu próprio terminal, e ninguém mais as tem. Se você perder as duas, a cópia não pode ser aberta. Os pacotes são arquivos age comuns, então você pode abri-los sem o relevio.

O que ele não faz: buscar dentro de conversas antigas, compartilhá-las com sua equipe ou guardar as do Codex ou do ZCode. Para a equipe, ele tem outra coisa, um [handoff](https://compota334.github.io/relevio/pt-br/articles/claude-code-handoff-template/) que cada sessão deixa no repositório.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
