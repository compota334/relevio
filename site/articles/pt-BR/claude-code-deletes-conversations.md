<!-- Translated from site/articles/claude-code-deletes-conversations.md 86c17428e01e. If they differ, the English one is right. -->
---
title: "O Claude Code apaga conversas após 30 dias: a correção de uma linha"
published: false
description: "claude --resume não acha uma sessão antiga? O Claude Code apaga as transcrições após 30 dias por padrão. Veja como impedir e o que a correção não cobre."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/pt-br/articles/claude-code-deletes-conversations/
---

Se o `claude --resume` não lista mais uma conversa do mês passado, o Claude Code a apagou. Por padrão, ele remove toda transcrição com mais de 30 dias, o que é controlado pela configuração `cleanupPeriodDays`. Para impedir isso, adicione o seguinte a `~/.claude/settings.json` (crie o arquivo se ele não existir):

```json
{
  "cleanupPeriodDays": 36500
}
```

São 100 anos. Se o arquivo já tem outras chaves, deixe-as como estão e acrescente esta.

Alguns detalhes que costumam atrapalhar:

1. **A configuração precisa ficar nas suas configurações de usuário**, e não no `.claude/settings.json` de um projeto. A limpeza percorre todos os projetos da máquina, então um valor definido em um projeto deixa os outros desprotegidos.
2. **Use um número inteiro puro.** Nada de `"30"` entre aspas, nem fração. `0` é rejeitado como inválido.
3. **Se a sua empresa gerencia o Claude Code, o valor dela prevalece.** Um `cleanupPeriodDays` em `managed-settings.json` ou enviado pelo console de administração substitui o que você colocar no seu próprio arquivo.

Sessões iniciadas ou continuadas pela última vez no aplicativo de desktop do Claude são mantidas com qualquer idade desde o Claude Code v2.1.248. As que correm risco são as sessões do terminal e da IDE.

## Por que isso acontece

Cada conversa é um arquivo `.jsonl` em `~/.claude/projects/<project>/`. Uma etapa de limpeza apaga os que são mais antigos que `cleanupPeriodDays`. Ela não pergunta, não avisa, e não existe lixeira. Quando o arquivo some, o `--resume` não tem o que abrir.

Para uma pergunta de cinco minutos, isso não faz diferença. Para a sessão em que você e o agente passaram uma tarde descobrindo por que um módulo foi construído daquele jeito, significa que esse raciocínio expira em silêncio um mês depois.

Para ver o que você ainda tem:

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

Se nada é muito mais antigo que um mês, a limpeza vem fazendo o trabalho dela.

## Se a conversa já sumiu

Mudar a configuração não traz nada de volta. Sua única chance real é um backup de `~/.claude/projects` feito antes de o arquivo ser apagado (Time Machine, um snapshot de disco, uma pasta sincronizada). Escrevi à parte [como procurar um e restaurá-lo](https://compota334.github.io/relevio/pt-br/articles/recover-deleted-claude-code-conversations/).

## A configuração não é uma garantia

A correção interrompe a exclusão rotineira de 30 dias. Ela não cobre tudo: a [anthropics/claude-code#41458](https://github.com/anthropics/claude-code/issues/41458), ainda aberta, relata transcrições apagadas mesmo com o valor em 36500 ou mais, aparentemente em torno de atualizações e reinicializações.

Então, se uma conversa importa de verdade, guarde uma cópia em algum lugar fora de `~/.claude/projects`. A limpeza do Claude Code nunca olha para nenhum outro lugar.

## Uma armadilha relacionada: o auto-compact

Uma transcrição que você guardou só é útil se ainda tiver os detalhes. Quando uma conversa enche a janela de contexto, o auto-compact do Claude Code a troca por um resumo, e o que você tentou, o que falhou e por que escolheu um caminho desaparecem dela. Há três compactações automáticas (`autoCompactEnabled`, `precomputeCompactionEnabled` e `idleCompaction`), e colocar as três como `false` as desativa. [Mais sobre isso, e o que fazer no lugar](https://compota334.github.io/relevio/pt-br/articles/claude-code-disable-auto-compact/).

## Se você prefere não cuidar disso à mão

Eu vivia perdendo sessões assim, então criei o [relevio](https://compota334.github.io/relevio/pt-br/), um plugin gratuito e de código aberto para o Claude Code. Na primeira sessão, ele pergunta a você e, se você disser que sim, define `cleanupPeriodDays` como 36500 e desativa as três compactações. Ele pode devolver os valores antigos. Ele também faz o agente encerrar cada sessão com um handoff (uma anotação datada de passagem de bastão) no seu repositório, que a próxima sessão lê primeiro, e pode guardar fora de `~/.claude` uma cópia criptografada de cada conversa, que você pode restaurar para o `claude --resume` abri-la de novo.

O que ele não consegue fazer: passar por cima de um valor que a sua organização define nas configurações gerenciadas, ou recuperar uma conversa apagada antes de você configurar o histórico.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

De um jeito ou de outro, mude a configuração agora. Suas conversas mais antigas já estão com o prazo de 30 dias correndo.
