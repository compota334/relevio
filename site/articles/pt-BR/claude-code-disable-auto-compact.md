<!-- Translated from site/articles/claude-code-disable-auto-compact.md ca74cc852bbd. If they differ, the English one is right. -->
---
title: "Como desativar o auto-compact no Claude Code (as três configurações)"
published: false
description: "O Claude Code compacta de três formas, não de uma só. As configurações que desativam as três, onde colocá-las e o que passa a falhar depois."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/pt-br/articles/claude-code-disable-auto-compact/
---

Coloque isto em `~/.claude/settings.json`, junto das chaves que já estiverem lá:

```json
{
  "autoCompactEnabled": false,
  "precomputeCompactionEnabled": false,
  "idleCompaction": false
}
```

Esse arquivo vale para todos os projetos da sua máquina. Se você quer isso só em um repositório, use o `.claude/settings.json` daquele projeto; se você fizer commit desse arquivo, todo mundo que clonar o repositório terá o mesmo comportamento.

Digitar `/compact` você mesmo continua funcionando. Essas chaves só impedem o Claude Code de fazer isso por conta própria.

## Por que três chaves, e não uma

A maioria das respostas que você vai encontrar menciona `autoCompactEnabled` e para por aí. Nas versões atuais, ela basta: com ela desativada, o Claude Code não faz nenhuma das três (verifiquei na v2.1.316). Eu desativo também as outras duas, para que continuem assim se alguém reativar a primeira. As três vêm ativadas por padrão:

- `autoCompactEnabled` resume a conversa quando a janela de contexto enche.
- `precomputeCompactionEnabled` escreve esse resumo em segundo plano, antes de ele ser necessário. Se você já viu "Compacted using a summary written while you were away", é essa.
- `idleCompaction` (desde a v2.1.290) compacta uma conversa longa que você deixou parada por cerca de uma hora, pouco antes de o cache de prompt dela expirar. Aparece como "Compacted while idle".

Se a sua versão do Claude Code é mais antiga e não conhece uma dessas chaves, adicione-a mesmo assim. Versões antigas ignoram chaves que não reconhecem, e já deixá-la configurada significa que uma atualização futura não vai voltar a compactar sem você perceber.

## Do que você abre mão

Com a compactação desativada, uma sessão que enche a janela de contexto para com um erro. Nada a resume para seguir em frente. A troca é essa: você mantém a conversa inteira e também perde a rede de segurança.

O problema é que o modelo não enxerga o quanto a própria janela está cheia. Você enxerga, na sua linha de status. Ele não, então começa tranquilamente uma grande refatoração com 85% e fica sem espaço no meio dela, deixando uma mudança pela metade como a última coisa da sessão.

Desativar essas chaves também não garante que uma sessão longa mantenha cada detalhe. Há relatos de resultados antigos de ferramentas sendo apagados em sessões longas por um mecanismo que essas configurações não controlam ([anthropics/claude-code#42542](https://github.com/anthropics/claude-code/issues/42542)).

## Encerre as sessões você mesmo

Portanto, o que substitui o auto-compact é parar antes do limite e deixar uma anotação para a próxima sessão:

1. Perto de 80% de ocupação, pare de começar trabalho novo e leve o que está aberto até um ponto que faça sentido.
2. Peça ao agente um handoff (a passagem de bastão por escrito): o que foi feito (com os hashes dos commits), o que está pendente e em que ordem, e por que algo ficou em aberto. Salve como um arquivo datado no repositório, para que ele viaje junto com o código.
3. Abra a próxima sessão fazendo o agente ler esse arquivo antes de mexer em qualquer código.

A conversa antiga continua inteira no disco, então você pode reabri-la com `claude --resume` e perguntar por que algo foi feito. Isso funciona até o Claude Code apagá-la: por padrão, ele remove conversas com mais de 30 dias, o que é controlado pelo `cleanupPeriodDays` ([como impedir isso](https://compota334.github.io/relevio/pt-br/articles/claude-code-deletes-conversations/)).

## Se você quer que configurem isso para você

Escrevi o [relevio](https://compota334.github.io/relevio/pt-br/), um plugin gratuito e de código aberto para o Claude Code, para que os passos acima sejam o padrão. Se você disser que sim, ele define as três chaves como `false` e aumenta o `cleanupPeriodDays`, e pode devolver os valores que tinham antes. Informa ao agente o uso do contexto em tokens a cada 10%, mais ou menos, e, em 80%, entrega a ele a lista de passos para encerrar com um handoff. `/relevio:handoff` escreve um e `/relevio:kickoff` começa a próxima sessão a partir do mais recente. Há também um histórico criptografado opcional que guarda uma cópia de cada conversa fora de `~/.claude`.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

Ele não aumenta a janela: se o agente insistir depois dos avisos, a sessão ainda termina em erro. O que muda é que parar cedo passa a ser a rotina, em vez de algo que você precisa lembrar.
