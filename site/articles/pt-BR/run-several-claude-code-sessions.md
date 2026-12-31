<!-- Translated from site/articles/run-several-claude-code-sessions.md 38f16e84b925. If they differ, the English one is right. -->
---
title: "Como rodar várias sessões do Claude Code em um projeto sem se perder"
published: false
description: "Qual forma de trabalhar em paralelo no Claude Code usar, como isolar cada sessão e um único arquivo que diz em que pé está o projeto inteiro."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/pt-br/articles/run-several-claude-code-sessions/
---

Dê a cada sessão a própria cópia do repositório e uma tarefa que ela consiga terminar sozinha:

```bash
claude --worktree login
```

Execute de novo em outro terminal, com outro nome. Cada sessão ganha a própria pasta em `.claude/worktrees/` e a própria branch, chamada `worktree-login` neste caso ([documentação](https://code.claude.com/docs/en/worktrees)). Duas sessões deixam de editar o mesmo arquivo no disco. A nova branch parte da sua branch principal como ela está no remoto, então faça antes o push do que a sessão precisa enxergar.

Isso mantém os arquivos separados. Não diz em que pé está o projeto depois de um dia com quatro sessões. Para isso, mantenha no repositório um arquivo curto que só uma sessão edita. As duas metades estão a seguir.

## Escolha a forma que combina com o trabalho

Estas são as principais. A [comparação do próprio Claude Code](https://code.claude.com/docs/en/agents) traz mais duas, projetos e fluxos de trabalho dinâmicos, para tarefas maiores.

- **Subagentes** trabalham dentro de uma sessão e devolvem um resumo. Use-os quando só o resultado importa.
- **Agent view** (visão de agentes), aberta com `claude agents`, é uma única tela para iniciar e acompanhar sessões em segundo plano. Por padrão, cada uma passa para o próprio worktree antes de editar. É uma prévia de pesquisa.
- **Equipes de agentes** têm uma sessão líder que distribui tarefas para as outras. São experimentais, vêm desativadas e não colocam cada membro no próprio worktree.
- **Sessões que você mesmo roda**, uma por terminal ou janela, cada uma em um worktree. Quem coordena é você.

Todas usam mais tokens que uma sessão só. Isso compensa em tarefas independentes, e raramente em uma única tarefa emaranhada.

## Divida o trabalho para que as sessões não esperem umas pelas outras

Uma tarefa merece uma sessão própria quando você consegue dizer estas três coisas sobre ela:

- Como é o resultado pronto, de um jeito que possa ser verificado: um teste que passa, uma página que carrega.
- Quais pastas ela pode mudar.
- No que ela não deve mexer, ou sobre o que deve perguntar antes.

Se duas tarefas precisam do mesmo arquivo, elas são uma tarefa só, ou uma vem depois da outra. Se uma sessão precisa saber o que outra descobriu, dê a isso um lugar para ser escrito.

## Escreva em que pé está o projeto, em um único arquivo

Uma sessão nova não sabe o que as outras aprenderam. Você pode reabrir uma conversa antiga, mas ninguém lê quatro delas para descobrir o que falta. Cole isto em `docs/STATE.md`, faça o commit e mantenha curto:

```text
## Now
Objetivo: <o que estamos fazendo esta semana>
Responsável: <a única sessão que edita este arquivo>

## Open work
| ID | O quê | Branch | Próximo passo |
|---|---|---|---|

## Waiting for me
| ID | Pergunta | O que você faria |
|---|---|---|

## Decided
| O quê | Quando | Por quê |
|---|---|---|
```

Três regras o mantêm útil:

1. **Só uma sessão escreve nele.** As outras colocam o que precisa mudar na anotação que deixam ao terminar. Com duas sessões escrevendo, você tem duas versões, e nenhuma está certa.
2. **Só o que é verdade agora.** O que foi feito é apagado. O git e as anotações guardam o histórico.
3. **Não escreva o que o git sabe.** "Ainda sem merge" pode ser falso uma hora depois. Pergunte ao git.

Depois comece cada sessão com: "Leia docs/STATE.md e a última anotação da sua branch antes de começar." Cada worktree tem a própria cópia do arquivo, tão antiga quanto a branch dele, então a versão que vale é a da main.

O ponto fraco é a regra 2. Um arquivo assim envelhece sem que ninguém perceba: uma linha cuja branch teve merge na semana passada, uma pergunta que você já respondeu. Um agente lê e acredita. Confira-o toda vez que você o abrir.

## Junte as perguntas

Com várias sessões, todas acabam esperando por você. Diga a cada uma para não parar na primeira dúvida: seguir o caminho que dá para desfazer, anotar a pergunta com uma recomendação e continuar. Depois responda a todas juntas, em vez de ficar pulando entre janelas.

## Antes do merge

Faça o merge de uma branch por vez e rode os testes depois de cada um. Duas branches podem passar sozinhas e falhar juntas sem um único conflito: uma renomeia uma função, e a outra adiciona uma nova chamada ao nome antigo.

Se você quer que a próxima sessão comece bem, faça cada uma terminar com um [handoff](https://compota334.github.io/relevio/pt-br/articles/claude-code-handoff-template/) (a anotação de passagem de bastão) antes de fechá-la.

## Se você prefere não fazer isso à mão

Criei o [relevio](https://compota334.github.io/relevio/pt-br/), um plugin gratuito para o Claude Code, porque meus próprios arquivos de estado viviam ficando desatualizados. Quando você fecha uma sessão, o agente escreve um handoff e faz commit dele no repositório. O modo equipe acrescenta um `docs/STATE.md` como o de cima. Quando uma sessão abre com `/relevio:kickoff`, o relevio diz o que ficou desatualizado nele: uma branch que já teve merge, uma data que passou, um handoff que a sessão responsável ainda não incorporou. Ele não percebe que duas decisões se contradizem, e não inicia nem comanda agentes: para isso, use qualquer uma das opções acima.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

Depois abra uma sessão nova e diga "ative o modo equipe". Se você já criou o `docs/STATE.md` acima, renomeie-o antes, por exemplo para `docs/STATE-old.md`, e peça ao agente que copie as linhas dele para o novo: o relevio não mexe em um arquivo que não foi escrito por ele.
