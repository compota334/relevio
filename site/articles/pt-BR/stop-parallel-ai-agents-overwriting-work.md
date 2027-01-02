<!-- Translated from site/articles/stop-parallel-ai-agents-overwriting-work.md 501160545590. If they differ, the English one is right. -->
---
title: "Como impedir que agentes de IA em paralelo sobrescrevam o trabalho alheio"
published: false
description: "Dois agentes, um arquivo, e um pode perder o trabalho. Pastas separadas, uma checagem antes da primeira edição e o que um merge limpo não mostra."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/pt-br/articles/stop-parallel-ai-agents-overwriting-work/
---

Coloque cada agente no próprio git worktree. Dois agentes na mesma pasta compartilham os mesmos arquivos no disco, então um pode sobrescrever o que o outro acabou de escrever:

```bash
git worktree add ../myapp-login -b login
git worktree add ../myapp-payments -b payments
```

Abra um agente em cada pasta. O Claude Code pode fazer isso por você com `claude --worktree login`, que dá à branch o nome `worktree-login` ([documentação](https://code.claude.com/docs/en/worktrees)), e outros agentes de código trabalham em qualquer pasta que você abrir.

Agora ninguém sobrescreve ninguém, mas a colisão ainda pode aparecer no merge, quando os dois terminarem. O resto desta página trata de encontrá-la antes disso.

## Veja quais arquivos duas branches mudaram

Isto lista os arquivos que as duas branches mudaram desde que se separaram da `main` (em bash ou zsh):

```bash
comm -12 \
  <(git diff --name-only main...login | sort) \
  <(git diff --name-only main...payments | sort)
```

Uma resposta vazia significa que nenhum arquivo foi mudado pelas duas. Rode isso antes de dar uma nova tarefa a um agente, e não só antes do merge. O comando lê apenas commits: peça a cada agente que faça commits com frequência, ou o trabalho dele fica invisível aqui.

## Pergunte ao git se haveria conflito, sem fazer merge

Com git 2.38 ou mais recente:

```bash
git merge-tree --write-tree --name-only login payments
```

Ele tenta o merge sem tocar nos seus arquivos nem nas branches. A primeira linha é sempre o id do resultado. Se houver conflitos, os arquivos são listados abaixo dele e o código de saída é 1. Se não houver, essa linha é tudo o que você recebe e o código de saída é 0. Ele também lê apenas commits.

## Sem conflito não quer dizer que funciona

O git compara linhas, não significado. Estes casos podem passar pelo merge sem problemas e quebrar:

- Um agente renomeia uma função. O outro adiciona uma nova chamada ao nome antigo, em outro arquivo.
- Os dois adicionam uma migração de banco de dados com o mesmo número, em arquivos com nomes diferentes.
- Um remove uma dependência que nada usava. O outro começa a usá-la em um arquivo novo.
- Um muda o que uma função retorna. O outro constrói em cima do comportamento antigo.

Portanto, faça o merge de uma branch por vez e rode os testes depois de cada um, no código já mesclado. Testes que passam em cada branch não provam que as duas funcionam juntas.

## Dê um território a cada agente

Muitas colisões podem ser evitadas na hora de distribuir o trabalho. Diga a cada agente, na primeira mensagem:

```text
Você trabalha na branch login. Você pode mudar src/auth/ e os testes dela.
Outro agente está trabalhando em src/payments/. Se precisar mudar algo fora das
suas pastas, pare e me diga o quê e por quê.
Faça commit depois de cada passo que funcionar.
```

Alguns arquivos atraem todo mundo: rotas, traduções, a configuração principal, a lista de pacotes. Entregue-os a um só agente, ou permita que sejam mudados só no final.

Nas equipes de agentes do Claude Code isso importa ainda mais, porque os membros não são colocados em worktrees separados. A [documentação](https://code.claude.com/docs/en/agent-teams) avisa que dois deles editando um mesmo arquivo leva a sobrescritas.

## Faça o agente verificar antes da primeira edição

Para não precisar se lembrar disso, coloque no `CLAUDE.md` ou no `AGENTS.md`:

```text
Antes da sua primeira edição, rode `git fetch` e liste as branches que ainda não
tiveram merge na main. Se alguma delas muda um arquivo que você vai editar, me
diga qual branch e qual arquivo antes de continuar.
```

É uma instrução e não uma trava, então um agente pode pulá-la. Ela enxerga só o que está em commits e, de outros computadores, só o que foi enviado (push).

## Se você quer que façam essa verificação por você

O [relevio](https://compota334.github.io/relevio/pt-br/), um plugin gratuito que eu desenvolvo para o Claude Code, dá ao agente um script para essa verificação e manda rodá-lo antes da primeira edição. Ele lista as branches abertas com commits que mudam os mesmos arquivos, e quem está nelas, se deixou um handoff (a anotação de passagem de bastão). Ele compara as mudanças e não os ids dos commits, então uma branch que teve merge com rebase normalmente não gera alarme falso. Uma que teve merge com squash ainda pode gerar. É também uma instrução, portanto não bloqueia nada, e não consegue ver trabalho que ninguém colocou em commit, nem dois agentes na mesma branch.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
