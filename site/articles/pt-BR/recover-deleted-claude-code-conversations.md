<!-- Translated from site/articles/recover-deleted-claude-code-conversations.md d141cad0a356. If they differ, the English one is right. -->
---
title: "Como recuperar conversas apagadas do Claude Code"
published: false
description: "claude --resume não acha uma sessão antiga? O que dá para recuperar após a limpeza do Claude Code, onde procurar uma cópia e como colocá-la de volta."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/pt-br/articles/recover-deleted-claude-code-conversations/
---

Resposta curta: só se existir uma cópia do arquivo em outro lugar. O Claude Code não tem lixeira nem desfazer para as transcrições que a limpeza dele apaga. Se um backup, um snapshot do sistema de arquivos ou uma pasta sincronizada pegou o arquivo antes de ele ser apagado, você pode colocá-lo de volta e o `claude --resume` vai abri-lo. Se nada o pegou, a conversa se foi, mesmo que alguma lista ainda a mostre.

Antes de sair procurando, impeça a limpeza de levar mais coisas. Adicione isto a `~/.claude/settings.json` (crie o arquivo se ele não existir):

```json
{
  "cleanupPeriodDays": 36500
}
```

São 100 anos. Precisa ser nas suas configurações de usuário, e não no `.claude/settings.json` de um projeto, porque a limpeza percorre todos os projetos da máquina. Se a sua organização define `cleanupPeriodDays` nas configurações gerenciadas, o valor dela prevalece.

## Por que a conversa desapareceu

O Claude Code guarda cada conversa como um arquivo comum, `~/.claude/projects/<project>/<session>.jsonl`, com o nome do id da sessão. Uma pasta `<session>/` ao lado dele guarda os `subagents/` e `tool-results/` da sessão.

Uma etapa de limpeza apaga esses arquivos quando eles ficam mais antigos que `cleanupPeriodDays`. O padrão são 30 dias. O mínimo é 1, e `0` é rejeitado como inválido ([documentação do Claude Code: dados da aplicação](https://code.claude.com/docs/en/claude-directory#application-data)). Não há aviso. Simon Willison chamou isso de "um comportamento padrão péssimo" em outubro de 2025 ([Don't let Claude Code delete your session logs](https://simonwillison.net/2025/Oct/22/claude-code-logs/)).

Desde o Claude Code v2.1.248, sessões que você iniciou ou continuou pela última vez no aplicativo de desktop do Claude são mantidas com qualquer idade, a menos que as configurações gerenciadas definam `cleanupPeriodDays`. As sessões apagadas são as do terminal e da IDE.

## Ela ainda aparece na lista, mas o resume diz "session not found"

Um item da lista é só metadado. A conversa vivia no arquivo `.jsonl`, e a lista não percebe quando esse arquivo some. Dois relatos mostram até onde isso vai:

- Na [anthropics/claude-code#62959](https://github.com/anthropics/claude-code/issues/62959) (Claude Desktop no Windows, Claude Code 2.1.149), a barra lateral continuava mostrando sessões que a limpeza de 30 dias tinha apagado, e clicar em uma delas dava "session not found on disk". Quem relatou contou 26 entradas quebradas em 38. Um bot fechou a issue por inatividade; o problema não foi corrigido.
- Na [#41458](https://github.com/anthropics/claude-code/issues/41458), arquivos `sessions-index.json` ainda listavam 490 sessões cujos arquivos `.jsonl` estavam todos faltando.

Se o arquivo não está no disco, o item da lista não vai trazê-lo de volta.

## Veja o que ainda está no disco

Quantas transcrições você tem e quanto espaço elas ocupam:

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

Cada projeto ganha uma pasta com o nome do seu caminho, com os separadores transformados em hifens: `/home/user/work/my-repo` vira `-home-user-work-my-repo`. Para listar as transcrições de um projeto, da mais antiga para a mais nova:

```bash
ls -ltr ~/.claude/projects/-home-user-work-my-repo/*.jsonl | head
```

Se a mais antiga tem cerca de 30 dias, a limpeza está rodando. Para achar uma conversa por algo que você lembra dela:

```bash
grep -l 'a phrase you remember' ~/.claude/projects/*/*.jsonl
```

Um arquivo que a limpeza deixa em paz é o `~/.claude/history.jsonl`. Ele guarda os prompts que você digitou, com data, hora e caminho do projeto, até você apagá-lo (a documentação menciona uma exceção: uma configuração HIPAA também o reduz). Ele não tem nenhuma resposta do Claude nem saída de ferramentas, mas mostra quais sessões existiram e o que você pediu nelas, o que ajuda quando você está vasculhando backups:

```bash
grep 'my-repo' ~/.claude/history.jsonl | tail -20
```

## Procure uma cópia nos seus backups

Qualquer coisa que tenha copiado sua pasta pessoal antes da exclusão pode tê-la:

- Time Machine no macOS, Histórico de Arquivos ou Versões Anteriores no Windows, um snapshot do sistema de arquivos no Linux.
- Um programa de backup que você mesmo usa, ou um repositório de dotfiles.
- Uma pasta sincronizada na nuvem, se `~/.claude` ou uma cópia dele estava dentro de uma.

Você quer `~/.claude/projects/<project>/` como estava antes de a conversa passar dos 30 dias (ou do valor que o seu `cleanupPeriodDays` tinha). `.claude` é uma pasta oculta, então primeiro confira se o backup chegou a incluí-la. Restaure para um local temporário, e não direto em `~/.claude`.

## Coloque o arquivo de volta para o claude --resume abri-lo

1. Antes de tudo, confirme que o `cleanupPeriodDays` foi aumentado (início desta página). Um arquivo antigo colocado de volta com o padrão de 30 dias já pode ser apagado na próxima limpeza.
2. Copie-o para a pasta do próprio projeto, com o nome original: `~/.claude/projects/<project>/<session>.jsonl`. Traga também a pasta `<session>/`, se o backup a tiver.
3. Não fique com dois arquivos para o mesmo id de sessão; isso quebra o `--resume`. Se já houver ali um arquivo diferente com esse id, mova-o para outro lugar em vez de apagá-lo.
4. Retome a partir do diretório do projeto:

```bash
cd ~/work/my-repo && claude --resume <session-id>
```

## A configuração não é uma garantia

Aumentar o `cleanupPeriodDays` interrompe a exclusão rotineira de 30 dias. Não interrompeu todas as exclusões:

- A [#41458](https://github.com/anthropics/claude-code/issues/41458), ainda aberta, relata aquelas 490 sessões apagadas enquanto `cleanupPeriodDays: 99999` esteve o tempo todo em `~/.claude/settings.json`, com backups do arquivo no git feitos de hora em hora como prova. Uma causa sugerida por quem relatou é uma atualização de versão que rodou a limpeza sem ler as configurações do usuário, recorrendo aos 30 dias. Isso não foi confirmado.
- A [#62476](https://github.com/anthropics/claude-code/issues/62476), também aberta, pede um padrão diferente, um aviso antes da exclusão e uma lixeira.

Portanto, se uma conversa importa, mantenha uma cópia fora de `~/.claude/projects`, onde a limpeza nunca olha, e faça a cópia rodar com mais frequência do que a limpeza apaga. Qualquer um dos backups acima serve.

Mais sobre a limpeza em si: [O Claude Code apaga conversas após 30 dias: a correção de uma linha](https://compota334.github.io/relevio/pt-br/articles/claude-code-deletes-conversations/). Se o que você perdeu foi o contexto dentro de uma sessão que ainda existe, isso é o auto-compact, outro problema: [como desativar o auto-compact](https://compota334.github.io/relevio/pt-br/articles/claude-code-disable-auto-compact/).

## Se você quer automatizar isso

Transparência: criei o [relevio](https://compota334.github.io/relevio/pt-br/), um plugin gratuito para o Claude Code, sob a licença MIT, depois de perder conversas dessa forma. Para esse problema, ele faz duas coisas.

Se você disser que sim, ele define `cleanupPeriodDays` como 36500 nas suas configurações de usuário, e pode devolver o valor anterior.

Ele também oferece um histórico criptografado opcional de todas as conversas em `~/.relevio/`, fora de `~/.claude`, criptografado com [age](https://age-encryption.org). Cada sessão é arquivada quando termina, e cada início de sessão faz uma varredura atrás das que tenham ficado de fora. `restore <id>` confere cada arquivo antes de mover qualquer coisa, segue as regras da lista acima e imprime a linha `cd ... && claude --resume <id>` para você executar ([como o histórico funciona](https://github.com/compota334/relevio/blob/main/docs/archive.md)).

O que ele não faz: trazer de volta algo apagado antes de o histórico existir. E o histórico fica desligado até você configurá-lo, de um de dois jeitos. Com uma frase secreta, você a escolhe no seu próprio terminal e recebe uma chave de recuperação mostrada uma única vez; se perder as duas, ninguém consegue abrir o histórico, nem o próprio relevio. Com `setup --keychain` não há nada para digitar, porque as chaves ficam no chaveiro do seu computador; se perder o computador, você perde o histórico, a menos que antes tenha salvado chaves próprias e configurado uma cópia em outro lugar.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
