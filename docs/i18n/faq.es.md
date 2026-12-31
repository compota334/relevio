<!-- Translated from docs/faq.md 0878694caaf8. If they differ, the English one is right. -->
# Preguntas frecuentes sobre relevio

Parte de la documentación de [relevio](README.es.md). El sitio web usa esta página tal como está.

## Preguntas frecuentes

### ¿Por qué Claude Code borra mis conversaciones viejas?

Claude Code borra toda conversación más antigua que `cleanupPeriodDays`, que por defecto
son 30 días, sin avisar y en todos los proyectos de la máquina. Después de eso,
`claude --resume` ya no puede abrirla. Puedes subir ese valor tú mismo en
`~/.claude/settings.json` (por ejemplo `"cleanupPeriodDays": 36500`, 100
años); relevio lo hace por ti y te dice qué valor tenía antes. Un error de Claude Code
aún sin corregir puede seguir borrando algunas conversaciones, por eso relevio también
ofrece un [historial cifrado](../archive.md) que guarda una
copia de cada una.

### ¿Cómo hago una copia de respaldo de mis conversaciones de Claude Code?

Con relevio, di "configura la copia cifrada". Empieza con las que ya
tienes, y agrega cada nueva cuando termina su sesión. Se cifran en tu
computadora y se guardan en `~/.relevio/`. Si quieres, también va
una copia a tu propio Google Drive, Dropbox, Backblaze B2 o S3: a través de una carpeta que alguno de ellos
ya sincroniza, o con `rclone`, un programa gratuito. Escribes dos claves, una sola vez,
en tu propia terminal: una frase de contraseña para el día a día, y una clave de recuperación por si la olvidas. Si
pierdes las dos, nadie puede abrir la copia, ni siquiera relevio. Una conversación perdida vuelve
con un solo comando, y `claude --resume` la abre otra vez. Es opcional y está desactivada hasta que la pidas
([detalles](../archive.md)).

### ¿Cómo desactivo la compactación automática (auto-compact) en Claude Code?

Claude Code tiene tres compactaciones automáticas: `autoCompactEnabled` (cuando se llena
la ventana), `precomputeCompactionEnabled` e `idleCompaction` (una conversación larga que
queda inactiva cerca de una hora). Si pones las tres en `false` en tu configuración, se
desactivan; relevio lo hace por ti
([detalles](../reference.md#claude-codes-automatic-compaction-is-turned-off)).
Con la compactación desactivada, una conversación vieja conserva todo su detalle y se puede
reabrir semanas después. Si otro archivo de configuración la vuelve a activar (desde
Claude Code v2.1.334, en ese caso resume cerca de los 400K tokens en la mayoría de los modelos
de 1M), relevio dice qué archivo es y adelanta sus avisos para que lleguen antes del resumen
([detalles](../reference.md#when-something-turns-it-back-on)).

### ¿Qué pasa cuando se llena la ventana de contexto?

Con la compactación automática activada, Claude Code reemplaza la conversación por un
resumen, y se pierde el detalle fino del trabajo (qué se probó, qué falló, qué quedó a
medias). El agente no puede ver qué tan llena está su propia ventana, así que puede empezar
un cambio grande al 85% y quedarse sin espacio a la mitad. relevio le informa al agente cuántos
tokens lleva usados más o menos cada 10%, y al 80% le hace cerrar la sesión
con un handoff escrito mientras todavía hay espacio para hacerlo bien.

### ¿Cómo sigo mañana sin perder el contexto?

Termina la sesión con un handoff: un archivo con fecha en `docs/handoff/` que dice qué se
hizo (con los hashes de los commits), qué falta y por qué. La siguiente sesión se abre
con `/relevio:kickoff`, que lee ese handoff antes de tocar el código y sigue
desde ahí. La conversación anterior también se puede reabrir con
`claude --resume <session-id>`, y `/relevio:revisit <topic>` la encuentra por ti.

### ¿Puede alguien de mi equipo seguir desde donde se detuvo mi sesión?

Sí. Tu handoff es un archivo del repo, así que una vez que hiciste push, tu equipo lo tiene. Cuando
alguien abre una sesión en tu rama con `/relevio:kickoff`, su agente lo lee y sigue
desde ahí. Cada rama tiene sus propios handoffs, un tablero muestra quién tiene trabajo abierto y dónde, y
el agente te avisa cuando otra rama abierta cambia los archivos que está a punto de editar. Mira
[docs/teams.md](../teams.md).

### ¿Puedo compartir mis conversaciones con mi equipo?

No con relevio. Lo que el equipo comparte es el handoff: qué se hizo, qué falta, qué se
decidió y por qué. La conversación completa se queda en tu computadora, y también su copia
cifrada, salvo que la envíes a tu propia nube. Una conversación puede contener contraseñas y
datos privados que un agente leyó en el camino, así que relevio no la publica.

### ¿Funciona con ZCode o con modelos GLM?

Sí. relevio funciona como plugin en [ZCode](../install.md#zcode-zai-support), y reconoce los
modelos GLM conectados a Claude Code con el tamaño real de su ventana.

### ¿Envía mi código o mis conversaciones a algún lado?

No. relevio corre localmente en tu proyecto y no envía código ni conversaciones a
ningún lado. Tal como viene, abrir una sesión hace dos llamadas de red: un `git
fetch` de los remotos de tu propio proyecto, y la lectura en GitHub del número de
la última versión publicada de relevio, para avisarte cuando hay una actualización. La
primera sesión de cada versión también descarga el programa de relevio desde su release de
GitHub. El historial cifrado se queda en `~/.relevio/`, salvo que elijas guardar una copia
fuera de la máquina o actives los sellos de tiempo (que solo envían huellas, nunca el
contenido). relevio es gratis y de código abierto, bajo la licencia [MIT](../../LICENSE).
