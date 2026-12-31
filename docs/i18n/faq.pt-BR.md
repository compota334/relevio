<!-- Translated from docs/faq.md 0878694caaf8. If they differ, the English one is right. -->
# Perguntas frequentes sobre o relevio

Parte da documentação do [relevio](README.pt-BR.md). O site usa esta página como ela está.

## Perguntas frequentes

### Por que o Claude Code apaga minhas conversas antigas?

O Claude Code apaga toda conversa mais antiga que `cleanupPeriodDays`, que por padrão são
30 dias, sem avisar e em todos os projetos da máquina. Depois disso,
`claude --resume` não consegue mais abri-la. Você mesmo pode aumentar esse valor em
`~/.claude/settings.json` (por exemplo `"cleanupPeriodDays": 36500`, 100
anos); o relevio faz isso por você e diz qual era o valor anterior. Um bug do Claude Code
ainda em aberto pode apagar algumas conversas mesmo assim, por isso o relevio também oferece
um [histórico criptografado](../archive.md) que guarda uma cópia de cada uma.

### Como faço backup das minhas conversas do Claude Code?

Com o relevio, diga "configure a cópia criptografada". Ele começa pelas que você já tem e
adiciona cada nova quando a sessão dela termina. Elas são criptografadas no seu
computador e guardadas em `~/.relevio/`. Se você quiser, uma
cópia vai também para o seu próprio Google Drive, Dropbox, Backblaze B2 ou S3: por uma pasta que um deles
já sincroniza, ou com `rclone`, um programa gratuito. Você digita duas
chaves, uma única vez, no seu próprio terminal: uma frase secreta para o dia a dia e uma chave de
recuperação para o caso de você esquecê-la. Se você perder as duas, ninguém consegue abrir o
backup, nem o próprio relevio. Uma conversa perdida volta com um comando, e `claude --resume` a
abre de novo. É opcional e fica desligado até você pedir
([detalhes](../archive.md)).

### Como desativo a compactação automática (auto-compact) no Claude Code?

O Claude Code tem três compactações automáticas: `autoCompactEnabled` (quando a janela
enche), `precomputeCompactionEnabled` e `idleCompaction` (uma conversa longa que fica
parada por cerca de uma hora). Colocar as três como `false` nas suas configurações
desativa todas; o relevio faz isso por você
([detalhes](../reference.md#claude-codes-automatic-compaction-is-turned-off)).
Com a compactação desativada, uma conversa antiga mantém todos os detalhes e pode ser
reaberta semanas depois. Se outro arquivo de configuração ativar a compactação de novo (desde
o Claude Code v2.1.334, nesse caso ele resume perto de 400K tokens na maioria dos modelos de
1M), o relevio diz qual é o arquivo e adianta os avisos para que cheguem antes do resumo
([detalhes](../reference.md#when-something-turns-it-back-on)).

### O que acontece quando a janela de contexto enche?

Com a compactação automática ativada, o Claude Code troca a conversa por um resumo, e os
detalhes finos do trabalho se perdem: o que foi tentado, o que falhou, o que ficou pela
metade. O agente não enxerga o quanto a própria janela está cheia, então pode começar uma
mudança grande com 85% e ficar sem espaço no meio. O relevio informa ao agente o uso em
tokens a cada 10%, mais ou menos, e em 80% faz com que ele encerre a sessão com um handoff
(a passagem de bastão por escrito) enquanto ainda há espaço para fazer isso bem.

### Como continuo amanhã sem perder o contexto?

Termine a sessão com um handoff: um arquivo com data em `docs/handoff/` com o que foi
feito (com os hashes dos commits), o que falta e por quê. A próxima sessão começa
com `/relevio:kickoff`, que lê esse handoff antes de mexer no código e continua a partir dele.
A conversa antiga também pode ser reaberta com
`claude --resume <session-id>`, e `/relevio:revisit <topic>` a encontra para você.

### Alguém da minha equipe pode continuar de onde minha sessão parou?

Sim. Seu handoff é um arquivo no repositório, então, depois que ele é enviado (push), a pessoa da
sua equipe o tem. Quando ela abre uma sessão na sua branch com `/relevio:kickoff`, o agente dela o
lê e continua dali. Cada branch tem seus próprios handoffs, um quadro mostra quem tem trabalho
aberto e onde, e o agente avisa quando outra branch aberta muda os arquivos que ele está prestes a
editar. Veja
[docs/teams.md](../teams.md).

### Posso compartilhar minhas conversas com minha equipe?

Não com o relevio. O que a equipe compartilha é o handoff: o que foi feito, o que falta, o que foi
decidido e por quê. A conversa completa fica no seu computador, e o backup criptografado dela
também, a menos que você o envie para a sua própria nuvem. Uma conversa pode conter senhas e
dados privados que um agente leu pelo caminho, por isso o relevio não a publica.

### Funciona com o ZCode ou com modelos GLM?

Sim. O relevio roda como plugin no [ZCode](../install.md#zcode-zai-support), e os modelos GLM
conectados ao Claude Code são reconhecidos com o tamanho real da janela deles.

### Ele envia meu código ou minhas conversas para algum lugar?

Não. O relevio roda localmente no seu projeto e não envia código nem conversas para
lugar nenhum. Por padrão, abrir uma sessão faz duas chamadas de rede: um `git
fetch` dos remotos do seu próprio projeto e a leitura, no GitHub, do número da versão
publicada do relevio, para avisar quando há uma atualização. A primeira sessão de cada
versão também baixa o programa do relevio da release dele no GitHub. O histórico
criptografado fica em `~/.relevio/`, a menos que você escolha guardar uma cópia fora da
máquina ou ative os carimbos de tempo (que enviam só checksums, nunca o
conteúdo). O relevio é gratuito e de código aberto, sob a licença [MIT](../../LICENSE).
