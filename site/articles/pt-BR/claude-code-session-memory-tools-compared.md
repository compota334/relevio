<!-- Translated from site/articles/claude-code-session-memory-tools-compared.md e57fb7d211f4. If they differ, the English one is right. -->
---
title: "Memória entre sessões no Claude Code: 8 ferramentas comparadas"
published: false
description: "O Claude Code esquece tudo entre uma sessão e outra. Oito ferramentas que resolvem isso, da memória automática aos plugins de handoff, e qual escolher."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/pt-br/articles/claude-code-session-memory-tools-compared/
---

Toda sessão nova do Claude Code começa com a janela de contexto vazia. As ferramentas que resolvem isso são de dois tipos. As ferramentas de memória registram o que acontece enquanto você trabalha e carregam isso de volta sozinhas: a memória automática nativa do Claude Code, o claude-mem e o claude-remember. As ferramentas de handoff (passagem de bastão) fazem o agente escrever uma anotação no fim de uma sessão, e a próxima parte dessa anotação: claude-handoff, cc-handoff, auto-handoff, handover e relevio.

Se você quer que ele simplesmente se lembre, sem esforço da sua parte, escolha uma ferramenta de memória. Se prefere ter, a cada virada de sessão, uma anotação legível que você pode conferir e corrigir, escolha uma ferramenta de handoff.

A versão curta, por situação:

- Nenhuma configuração, e você precisa principalmente que preferências e regras do projeto sejam lembradas: CLAUDE.md mais memória automática, que já vêm no Claude Code.
- Captura automática com busca, e você também usa Codex, Cursor ou OpenCode: claude-mem.
- Resumos diários automáticos guardados dentro da pasta do projeto: claude-remember.
- Um comando `/handoff` que também abre a próxima sessão para você: claude-handoff.
- Handoffs guardados fora do repositório e carregados só quando você pede: cc-handoff.
- Você costuma sair no meio da sessão: o auto-handoff escreve um depois de 50 minutos de inatividade.
- Um único documento contínuo de aprendizados e becos sem saída: handover.
- Um handoff por sessão, com commit no git, com uma raia por branch para a equipe, e com a compactação e a exclusão aos 30 dias desativadas: relevio.

As oito lado a lado:

| Ferramenta | Quem escreve as anotações, e quando | Onde ficam guardadas |
|---|---|---|
| **CLAUDE.md e memória automática** | Você escreve o primeiro; o Claude escreve a segunda enquanto você trabalha | No repositório e em `~/.claude/projects/<project>/memory/` |
| **claude-mem** | Um segundo agente, enquanto você trabalha | Um banco de dados, `~/.claude-mem/claude-mem.db` |
| **claude-remember** | O Haiku, como resumos diários | `.remember/` no projeto |
| **claude-handoff** | O agente, quando você digita `/handoff` | `~/.claude/projects/<encoded-cwd>/memory/` |
| **cc-handoff** | O agente, quando você digita `/handoff` | `~/.claude/handoffs/<project>/` |
| **auto-handoff** | O agente, depois de 50 minutos de inatividade | `docs/handoffs/`, sem commit |
| **handover** | O agente, quando você digita `/handover` | Um arquivo, `.claude/handover.md` |
| **relevio** | O agente, quando a sessão termina | `docs/handoff/`, com commit no git |

Transparência: fui eu que criei o relevio. Para que a comparação seja justa, cada descrição abaixo vem do README ou da documentação da própria ferramenta, lidos em 3 de dezembro de 2026 (a do relevio foi atualizada em 30 de dezembro). As contagens de estrelas vêm da API do GitHub, em dezembro de 2026.

## Nativo: CLAUDE.md e memória automática

O Claude Code tem dois mecanismos próprios ([documentação](https://code.claude.com/docs/en/memory)). O CLAUDE.md guarda instruções que você escreve: `~/.claude/CLAUDE.md` para todos os seus projetos, `./CLAUDE.md` para um projeto, compartilhado pelo git. Ele é carregado em toda sessão.

A memória automática guarda anotações que o próprio Claude escreve a partir das suas correções e preferências. Ela fica em `~/.claude/projects/<project>/memory/`, permanece na sua máquina e é compartilhada por todos os worktrees de um repositório. No início da sessão, são carregadas as primeiras 200 linhas ou 25KB do `MEMORY.md`. Ela vem ativada por padrão em sessões locais; `/memory` a liga e desliga, ou defina `autoMemoryEnabled: false`.

Não há nada para instalar, e funciona junto com todas as ferramentas abaixo. Foi feita para fatos duradouros sobre você e o projeto, não para "onde eu parei ontem".

## claude-mem

O peso-pesado do grupo, com 121.580 estrelas. Ele "roda um segundo agente ao lado, que toma notas enquanto o principal trabalha" ([README](https://github.com/thedotmack/claude-mem)). Hooks entregam cada chamada de ferramenta a um worker local, um observador transforma essa atividade em observações, e o agente as consulta por ferramentas MCP e por uma skill mem-search. Uma sessão nova recebe um índice compacto das observações relevantes e busca os detalhes sob demanda. A injeção de memória começa na segunda sessão de um projeto.

O armazenamento é SQLite em `~/.claude-mem/claude-mem.db`, com o Chroma acrescentando busca semântica à busca por palavras-chave. A sincronização na nuvem é opcional e precisa ser ativada. A telemetria anônima de uso vem ativada por padrão e pode ser desativada, algo que vale saber antes de instalar.

Instale com `npx claude-mem install`, ou `/plugin marketplace add thedotmack/claude-mem` e depois `/plugin install claude-mem`. O observador pode rodar em um serviço hospedado (teste de 30 dias), com a sua própria chave do OpenRouter ou do Gemini, ou no seu plano da Anthropic. Também funciona com Codex, Cursor, OpenCode e outros agentes. Apache-2.0.

## claude-remember

Salva as sessões automaticamente, comprime-as com o Haiku em resumos diários em camadas, e um hook SessionStart os carrega de volta sem você pedir ([README](https://github.com/Digital-Process-Tools/claude-remember)). Os arquivos ficam em `.remember/` dentro do projeto (ou em `~/.remember/<slug>/` no modo de armazenamento externo): `remember.md` é a anotação da última sessão, e depois vêm `now.md`, `today-*.md`, `recent.md` e `archive.md`.

Instale com `/plugin marketplace add Digital-Process-Tools/claude-marketplace` e depois `/plugin install remember@dpt-plugins`. Precisa de Python 3.9+, `jq` e uma CLI do Claude com acesso ao Haiku; o README estima menos de US$ 0,01 por sessão salva. A licença é uma "Community License" própria, gratuita para uso pessoal, educacional e interno em empresas, segundo o arquivo LICENSE, então leia-o se isso importa para você. 219 estrelas.

## claude-handoff (392fyc)

Uma skill `/handoff` que transforma a conversa em um "Starting Prompt" (prompt inicial) autossuficiente ([README](https://github.com/392fyc/claude-handoff)). Ela o salva em `~/.claude/projects/<encoded-cwd>/memory/session-handoff.md`, dentro da pasta da memória automática. Pode abrir uma nova aba de terminal rodando `claude`, e um hook SessionStart injeta o handoff nela. Só roda quando você digita `/handoff`.

Instale com `claude plugin marketplace add 392fyc/claude-handoff` e depois `claude plugin install claude-handoff@claude-handoff`. Python 3.8+, apenas a biblioteca padrão. MIT.

## cc-handoff (rhuss)

`/handoff` escreve um documento narrativo com cinco seções: Session Summary, Key Decisions, Unfinished Work, Context & Gotchas e Next Steps ([README](https://github.com/rhuss/cc-handoff)). Os handoffs vão para `~/.claude/handoffs/<project>/` com front matter YAML (projeto, data e hora, branch, resumo), então ficam fora do seu repositório. No início da sessão, um hook diz quantos estão pendentes, e você diz "load handoff" ou "load latest handoff". Os carregados vão para `consumed/`; os limites de retenção são configuráveis.

Instale clonando o repositório e rodando `make install`. Apache-2.0.

## auto-handoff (obie)

Este resolve um problema específico: você se afasta e a sessão esfria. Depois de 50 minutos de inatividade, enquanto o cache de prompt de uma hora ainda está quente, ele executa um comando de handoff ([README](https://github.com/obie/auto-handoff)). A skill incluída escreve `docs/handoffs/<timestamp>-<slug>.md` (objetivo, status, decisões, becos sem saída, arquivos, próximos passos, perguntas em aberto) e não faz commit de nada. O tempo de inatividade e o comando são configuráveis, então ele pode disparar o handoff de outra ferramenta.

Instale com `/plugin marketplace add obie/auto-handoff` e depois `/plugin install auto-handoff@auto-handoff`. Ele usa a API de plugins com function hooks, que o README chama de acesso antecipado. MIT, 106 estrelas.

## handover (marcj)

Em vez de um arquivo por sessão, o handover mantém um único documento vivo, `.claude/handover.md`, que acumula aprendizados, becos sem saída e um registro de gerações ([README](https://github.com/marcj/handover)). Você roda `/handover` perto de 80% do contexto; cada execução também faz um commit WIP. Se uma sessão fechou sem um, `/takeover` o recupera. Há uma linha de status opcional mostrando o uso do contexto. O próximo agente começa quando você manda ler `.claude/handover.md`, que inclui uma lista de verificação inicial.

Instale pedindo ao Claude que o instale a partir do repositório, ou copie os arquivos da skill para `.claude/skills/`. MIT, segundo o README.

## relevio

É meu, então leia este com isso em mente ([README](https://github.com/compota334/relevio)). Toda sessão termina com um handoff por escrito, um arquivo datado por sessão em `docs/handoff/`, com commit no git. O cabeçalho (data, branch, intervalo de commits, áreas tocadas, o comando `claude --resume`) é calculado a partir do git em vez de ser escrito pelo modelo, e um índice gerado, mantido fora dos seus commits, lista todos os handoffs de todas as branches.

Se você disser que sim, ele também muda dois padrões do Claude Code: define `cleanupPeriodDays` como 36500, para que as conversas não sejam apagadas depois de 30 dias, e desativa as três compactações automáticas. Informa ao agente o uso do contexto em tokens a cada 10%, mais ou menos, e a lista de passos para o encerramento chega em 80%. Um histórico opcional guarda em `~/.relevio/` uma cópia de cada conversa, criptografada com age.

Para começar, `/relevio:kickoff` lê o handoff mais recente da sua branch e continua a partir dele, e só pergunta qual branch continuar quando seu último trabalho ficou em outra. Em equipe, cada branch é uma raia própria ([equipes](https://github.com/compota334/relevio/blob/main/docs/teams.md)). Roda em Linux, macOS e Windows; precisa de um repositório git. Além do Claude Code, funciona no ZCode, e no Codex como experimento. MIT.

## Quando o relevio é a escolha errada

- Você quer buscar em sessões passadas. O relevio não tem busca semântica nem de texto completo; `/relevio:revisit` encontra sessões pelo índice de handoffs. O claude-mem tem busca por palavras-chave e semântica.
- Você quer uma memória que se escreva sozinha. O relevio escreve um handoff só quando uma sessão termina, quando você pede ou quando o aviso de 80% leva o agente a fazê-lo. A memória automática, o claude-mem e o claude-remember registram enquanto você trabalha.
- Você não está em um repositório git. Os handoffs do relevio vivem no git.
- Você quer que sessões longas continuem sozinhas. O relevio aconselha desativar a compactação, e então uma sessão que enche a janela para em vez de ser resumida ([por quê](https://compota334.github.io/relevio/pt-br/articles/claude-code-disable-auto-compact/)).
- Você usa Cursor, OpenCode ou outro agente além do Claude Code e do ZCode. O suporte do relevio ao Codex é experimental: foi testado dentro de um Codex real no Linux com um modelo simulado, ainda não no trabalho do dia a dia, e o histórico criptografado não guarda conversas do Codex. O claude-mem cobre Codex, Cursor, OpenCode e outros.

## Combinando ferramentas

Essas ferramentas não se excluem. O CLAUDE.md funciona com qualquer uma delas, e o auto-handoff pode disparar o comando de handoff de outro plugin. Seja qual for a sua escolha, confira se suas conversas antigas sobrevivem à limpeza padrão de 30 dias do Claude Code ([detalhes](https://compota334.github.io/relevio/pt-br/articles/claude-code-deletes-conversations/)).

Para experimentar o relevio:

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
