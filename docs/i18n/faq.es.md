<!-- Translated from docs/faq.md 1031ef38da41. If they differ, the English one is right. -->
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
ofrece un [historial cifrado](../archive.md) que guarda una copia de cada una.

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
resumen, y se pierde el detalle fino del trabajo: qué se probó, qué falló, qué quedó a
medias. El agente no puede ver qué tan llena está su propia ventana, así que puede empezar
un cambio grande al 85% y quedarse sin espacio a la mitad. relevio le informa cuántos tokens lleva
usados más o menos cada 10%, y al 80% le hace cerrar la sesión con un handoff (el relevo escrito)
mientras todavía hay espacio para hacerlo bien.

### ¿Cómo sigo mañana sin perder el contexto?

Termina la sesión con un handoff: un archivo con fecha en `docs/handoff/` que dice qué se
hizo (con los hashes de los commits), qué falta y por qué. La siguiente sesión se abre
con `/kickoff`, que lee ese handoff antes de tocar el código y sigue desde ahí.
La conversación anterior también se puede reabrir con
`claude --resume <session-id>`, y `/revisit <topic>` la encuentra por ti.

### ¿Sirve para un equipo?

Sí. Cada rama es un carril con sus propios handoffs, un tablero muestra quién tiene
trabajo abierto y dónde, y el agente te avisa cuando otra rama abierta cambia los
archivos que está a punto de editar. Mira
[docs/teams.md](../teams.md).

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
fuera de la máquina o actives los sellos de tiempo (que solo envían sumas de verificación, nunca el
contenido). relevio es gratis y de código abierto, bajo la licencia [MIT](../../LICENSE).
