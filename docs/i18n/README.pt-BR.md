<!-- Translated from README.md ea6eb39abb20. If they differ, the English one is right. -->
# relevio

**A memória compartilhada da sua equipe de agentes.** O relevio dá às sessões do Claude Code um
só lugar para passar o trabalho adiante: o que está feito, o que falta, quem está em quê e o que
depende de você. Quem escreve, em Markdown e dentro do seu repositório, é o próprio
agente que fez o trabalho. Para uma sessão ou para muitas. Sem um segundo modelo, sem banco de
dados e sem nenhum serviço rodando em segundo plano.

[English](../../README.md) · [Español](README.es.md) · Português · [简体中文](README.zh-Hans.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Українська](README.uk.md)

![Uma sessão real do Claude Code que começa com /kickoff: ela lê o último handoff, confere a branch, a versão e o histórico de conversas, lista o que está pendente e pergunta por onde continuar](../assets/demo.gif)

## Por quê

Toda sessão começa do zero. Com um agente, você explica de novo o que a sessão de ontem já
sabia. Com vários, eles refazem o trabalho uns dos outros, mexem nos mesmos arquivos e deixam
perguntas para você em janelas que você já fechou.

O relevio faz cada sessão terminar com um **handoff** (a passagem de bastão): um arquivo curto
com o que foi feito, o que falta e por quê. A próxima sessão parte dele, não importa quem a abra.

## Como é um handoff

Um exemplo real deste projeto, resumido e traduzido:

> **Pendente, em ordem**
> 1. Um projeto sem remoto no GitHub: o primeiro `/kickoff` para e pergunta qual é a branch
>    principal. Isso muda uma decisão anterior, então pergunte antes de mexer.
>
> **Não tentar de novo, e por quê**
> - Uma URL dentro do motivo de uma falha: a mensagem é cortada em 150 caracteres, então ela
>   nunca chega inteira.

Você pode ler, corrigir e revisar o handoff em um pull request, como qualquer outro arquivo.

## Início rápido

**Você precisa de:** Linux, macOS ou Windows, e um projeto que seja um repositório git (`git init`
cria um). No Windows, [Git for Windows](https://git-scm.com/downloads/win). No Linux,
`curl`.

1. No Claude Code:

   ```
   /plugin marketplace add compota334/relevio
   /plugin install relevio@relevio
   ```

2. Abra uma **sessão nova** e diga oi. O relevio se apresenta no seu idioma: o que está ativo
   neste projeto e o que dizer para ativar o resto.
3. Trabalhe como sempre. Quando terminar, diga "escreva o handoff". Da próxima vez, abra uma
   sessão com `/relevio:kickoff` e ela continua dali.

Para a maioria dos projetos, é só isso. Se o seu não tem remoto, o agente pergunta uma única vez
qual é a branch principal. Para compartilhar o relevio com outras pessoas em um repositório, ou
para usá-lo no ZCode ou no Codex: [docs/install.md](../install.md).

## Duas formas de trabalhar

| | Um agente por vez | Modo equipe |
|---|---|---|
| **Para** | Você e uma sessão | Um agente que lidera outros, ou várias sessões ao mesmo tempo |
| **Como começa** | Já vem ativado | Diga "ative o modo equipe". Pergunte "o que é o relevio?" e ele diz se vale a pena para este projeto |
| **A próxima sessão sabe** | O que a anterior deixou | Em que pé está o projeto inteiro, quem lidera, o que está aberto e o que depende de você |
| **O que acrescenta** | Um handoff por sessão, em `docs/handoff/` | Mais um arquivo, `docs/STATE.md`, que o relevio confere para não ficar desatualizado |

A instalação é a mesma para os dois, e você pode mudar de ideia: apagar o `docs/STATE.md`
encerra o modo equipe. O relevio não inicia agentes nem dá ordens a eles. Isso fica com você, com
o Claude Code ou com a ferramenta que você já usa. O relevio não deixa que o que eles sabem se
perca. [Mais sobre o modo equipe](../reference.md#team-mode-a-project-led-by-one-agent).

## O que você ganha

- **Handoffs escritos por quem sabe.** Quando a conversa chega a 80% da capacidade, ou quando
  você pede, o mesmo agente que fez o trabalho registra tudo. Nenhum outro modelo faz o resumo.
- **Menos conflitos.** Antes da primeira edição, o agente confere se outra branch aberta tem
  commits que mudam os mesmos arquivos. Funciona melhor com uma branch por sessão. Um quadro
  mostra as branches que têm handoff: quem, o quê e até onde chegou.
- **Um agente que sabe quanto espaço ainda tem.** Ele não enxerga a própria janela de contexto.
  O relevio informa.
- **Trabalho que continua quando você sai.** Diga "vou sair, continue por conta própria": as
  perguntas para você ficam esperando, todas juntas (Claude Code).
- **Conversas que ficam.** O Claude Code apaga as sessões do terminal depois de 30 dias e troca
  as longas por um resumo. O relevio muda as duas configurações e avisa você. Um histórico
  criptografado das conversas é opcional.

## Onde funciona

| | Handoffs e modo equipe | Avisos de contexto | Continua trabalhando sem você, histórico criptografado |
|---|---|---|---|
| **Claude Code** | Sim | Sim | Sim |
| **ZCode** | Sim; o relevio não consegue saber se a sessão que lidera a equipe ainda está aberta | Sim, depois que você ativar os hooks dele; precisa de `python3` | Não |
| **Codex** (experimental, não no Windows) | Sim; o relevio não consegue saber se a sessão que lidera a equipe ainda está aberta | Sim | Não |

## Quando não é para você

- Suas sessões são curtas e sem relação entre si: não há nada para passar adiante.
- Você quer que uma mesma conversa continue sozinha quando enche: o relevio desativa o resumo
  automático de propósito e começa uma sessão nova a partir do handoff.
- Você quer algo que inicie e comande uma frota de agentes: o relevio não faz isso.
- Você quer buscar em tudo o que já fez: uma ferramenta de memória como o claude-mem faz isso.

## Seus dados

O relevio não tem servidor e não envia seu código nem suas conversas a ninguém. Os handoffs são
arquivos do seu repositório: o agente faz commit e push para o seu próprio remoto, então **em um
repositório público eles são públicos**. O relevio acessa a internet para fazer fetch dos seus
remotos, para ver se há uma versão nova e para baixar o programa dele uma vez por versão,
conferido com um checksum publicado. O histórico opcional também pode guardar uma cópia
criptografada onde você escolher. [Mais](faq.pt-BR.md#ele-envia-meu-código-ou-minhas-conversas-para-algum-lugar).

## Documentação

- [Instalar, atualizar, desinstalar](../install.md), e o que ele coloca no seu projeto
- [Como funciona, no dia a dia](../how-it-works.md)
- [Equipes: branches, quadro e quem mexeu em quê](../teams.md)
- [Referência: cada mensagem, configuração e limite](../reference.md)
- [O histórico criptografado](../archive.md)
- [Perguntas](faq.pt-BR.md)
- [Como a adaptação para o ZCode foi medida](../2026-08-26_zcode-investigation.md)

O relevio é desenvolvido com o relevio: os [handoffs](../handoff/) e o [estado](../STATE.md) dele
estão neste repositório, em espanhol.

## Guias

Respostas mais longas, com a solução manual primeiro e links para as fontes. Estão em inglês:

- [How to run several Claude Code sessions on one project without losing track](https://compota334.github.io/relevio/articles/run-several-claude-code-sessions/)
- [How to stop parallel AI agents from overwriting each other's work](https://compota334.github.io/relevio/articles/stop-parallel-ai-agents-overwriting-work/)
- [How to leave Claude Code working on its own and find it done, not stuck](https://compota334.github.io/relevio/articles/leave-claude-code-working-alone/)
- [Claude Code deletes conversations after 30 days: the one-line fix](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/)
- [How to recover deleted Claude Code conversations](https://compota334.github.io/relevio/articles/recover-deleted-claude-code-conversations/)
- [How to disable auto-compact in Claude Code (all three settings)](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/)
- [Claude Code context limit reached (Prompt is too long): how to fix it](https://compota334.github.io/relevio/articles/claude-code-context-window-full/)
- [How to continue yesterday's Claude Code session (and when you shouldn't)](https://compota334.github.io/relevio/articles/continue-claude-code-session-next-day/)
- [Claude Code handoff template: what to write, with good and bad examples](https://compota334.github.io/relevio/articles/claude-code-handoff-template/)
- [Claude Code memory between sessions: 8 tools compared](https://compota334.github.io/relevio/articles/claude-code-session-memory-tools-compared/)

## Licença

[MIT](../../LICENSE)
