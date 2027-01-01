<!-- Translated from site/articles/leave-claude-code-working-alone.md 8d620e15f896. If they differ, the English one is right. -->
---
title: "Como deixar o Claude Code trabalhando sozinho e achar tudo pronto, não travado"
published: false
description: "Por que uma sessão do Claude Code sem supervisão para logo depois que você sai, o que dizer antes de sair e o que conferir quando voltar."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/pt-br/articles/leave-claude-code-working-alone/
---

Antes de sair, envie isto e espere a resposta:

```text
Vou ficar fora por algumas horas. Antes de eu ir, faça todas as perguntas que
você conseguir prever.
Depois disso, trabalhe sozinho até terminar o plano:
- Se surgir uma dúvida, siga o caminho que dá para desfazer, anote a pergunta
  com o que você faria e continue.
- Não faça push para a main, não faça deploy e não apague nada que não possa ser
  recuperado.
- Faça commit depois de cada passo que passar nos testes.
- Termine com uma anotação: o que foi feito, o que você não verificou e todas as
  suas perguntas.
```

A primeira linha é a que mais importa: uma pergunta feita agora não o fará parar mais tarde. Depois confirme que ele não vai ficar esperando uma permissão e que o computador não vai entrar em suspensão. Os dois pontos estão abaixo.

## Por que ele para quando você sai

Há quatro motivos comuns:

1. **Ele perguntou algo a você.** A mensagem acima serve para isso.
2. **Ele está esperando uma permissão.** Veja a próxima seção.
3. **Ele encerrou o turno.** O Claude terminou um passo, escreveu um resumo e parou, como faz quando você está presente. Um plano numerado com um fim claro ajuda: "você terminou quando tudo isto passar".
4. **O computador entrou em suspensão.** Uma sessão no seu terminal precisa da máquina ligada e acordada. Desative a suspensão durante a noite, ou use uma [tarefa na nuvem](https://code.claude.com/docs/en/routines) (uma prévia de pesquisa), que roda sem o seu computador, em um clone do seu repositório.

## Permissões, sem escancarar a porta

No [modo automático](https://code.claude.com/docs/en/permission-modes), um segundo modelo revisa as ações no seu lugar, então o Claude pergunta muito menos a você. Desde a versão 2.1.283, as sessões no terminal e no VS Code começam nesse modo, a menos que suas configurações digam o contrário. Antes de confiar nele durante a noite:

- **Ele ainda pode parar.** Depois de 3 ações bloqueadas seguidas, ou 20 no total, ele volta a perguntar a você.
- **Ele deixa o Claude fazer push.** Por padrão, um push para qualquer branch do repositório em que você está normalmente passa sem perguntar.
- **O que você diz conta.** "Não faça push" na conversa funciona como um limite.
- **O que você diz pode se perder.** O limite é lido da conversa a cada vez. Se uma sessão longa for resumida e aquela mensagem sumir, o limite pode sumir junto. Coloque o que importa também em uma regra de negação, em `.claude/settings.json`:

```json
{
  "permissions": {
    "deny": ["Bash(git push *)", "Bash(npm publish *)"]
  }
}
```

Isso bloqueia um comando escrito como `git push`, para qualquer branch, também dentro de um comando maior como `npm test && git push`. A regra compara o texto, então `git -C . push` ainda passa ([documentação](https://code.claude.com/docs/en/permissions)). Para um push que não pode acontecer de jeito nenhum, proteja a branch no servidor, ou deixe a máquina sem as credenciais.

Não use `bypassPermissions` na sua própria máquina para isso. A documentação o reserva para contêineres e máquinas virtuais isolados.

## Dê a ele um jeito de saber que está certo

Não há ninguém lá para dizer "isso não parece certo". Alguma coisa precisa dizer: testes, um verificador de tipos, um script que carrega a página. Se a tarefa não tem nada disso, faça disso o primeiro passo. Sem uma verificação, ele pode seguir na direção errada por horas.

Mantenha o trabalho em uma branch própria, também. Se a noite correr mal, você pode descartar a branch.

## Comece com espaço na janela de contexto

Uma sessão que já está longa pode atingir o limite enquanto você dorme. O Claude Code então troca a conversa por um resumo, e detalhes do começo podem se perder. `/context` mostra o quanto ela está cheia. Comece um trabalho longo em uma sessão nova. Se você está no meio de algo, peça que ele escreva um [handoff](https://compota334.github.io/relevio/pt-br/articles/claude-code-handoff-template/) (a passagem de bastão por escrito) e abra uma nova sessão a partir dele.

## Quando você voltar

Nesta ordem:

1. Leia as perguntas dele, antes do código. Elas mostram onde ele teve de supor.
2. Leia o que ele diz que não verificou.
3. Rode os testes você mesmo, no último commit.
4. `git log --stat main..` mostra o que ele colocou em commits, e `git status`, o que ficou de fora. Procure arquivos que você não esperava.

Se não houver anotação no final, considere o trabalho inacabado e parta do último commit que passa nos testes.

## Se você faz isso com frequência

O [relevio](https://compota334.github.io/relevio/pt-br/), um plugin gratuito para o Claude Code que eu desenvolvo, tem um modo para isso. Você diz "vou sair, continue sozinho", e o agente é orientado a perguntar o que consegue prever e a anotar para você as perguntas que surgirem depois. Se um turno termina sem nada em execução que vá acordar o agente, e a sessão não foi encerrada, o relevio o manda de volta ao trabalho, uma vez por turno. Se ele insistir em parar, ele para. O relevio não marca a sessão como encerrada até que um handoff que a cite esteja em um commit. Com a regra de negação acima, esse handoff fica no seu computador até você fazer push dele. O modo não dá ao agente nenhuma permissão nova, não consegue acordar um computador que entrou em suspensão e funciona só no Claude Code.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
