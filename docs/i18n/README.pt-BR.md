<!-- Translated from README.md fe6af19fdbbf. If they differ, the English one is right. -->
# <picture><source media="(prefers-color-scheme: dark)" srcset="../assets/logo-dark.svg"><img src="../assets/logo-light.svg" alt="relevio" height="52"></picture>

**Memória compartilhada para o Claude Code.** No fim de cada sessão, o agente escreve o que foi
feito, o que falta e por quê, no seu repositório. A próxima sessão parte dali: a sua, a de alguém da sua
equipe ou a de outro agente. O relevio também avisa quando duas branches mudam os mesmos arquivos,
e guarda todas as conversas, e pode fazer um backup criptografado que só você abre.

[English](../../README.md) · [Español](README.es.md) · Português · [简体中文](README.zh-Hans.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Українська](README.uk.md)

[![Tests](https://github.com/compota334/relevio/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/compota334/relevio/actions/workflows/test.yml) [![Latest release](https://img.shields.io/github/v/release/compota334/relevio)](https://github.com/compota334/relevio/releases/latest) [![License: MIT](https://img.shields.io/github/license/compota334/relevio)](../../LICENSE)

![Uma sessão real do Claude Code: o relevio se apresenta, /kickoff lê a nota da sessão anterior e corrige a primeira pendência, e o painel faz três perguntas que se respondem com uma tecla](../assets/demo.gif)

## Por quê

| Hoje | Com o relevio |
|---|---|
| Toda sessão começa sem saber onde a anterior parou, e você explica de novo | Ela lê a anotação que a última sessão deixou e diz a você em que pé as coisas estavam |
| Uma conversa longa é trocada por um resumo, e o que vocês combinaram se perde | Você diz sim uma vez, e nada é resumido automaticamente. Antes de a conversa encher, o agente escreve o que importa, e você abre uma nova que continua dali |
| O Claude Code apaga as conversas do terminal depois de 30 dias | Você diz sim uma vez, e essa exclusão é desativada. Se uma se perder mesmo assim, por um bug ou um disco quebrado, um backup criptografado pode trazê-la de volta |
| Duas pessoas, ou dois agentes, mudam os mesmos arquivos sem saber | Antes da primeira edição, o agente procura outras branches com commits nesses arquivos e avisa você |
| Você sai, e o agente para na primeira pergunta | Ele continua com o que consegue e guarda as perguntas para você, todas juntas |

## O que você ganha

- **Um handoff para cada sessão.** É a anotação (a passagem de bastão): o que foi feito, o que
  falta, o que você decidiu e o que não tentar de novo. Quem escreve é o agente que fez o trabalho,
  não um segundo modelo que o resume. Você pode ler e corrigir como qualquer arquivo. Diga "escreva
  o handoff" quando terminar, ou deixe o relevio pedir por ele perto de 80% do limite da conversa.
- **Todas as conversas, guardadas.** Você pode reabrir uma antiga semanas depois e perguntar a ela
  por que algo foi feito daquele jeito. `/relevio:revisit` a encontra por assunto.
- **Um backup criptografado das suas conversas** (opcional). Diga "configure a cópia
  criptografada". Ele começa pelas conversas que você já tem e adiciona cada nova quando a sessão
  dela termina. Tudo é criptografado no seu computador. Você escolhe se uma cópia vai também para o
  seu próprio Google Drive, Dropbox, Backblaze B2 ou S3 (por uma pasta sincronizada, ou com `rclone`, um programa gratuito),
  com até os nomes criptografados, e pode trazer tudo de volta em um computador novo. São duas chaves, uma frase secreta e uma chave de
  recuperação, e só você as tem: se você perder as duas, ninguém consegue abrir.
  [Como funciona](../archive.md).
- **Um só histórico para todas as pessoas do projeto.** Os handoffs viajam com o código, no git. Depois que o
  seu for enviado (push), alguém da equipe pode continuar de onde a sua sessão parou. Peça o quadro e você vê cada branch aberta que tem um handoff: quem, o quê e até onde chegou. O aviso sobre
  arquivos enxerga os commits deste computador e os que já foram enviados (push). Ele não enxerga
  trabalho sem commit, commits de alguém da equipe que não foram enviados, nem dois agentes na
  mesma branch. [Para várias pessoas](../teams.md).
- **Trabalho que continua quando você sai.** Diga "vou sair, continue por conta própria". O agente
  não ganha novas permissões, então uma que ele precise pedir ainda pode pará-lo.
- **Um agente que lidera outros agentes** (modo equipe). Mais um arquivo diz em que pé está o projeto
  inteiro: o que está aberto, quem lidera, o que foi decidido e o que depende de você. O relevio
  diz quais linhas estão desatualizadas. Aqui a equipe são os agentes, não as pessoas. [Duas formas de trabalhar](#duas-formas-de-trabalhar).
- **Um agente que sabe quanto espaço ainda tem.** Ele não consegue ver isso sozinho. O relevio
  informa, para que ele não comece algo grande sem espaço para terminar.

## Como é um handoff

Linhas reais deste projeto, resumidas e traduzidas:

> **Pendente, em ordem**
> 1. Um projeto sem remoto no GitHub: o primeiro `/kickoff` para e pergunta qual é a branch
>    principal. Isso muda uma decisão anterior, então pergunte antes de mexer.
>
> **Não tentar de novo, e por quê**
> - Uma URL dentro do motivo de uma falha: a mensagem é cortada em 150 caracteres, então ela
>   nunca chega inteira.

Você pode ler, corrigir e revisar o handoff em um pull request, como qualquer outro arquivo.

## O que é compartilhado e o que continua só seu

| | Onde fica | Quem pode ler | Criptografado |
|---|---|---|---|
| **Handoffs e estado do projeto** | No seu repositório: `docs/handoff/` e `docs/STATE.md` | Quem puder ler o repositório. **Em um repositório público, todo mundo** | Não |
| **Conversas completas** | No seu computador, onde o Claude Code as guarda | Você | Não |
| **Backup criptografado** (opcional) | No seu computador, e na sua própria nuvem se você quiser | Só quem tiver as suas chaves | Sim. No seu computador, uma lista de nomes e tamanhos de pastas não é |

O relevio não compartilha conversas entre pessoas: alguém da equipe recebe o handoff, que
pode citar o que você decidiu, e não a conversa. Ele não tem servidor nem conta, e não envia seu código nem suas conversas a ninguém. Por
padrão, ele acessa a internet só para fazer fetch dos seus próprios remotos, para ver se há uma versão nova e para
baixar o programa dele uma vez por versão. [Mais](faq.pt-BR.md#ele-envia-meu-código-ou-minhas-conversas-para-algum-lugar).

## Início rápido

**Você precisa de:** Linux, macOS ou Windows, e um projeto que seja um repositório git (`git init`
cria um). No Windows, [Git for Windows](https://git-scm.com/downloads/win). No Linux,
`curl`.

**O jeito fácil:** cole isto no Claude Code, e ele instala para você:

```text
Instale o plugin relevio para mim. Execute: claude plugin marketplace add compota334/relevio
Depois execute: claude plugin install relevio@relevio
Se esta pasta não for um repositório git, explique o que é isso e ofereça-se para transformá-la em um.
```

**Ou passo a passo:**

1. No Claude Code, digite:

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

## O que ele muda no seu computador

- **Dois hábitos do Claude Code, em todos os seus projetos, e só se você disser que sim.** Na
  primeira sessão ele pergunta: o Claude Code pode parar de apagar conversas antigas, e parar de
  trocar as longas por um resumo? Você pode aceitar só uma, e mudar de ideia depois. São quatro
  linhas em `~/.claude/settings.json`: [quais são](../reference.md#claude-codes-settings-only-if-you-say-yes).
  Se a sua empresa gerencia essas configurações, as da empresa prevalecem.
- **Sem resumos automáticos, uma conversa cheia para.** É por isso que o agente é orientado a
  escrever o handoff bem antes. Você ainda pode digitar `/compact` quando quiser.
- **Um programa de cerca de 7 MB**, baixado das releases deste repositório e usado só se a
  impressão digital (checksum) dele for a publicada.
- **Commits no seu repositório:** o agente faz commit de cada handoff e o envia (push) junto com o
  seu trabalho. No repositório de um cliente, ou se você quiser os handoffs só para você,
  não instale o plugin: use o
  [instalador por script com `--private`](../install.md#option-2-script-installer-one-repo-shared-with-your-team),
  que os deixa fora do git com algumas linhas no `.gitignore`. Nunca os dois no mesmo projeto.
- **Para tirar:** primeiro diga "desfaça as configurações do relevio" em uma sessão, e depois
  `claude plugin uninstall relevio@relevio`. Seus handoffs e seu backup ficam:
  [o que mais fica](../install.md#uninstall). O relevio é gratuito e de código aberto, sob a licença MIT.

## Como ele se compara

| | Para que serve | O que o relevio acrescenta |
|---|---|---|
| **CLAUDE.md e memória automática** | Regras, preferências e fatos duradouros sobre o projeto | Em que pé está o trabalho hoje. Use os dois |
| **`claude --resume`** | Reabrir uma conversa, no computador que a tem | Uma anotação da qual qualquer sessão ou pessoa da equipe pode partir. E a conversa continua lá para ser retomada |
| **claude-mem e outras ferramentas de memória** | Registrar tudo sozinhas e buscar nesses registros | Uma única anotação, escrita por quem fez o trabalho, que você pode conferir. Ele não tem busca em tudo |

[Oito ferramentas comparadas](https://compota334.github.io/relevio/pt-br/articles/claude-code-session-memory-tools-compared/), com quando escolher cada uma.

## Duas formas de trabalhar

| | Um agente por vez | Vários agentes (modo equipe) |
|---|---|---|
| **Para** | Você e uma sessão | Um agente que lidera outros, ou várias sessões ao mesmo tempo |
| **Como começa** | Já vem ativado | Diga "ative o modo equipe". Pergunte "o que é o relevio?" e ele diz se vale a pena para este projeto |
| **A próxima sessão sabe** | O que a anterior deixou | Em que pé está o projeto inteiro, quem lidera, o que está aberto e o que depende de você |
| **O que acrescenta** | Um handoff por sessão, em `docs/handoff/` | Mais um arquivo, `docs/STATE.md`, que o relevio confere para não ficar desatualizado |

A instalação é a mesma para os dois, e você pode mudar de ideia: apagar o `docs/STATE.md`
encerra o modo equipe. O relevio não inicia agentes nem dá ordens a eles. Isso fica com você, com
o Claude Code ou com a ferramenta que você já usa. O relevio não deixa que o que eles sabem se
perca. [Mais sobre o modo equipe](../reference.md#team-mode-a-project-led-by-one-agent).

## Onde funciona

| | Handoffs e modo equipe | Avisos de contexto | Continua trabalhando sem você, histórico criptografado |
|---|---|---|---|
| **Claude Code** | Sim | Sim | Sim |
| **ZCode** | Sim; o relevio não consegue saber se a sessão que lidera a equipe ainda está aberta | Sim, depois que você ativar os hooks dele; precisa de `python3` | Não |
| **Codex** (experimental, não no Windows) | Sim; o relevio não consegue saber se a sessão que lidera a equipe ainda está aberta | Sim | Não |

## Quando não é para você

- Suas sessões são curtas e sem relação entre si: não há nada para passar adiante.
- Você quer que uma mesma conversa continue sozinha quando enche: você pode deixar o resumo
  automático ligado, mas o relevio foi feito para começar uma sessão nova a partir do handoff.
- Você quer algo que inicie e comande uma frota de agentes: o relevio não faz isso.
- Você quer buscar em tudo o que já fez: uma ferramenta de memória como o claude-mem faz isso.

## Documentação

- [Instalar, atualizar, desinstalar](../install.md), e o que ele coloca no seu projeto
- [Como funciona, no dia a dia](../how-it-works.md)
- [Equipes: branches, quadro e quem mexeu em quê](../teams.md)
- [Referência: cada mensagem, configuração e limite](../reference.md)
- [O histórico criptografado](../archive.md)
- [Privacidade: o que ele lê, guarda e envia](../privacy.md)
- [Perguntas](faq.pt-BR.md)
- [Como a adaptação para o ZCode foi medida](../2026-08-26_zcode-investigation.md)

O relevio é desenvolvido com o relevio: os [handoffs](../handoff/) e o [estado](../STATE.md) dele
estão neste repositório, em espanhol.

## Guias

Respostas mais longas, com a solução manual primeiro e links para as fontes.

- [Como fazer backup criptografado das conversas do Claude Code](https://compota334.github.io/relevio/pt-br/articles/back-up-claude-code-conversations/)
- [Como rodar várias sessões do Claude Code em um projeto sem se perder](https://compota334.github.io/relevio/pt-br/articles/run-several-claude-code-sessions/)
- [Como impedir que agentes de IA em paralelo sobrescrevam o trabalho alheio](https://compota334.github.io/relevio/pt-br/articles/stop-parallel-ai-agents-overwriting-work/)
- [Como deixar o Claude Code trabalhando sozinho e achar tudo pronto, não travado](https://compota334.github.io/relevio/pt-br/articles/leave-claude-code-working-alone/)
- [O Claude Code apaga conversas após 30 dias: a correção de uma linha](https://compota334.github.io/relevio/pt-br/articles/claude-code-deletes-conversations/)
- [Como recuperar conversas apagadas do Claude Code](https://compota334.github.io/relevio/pt-br/articles/recover-deleted-claude-code-conversations/)
- [Como desativar o auto-compact no Claude Code (as três configurações)](https://compota334.github.io/relevio/pt-br/articles/claude-code-disable-auto-compact/)
- [Claude Code: limite de contexto atingido (Prompt is too long), como resolver](https://compota334.github.io/relevio/pt-br/articles/claude-code-context-window-full/)
- [Como continuar a sessão de ontem no Claude Code (e quando não fazer isso)](https://compota334.github.io/relevio/pt-br/articles/continue-claude-code-session-next-day/)
- [Modelo de handoff para Claude Code: o que escrever, com exemplos](https://compota334.github.io/relevio/pt-br/articles/claude-code-handoff-template/)
- [Memória entre sessões no Claude Code: 8 ferramentas comparadas](https://compota334.github.io/relevio/pt-br/articles/claude-code-session-memory-tools-compared/)

## Licença

[MIT](../../LICENSE)
