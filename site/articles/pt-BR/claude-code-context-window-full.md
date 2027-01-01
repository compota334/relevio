<!-- Translated from site/articles/claude-code-context-window-full.md d7802c929947. If they differ, the English one is right. -->
---
title: "Claude Code: limite de contexto atingido (Prompt is too long), como resolver"
published: false
description: "O Claude Code parou com Prompt is too long ou Context limit reached? Use /compact ou /clear. Veja por que o auto-compact às vezes falha e como evitar."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/pt-br/articles/claude-code-context-window-full/
---

Digite `/compact` e envie a mensagem de novo. Se isso também falhar, digite `/clear` e comece uma conversa nova (com `/resume` você pode trazer a antiga de volta depois).

A solução é só essa. Sua conversa, somada ao que você anexou, ficou maior que a janela de contexto do modelo, e por isso a requisição foi rejeitada. O resto desta página trata dos casos em que essa solução não funciona, de por que o auto-compact não salvou você e de como parar de bater nisso no meio de uma tarefa.

## Se o /compact não funcionar

O erro tem algumas variantes, e o texto diz em que situação você está:

- `Context limit reached · /compact or /clear to continue` é o caso normal. Compacte ou limpe.
- A mesma mensagem terminando em `auto-compact is off · /config to turn it on` significa que o auto-compact está desativado nas suas configurações. Compactar à mão continua funcionando.
- `Prompt is too long · automatic compaction failed: <some other error>` significa que a compactação rodou e esbarrou em outra coisa, como um modelo indisponível ou uma falha de autenticação. Segundo a [referência de erros](https://code.claude.com/docs/en/errors), o `/compact` vai continuar falhando nesse mesmo erro até você corrigi-lo, então corrija primeiro o erro citado.
- Uma mensagem dizendo que a conversa "cannot be compacted" (não pode ser compactada) significa que há só uma troca de mensagens, então não há nada anterior para resumir. Use `/clear` e envie de novo com menos texto colado, anexos menores ou menos ferramentas.
- `Input is too long for requested model` é a versão do Amazon Bedrock para a mesma coisa.

Se você interrompeu o Claude enquanto ele compactava, nada foi compactado. A conversa continua igual e ainda precisa disso.

## Por que o auto-compact não disparou

O auto-compact vem ativado por padrão e deveria resumir a conversa antes de você chegar a este ponto. Às vezes isso não acontece, e não é impressão sua. Há relatos públicos:

- [#66144](https://github.com/anthropics/claude-code/issues/66144) (aberta, v2.1.168): o contexto chega a 100%, não há auto-compact e a sessão trava até um `/compact` manual. Quem relatou diz que isso acontece há cerca de 12 versões e que instruções no `CLAUDE.md` não ajudaram.
- [#63015](https://github.com/anthropics/claude-code/issues/63015) (aberta, v2.1.153): a linha de status indicava 100% usado, enquanto a contagem de quem relatou, sobre 200K, dava cerca de 90%, e nenhuma compactação aconteceu. O `/compact` manual funcionou.
- [#46348](https://github.com/anthropics/claude-code/issues/46348) (fechada, v2.1.100): `Prompt is too long` repetido depois de um anexo grande. A teoria de quem relatou é que uma única colagem enorme ultrapassou o limiar de uma só vez.

Parte da confusão é que "100%" pode significar duas coisas diferentes. Em uma sessão local, o `used_percentage` da linha de status é medido em relação à janela de auto-compact quando o auto-compact está ativado, e em relação à janela de contexto inteira quando está desativado (antes da v2.1.336, era sempre a janela inteira). Então 100% pode querer dizer "no ponto de compactação", e não "no limite do modelo". Se duas ferramentas mostram números diferentes, verifique o que cada uma está medindo antes de decidir o que está quebrado.

O limiar em si é definido por modelo. A [página de configuração de modelos](https://code.claude.com/docs/en/model-config) diz que os modelos atuais com janela nativa de 1M compactam perto de 400K tokens, enquanto o Sonnet 4.6 e o Opus 4.6 sem contexto estendido (e qualquer modelo com `CLAUDE_CODE_DISABLE_1M_CONTEXT=1`) compactam na marca de 200K. Você pode mudar esse ponto com `/autocompact 500k`, com a configuração `autoCompactWindow`, com `claude --autocompact 500k` para uma única execução ou com `CLAUDE_CODE_AUTO_COMPACT_WINDOW`.

## Veja o que está consumindo a janela

Execute `/context`. Ele desenha seu uso atual como uma grade colorida, sugere o que cortar e, se você já passou do limite, diz em quanto, por exemplo `Context exceeds the 200k-token limit by 94k tokens`.

Se você quer o número sempre à vista, configure uma linha de status com `/statusline`. Ela recebe `context_window.used_percentage` e `context_window.remaining_percentage` a cada atualização ([documentação da linha de status](https://code.claude.com/docs/en/statusline)).

## Compactar sem perder a parte de que você precisa

Um `/compact` simples deixa o resumidor decidir o que importa. Dá para fazer melhor. Estas dicas vêm do [guia da janela de contexto](https://code.claude.com/docs/en/context-window):

1. Diga o que manter: `/compact focus on the auth bug fix`.
2. Resuma só uma parte da conversa: `/rewind`, escolha uma mensagem e depois **Summarize from here** ou **Summarize up to here**.
3. Libere espaço sem resumir nada: desative os servidores MCP que você não está usando com `/mcp disable <name>` e enxugue arquivos `CLAUDE.md` grandes demais (`/context` mostra quais pesam).

Saiba o que você perde. Depois da compactação, o Claude Code recarrega o `CLAUDE.md` da raiz do projeto e a memória automática e relê até cinco arquivos modificados recentemente. Todo o resto, incluindo o que você tentou, o que falhou e por quê, vira um resumo. Há também um relato de resultados antigos de ferramentas sendo apagados em sessões longas sem nenhum aviso de compactação ([#42542](https://github.com/anthropics/claude-code/issues/42542)).

## Pare de bater no limite no meio da tarefa

O chato é que isso nunca acontece em um bom momento. O modelo não enxerga o quanto o próprio contexto está cheio, então ele começa tranquilamente uma grande refatoração com 85% e fica sem espaço na metade.

O que funciona é você mesmo encerrar a sessão enquanto ainda há espaço. Perto de 80%, pare de começar coisas novas e termine o que está aberto. Depois peça ao agente que escreva no repositório um arquivo curto de handoff (a passagem de bastão): o que foi feito (com os hashes dos commits), o que falta e em que ordem, e por que algo ficou em aberto. Comece a próxima sessão fazendo o agente ler esse arquivo antes de mexer no código. Uma sessão nova com uma boa anotação costuma ser melhor que uma sessão compactada.

Se você também quer que as conversas antigas continuem podendo ser reabertas com todos os detalhes pelo `claude --resume`, [desative o auto-compact](https://compota334.github.io/relevio/pt-br/articles/claude-code-disable-auto-compact/) e [impeça o Claude Code de apagar as transcrições depois de 30 dias](https://compota334.github.io/relevio/pt-br/articles/claude-code-deletes-conversations/).

## Se você quer que façam isso por você

Cansei de fazer tudo isso à mão, então criei o [relevio](https://compota334.github.io/relevio/pt-br/), um plugin gratuito e de código aberto para o Claude Code. Ele informa ao agente o quanto a janela está cheia, em tokens usados e livres, na primeira chamada de ferramenta e depois a cada 10%, mais ou menos. Em 80%, entrega ao agente a lista de passos para encerrar com um handoff datado, avisa de novo em 85, 90 e 95%, e em 99% para o agente até você confirmar. Se você disser que sim, ele também desativa as três compactações automáticas do Claude Code e aumenta o `cleanupPeriodDays`, e pode devolver os valores que eles tinham antes. `/relevio:kickoff` abre a próxima sessão a partir do handoff mais recente.

O que ele não faz: aumentar a janela de contexto ou corrigir os bugs de auto-compact acima. Ele só garante que a sessão termine de propósito, e não de surpresa.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
