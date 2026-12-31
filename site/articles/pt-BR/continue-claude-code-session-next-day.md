<!-- Translated from site/articles/continue-claude-code-session-next-day.md fe0e4d8c6575. If they differ, the English one is right. -->
---
title: "Como continuar a sessão de ontem no Claude Code (e quando não fazer isso)"
published: false
description: "claude --continue reabre a última sessão, claude --resume deixa escolher. O que eles restauram, o que se perde e um jeito melhor de começar o dia."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/pt-br/articles/continue-claude-code-session-next-day/
---

Abra um terminal no mesmo diretório do projeto e execute:

```bash
claude --continue
```

Isso reabre a conversa mais recente daquele diretório. Se a sessão de ontem não foi a última, execute `claude --resume` e escolha-a na lista.

Em geral, é só disso que você precisa. O resto desta página trata dos casos em que isso não funciona, e de por que, em um trabalho de vários dias, talvez seja melhor nem reabrir a sessão antiga.

## Se o --continue abre a sessão errada, ou nenhuma

Algumas coisas costumam atrapalhar, todas tiradas da [documentação de sessões](https://code.claude.com/docs/en/sessions) e da [referência da CLI](https://code.claude.com/docs/en/cli-reference):

- **Diretório errado.** `--continue` (ou `-c`) só olha as sessões do diretório em que você está.
- **Sua última execução foi um script.** `--continue` pula sessões criadas com `claude -p` ou com o Agent SDK. Para essas, use `claude --resume <session-id>`.
- **Você já está dentro do Claude Code.** Digite `/resume` (ou o apelido `/continue`) para trocar de sessão sem sair.
- **A transcrição sumiu.** As transcrições ficam em `~/.claude/projects/<project>/<session-id>.jsonl` e são apagadas depois de `cleanupPeriodDays`, 30 dias por padrão ([detalhes](https://code.claude.com/docs/en/sessions#where-transcripts-are-stored)). Passado esse prazo, não há o que retomar. Aumentar esse valor é uma mudança de uma linha ([como impedir a exclusão](https://compota334.github.io/relevio/pt-br/articles/claude-code-deletes-conversations/)).

Para facilitar o dia seguinte, dê um nome à sessão. Comece com `claude -n auth-refactor`, ou execute `/rename auth-refactor` no meio da sessão ([referência de comandos](https://code.claude.com/docs/en/commands)). Depois:

```bash
claude --resume auth-refactor
```

Se você quer tentar outra abordagem sem mexer na conversa original, `claude --continue --fork-session` a retoma com um novo ID de sessão.

## O que volta e o que não volta

Retomar uma sessão carrega o histórico da conversa (mensagens, chamadas de ferramentas e seus resultados), o modelo e, na maioria dos casos no terminal, o modo de permissão ([o que uma sessão retomada restaura](https://code.claude.com/docs/en/sessions#what-a-resumed-session-restores)).

Ela não restaura algumas opções de inicialização, como `--mcp-config`, `--add-dir`, `--settings` e `--allowedTools`. Passe-as de novo. Tarefas Bash e de monitoramento em segundo plano também não voltam.

E, se a sessão foi compactada, ela abre em uma linha `Conversation compacted`. O que foi resumido não é carregado de novo. Muitas vezes é nesse resumo que foi parar a parte útil: o que você tentou, o que falhou, por que escolheu uma abordagem e não outra ([como desativar o auto-compact](https://compota334.github.io/relevio/pt-br/articles/claude-code-disable-auto-compact/)).

## Por que reabrir uma sessão longa é um mau começo de trabalho

Uma sessão que terminou perto do topo da janela de contexto volta perto do topo da janela de contexto. Você paga para recarregar tudo e depois sobra pouco espaço para a tarefa de hoje. A documentação até menciona um diálogo "Resume this conversation?" que pode aparecer nos planos Pro, Max e Ultra quando você retoma uma conversa longa depois de uma pausa grande, com uma estimativa de quanto do seu limite de uso de 5 horas ela consumiria.

Portanto: retome a sessão antiga quando quiser perguntar algo a ela ("por que abandonamos a abordagem com fila?"). Para trabalho novo, comece uma sessão nova e dê a ela um breve resumo escrito de em que pé as coisas estão.

## Os dois arquivos que levam o contexto de um dia para o outro

Cada sessão começa com a janela de contexto vazia. A [documentação de memória](https://code.claude.com/docs/en/memory) indica o `CLAUDE.md` para o que deve passar adiante. Divida o que você sabe em dois tipos:

**Fatos que ainda serão verdade no mês que vem** vão no `CLAUDE.md` (em `./CLAUDE.md` ou `./.claude/CLAUDE.md`): comandos de build e de teste, convenções, decisões de arquitetura. A documentação sugere mantê-lo com menos de 200 linhas, aproximadamente. `/init` cria um e `/memory` o edita.

**Em que pé está o trabalho de hoje** vai em uma anotação datada, por exemplo `docs/handoff/2026-12-03_retry-logic.md`. "A migração está escrita pela metade, o teste de retry ainda falha e a abordagem com fila foi descartada por causa da ordenação" é verdade hoje e está errado na semana que vem. No `CLAUDE.md`, isso seria carregado em todas as sessões futuras.

Faça commit dos handoffs (as anotações de passagem de bastão). Assim eles viajam com o código e não dependem do que acontecer com o `~/.claude`. Não sobrescreva os antigos; você começa pelo mais recente, e os demais são o histórico.

## O que colocar no handoff

Escreva antes de fechar a sessão, enquanto o Claude ainda tem tudo carregado. Peça que ele cubra:

1. Qual é o trabalho e por quê, em duas ou três frases.
2. O que foi feito, com os hashes dos commits, para que a próxima sessão possa conferir no `git log` em vez de confiar na anotação.
3. Quais arquivos foram tocados.
4. As lições que custaram esforço de verdade, e só elas.
5. O trabalho pendente, com o próximo passo primeiro.
6. Por que cada item em aberto continua em aberto.
7. Tudo o que o git não mostra: serviços em execução, qual ambiente é a fonte da verdade, tarefas longas que podem ser retomadas.

O item 6 é o que mais economiza tempo. "Correção do retry pendente" não diz nada à próxima sessão. "A correção óbvia quebra a idempotência porque o webhook pode chegar duas vezes" a poupa de redescobrir isso do jeito difícil. Reler um arquivo sai barato; redescobrir três becos sem saída, não.

Na manhã seguinte, abra uma sessão nova e faça desta a primeira mensagem: "leia o handoff mais recente em `docs/handoff/` antes de mexer em qualquer código." A conversa de ontem continua disponível para perguntas pelo `claude --resume`.

Não há um recurso nativo de handoff no momento em que escrevo. O pedido é a [anthropics/claude-code#11455](https://github.com/anthropics/claude-code/issues/11455), "Session Handoff / Continuity Support", aberta em novembro de 2025.

## Se você prefere não fazer isso à mão

Escrevi o [relevio](https://compota334.github.io/relevio/pt-br/), um plugin gratuito e de código aberto para o Claude Code, para automatizar essa rotina. O que ele faz:

- Informa ao agente o quanto a janela de contexto está cheia, em tokens, a cada 10%, mais ou menos, e em 80% entrega a ele a lista de passos para encerrar a sessão com um handoff.
- Escreve os handoffs em `docs/handoff/YYYY-MM-DD_<short-title>.md` e monta um índice de todos eles.
- `/relevio:kickoff` abre uma sessão a partir do handoff mais recente da sua branch; `/relevio:handoff` escreve um.
- Cada handoff registra o comando `claude --resume <session-id>` da sua conversa, e `/relevio:revisit <topic>` encontra uma sessão antiga para você.
- Faz o agente parar seus subagentes, temporizadores e tarefas em segundo plano antes de encerrar, ou anotar no handoff os que você quer manter. No Linux, ele também identifica qualquer processo que uma sessão fechada tenha deixado rodando.
- Desativa as três compactações automáticas do Claude Code, aumenta o `cleanupPeriodDays` para 36500 e pode, opcionalmente, guardar uma cópia criptografada de cada conversa.

Ele não muda o que o `--resume` restaura, e o handoff continua sendo escrito pelo agente, então só é tão bom quanto o que a sessão sabia. O que o relevio acrescenta é o momento certo e a rotina: o aviso chega enquanto ainda há espaço para escrevê-lo.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
