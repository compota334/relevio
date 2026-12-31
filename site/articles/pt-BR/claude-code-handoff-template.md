<!-- Translated from site/articles/claude-code-handoff-template.md 2b641b8c5ccd. If they differ, the English one is right. -->
---
title: "Modelo de handoff para Claude Code: o que escrever, com exemplos"
published: false
description: "Um modelo de handoff para copiar e colar no Claude Code, e a diferença entre uma nota da qual a próxima sessão parte e uma que ela precisa investigar."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/pt-br/articles/claude-code-handoff-template/
---

Cole isto no fim de uma sessão do Claude Code, enquanto ela ainda tem tudo carregado:

```text
Escreva um handoff para a próxima sessão em docs/handoff/YYYY-MM-DD_<topic>.md e
faça o commit dele. Use exatamente estes títulos. Onde não houver nada a dizer,
escreva "Nada".

## Where it stands
Duas ou três frases que alguém entenda sem nenhum contexto.

## Pending, in order
Numerado, o próximo passo primeiro, cada item com detalhe suficiente para começar.

## Decided by the user
O que eu decidi, citando as minhas palavras e a pergunta que elas responderam.

## Do not try again, and why
O que você descartou, e por que a correção óbvia não funciona.

## Not verified
O que você acredita, mas não conferiu.

## Detail
O que foi feito, com os hashes dos commits, e tudo o que o git não mostra.
```

Amanhã, abra uma sessão nova e comece com: "Leia o handoff mais recente em `docs/handoff/` e continue a partir do primeiro item pendente."

O método é só esse. O resto desta página explica por que esses títulos e não outros, com exemplos de handoffs reais de um projeto de código aberto (traduzidos e resumidos).

## Ruim e bom, lado a lado

**Trabalho pendente.** Ruim:

```text
- Corrigir o bug de retry
- Terminar a documentação
```

A próxima sessão precisa descobrir qual bug, onde, e o que significa "terminar". Bom:

```text
1. Um projeto sem remoto no GitHub: a primeira execução para e pergunta qual é a
   branch principal. Se houver só uma branch local, use-a. Isso muda uma decisão
   anterior, então pergunte antes de mexer.
```

Diz o que acontece, o que fazer e o único ponto que exige cuidado.

**Becos sem saída.** Ruim:

```text
As mensagens de erro deram trabalho.
```

Bom:

```text
Uma mensagem de erro tem dois limites escondidos, 200 caracteres no arquivo de
status e 150 no aviso de início. Uma URL dentro do motivo de uma falha nunca
chega inteira.
```

O primeiro é uma sensação. O segundo economiza uma tarde.

**Decisões.** Ruim:

```text
O índice não vai mais para o commit.
```

Uma sessão nova lê isso, vê um arquivo faltando e, prestativa, o coloca de volta. Bom:

```text
À pergunta "tiramos o índice do git?", a resposta foi "sim, pode tirar".
```

Citar a pergunta importa tanto quanto a resposta. Um "sim" sem pergunta pode ser esticado para cobrir quase qualquer coisa.

## O título que as pessoas deixam de fora

"Not verified" (não verificado) parece uma confissão. É o título que impede um palpite de virar um fato.

Uma sessão escreve "o build do Windows funciona". Ela queria dizer que o build terminou. A sessão seguinte lê "funciona" e diz a você que o Windows é suportado, e a que vem depois coloca isso no README. Ninguém mentiu em momento algum. Se a primeira anotação dissesse "compila para Windows; ninguém o executou lá", a corrente pararia ali.

## O que deixar de fora

- **O que o git já sabe.** Cite o commit. Uma lista de arquivos alterados envelhece, e o `git show` não.
- **O que pertence ao `CLAUDE.md`.** Comandos de build e convenções continuam valendo no mês que vem. Um handoff vale para amanhã.
- **A história da sessão.** A próxima precisa saber em que pé as coisas estão, não a ordem em que você chegou lá.

Se não der para ler a primeira página em um minuto, mova coisas para Detail. A próxima sessão só abre essa parte quando uma tarefa precisa dela.

## Confira a anotação antes de confiar nela

Um handoff é uma afirmação feita em um dado momento. O trabalho pode ter continuado depois: um commit posterior à anotação, um merge de alguém da equipe. Antes de começar o item 1, peça ao agente que compare:

```bash
git log --oneline "$(git log -1 --format=%H -- docs/handoff)"..HEAD
```

Esses são os commits mais novos que o último handoff. Se um deles já fez o item 1, você acabou de evitar fazer a mesma coisa duas vezes.

## Quem deve escrever

A sessão que fez o trabalho. Um segundo modelo lendo a transcrição consegue listar o que mudou, mas o motivo de uma abordagem ter sido abandonada costuma estar no raciocínio, e não em um arquivo. Além disso, custa tokens toda vez.

Escreva antes de a janela encher. Uma sessão em 95% tem espaço para algumas linhas apressadas. Em 80%, tem espaço para fazer direito ([o que acontece no limite](https://compota334.github.io/relevio/pt-br/articles/claude-code-context-window-full/)).

## Como fazer sem precisar lembrar

Você pode guardar o prompt acima em um slash command, e talvez isso baste. Escrevi o [relevio](https://compota334.github.io/relevio/pt-br/), um plugin gratuito e de código aberto para o Claude Code, porque eu vivia esquecendo de rodar o meu a tempo. Ele informa ao agente o quanto a janela está cheia, pede o handoff em 80%, imprime estes títulos com a data, a branch e os commits já preenchidos, e entrega a primeira página à próxima sessão, junto com os commits feitos desde então. Se uma sessão morre antes de escrever um, a próxima a identifica e dá a você o comando para reabri-la.

Ele escreve arquivos Markdown no seu repositório. Não há serviço para rodar nem segundo modelo para pagar. Os exemplos acima vêm dos [handoffs do próprio relevio](https://github.com/compota334/relevio/tree/main/docs/handoff), que são públicos (em espanhol).
