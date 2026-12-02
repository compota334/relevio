Session: 02-12-26 relevio difusion fase 1
Date: 2026-12-02
Dev: NICO
Branch: handoff-2026-12-02
Commits: none
Areas: none
Resume: claude --resume db209acf-0506-4fef-b920-69b87050649c
Topics: relevio, marketing, difusion, readme, gif, social-preview, tagline, tools-demo, pty, pyte, github-description, estrategia
Summary: Sesion de marketing: estrategia de difusion en 4 fases, y la fase 1 hecha y mergeada (README que abre con el problema, GIF de una sesion real, imagen para compartir subida, un solo pitch en README, plugin y repo, herramientas del GIF en tools/demo) en los PR #9 y #10

# relevio: difusion, fase 1 (README, GIF, imagen para compartir, un solo pitch)

## 0. Nota sobre la cabecera

`Commits: none` y `Areas: none` son correctos para ESTA rama
(`handoff-2026-12-02`, creada solo para este handoff). El trabajo de la
sesion vive en dos ramas ya mergeadas a main (`readme-pain-first`, PR #9, y
`one-tagline`, PR #10); sus commits estan en la seccion 3.

## 1. Contexto general

relevio (`compota334/relevio`, publico) tenia 0 estrellas al empezar. NICO
abrio la sesion diciendo que no seria de codigo sino de marketing: "quiero que
me ayudes a popularizar relevio... nadie la conoce". Contaba que responde en
X (Twitter) a gente que se queja de que Claude Code borra sus conversaciones.

Primero le di solo borradores de respuestas para X y me corrigio: "te
limitaste exactamente a lo que yo dije... quiero una estrategia integral...
como hacen otros developers? google? seo? reddit?". Le arme la estrategia de
la seccion 2 y aprobo arrancar por la fase 1 ("Si, fase 1").

## 2. La estrategia acordada (4 fases)

Patron de los repos que despegan: un repo que convence en 10 segundos, un pico
concentrado (HN, Reddit, alguien conocido) que da estrellas en 48 h y GitHub
Trending, y una cola larga (Google, listas, IAs que lo recomiendan).

- **Fase 1, preparar el repo** (HECHA salvo v0.25.2 y la pagina web):
  primera linea con el dolor, GIF, imagen para compartir, v0.25.2 como noticia,
  pagina con GitHub Pages.
- **Fase 2, que te encuentren solos**: articulos que respondan busquedas
  exactas (`claude code deletes conversations`, `cleanupPeriodDays`,
  `claude code disable auto compact`, `claude code context window full`) en
  dev.to / Hashnode / Medium y en la pagina propia; responder issues en
  `anthropics/claude-code` (una respuesta util por hilo, con el arreglo y "lo
  construi, por si sirve"); PRs a las listas "awesome-claude-code" y
  directorios de plugins; revisar que paso con el envio al directorio de
  plugins de Anthropic (julio 2026, ver handoff 2026-07-22).
- **Fase 3, el pico (una semana concentrada)**: Show HN (martes a jueves,
  temprano en EE. UU., quedarse respondiendo), Reddit (r/ClaudeAI,
  r/ClaudeCode, r/ChatGPTCoding, r/commandline, r/opensource, uno por dia,
  leer reglas, contar una historia y no un anuncio), hilo propio en X con el
  GIF, Discord de Claude. Product Hunt opcional.
- **Fase 4, sostener**: cada version es una noticia; el espanol como ventaja
  (casi no hay contenido de Claude Code en espanol); newsletters (Console.dev,
  TLDR) y YouTubers; medir con Insights -> Traffic.

Reglas que le di para responder en X: la solucion en el texto y el link al
final; decir "I built"; mirar si la queja es de Claude Code (relevio sirve) o
de la app claude.ai (no sirve); no prometer "nunca se borra nada" porque un
bug abierto de Claude Code todavia puede borrar algunas conversaciones (por
eso existe el archivo cifrado). Los tres borradores de respuesta (borrado a
los 30 dias, auto-compact, contexto lleno) estan en la conversacion.

## 3. Lo que se hizo (todo como compota334, cuenta confirmada antes de cada operacion remota)

### 3.1 PR #9, rama `readme-pain-first`, merge `862dd02`
- `25a4c78`: el README abre con "Claude Code deletes your conversations after
  30 days, and auto-compact throws away the detail of the ones it keeps.
  relevio turns both off, ..." (antes: "Session memory for AI coding agents").
  `docs/assets/social-preview.png` (1280x640) y su fuente HTML.
- `b94b295`: GIF de una sesion REAL de Claude Code abriendo con `/kickoff`,
  arriba de todo en el README.
- `a24d211` (/simplify): GIF de 2 MB a 1,4 MB (8 fps, 800 px, 48 colores),
  regla CSS sin uso fuera.
- /code-review y /security-review sin hallazgos. 711 tests verdes.

### 3.2 Imagen para compartir subida
GitHub no tiene API para el social preview. NICO la subio a mano en Settings
(yo no tenia sesion de GitHub en el navegador integrado y pregunto para que lo
abria; se le explico y eligio hacerlo el). Verificado: `og:image` del repo
apunta a `repository-images.githubusercontent.com/...` y la imagen bajada mide
1280x640.

### 3.3 PR #10, rama `one-tagline`, merge `3bc7d13`
- `b7781ba`: `plugin.json` y `marketplace.json` (plugins[0]) copian palabra por
  palabra el primer parrafo del README. Test nuevo en `tests/install.sh`
  (bloque "One pitch, written once"): los dos deben ser iguales al parrafo y
  medir <= 350 caracteres. Verificado que se pone rojo si se rompe.
- La **descripcion del repo en GitHub** se cambio al mismo texto con
  `gh repo edit` (no esta en git). Mide EXACTAMENTE 350, el maximo de GitHub:
  cualquier palabra mas en el primer parrafo del README rompe el test.
- `b2d2062`: `tools/demo/` (superficie nueva, no se instala en los proyectos
  de los usuarios porque install.sh copia solo scripts nombrados; el plugin si
  copia el repo entero):
  - `make-gif.sh`: graba (`record.py`), dibuja (`render.py`) y arma el GIF.
  - `make-social-preview.sh`: regenera el PNG desde el HTML.
- `a174f10` (/simplify): grabacion con permisos 600, pyte fijado a 0.8.2,
  limpiezas en render.py. El GIF sale identico byte a byte.
- 714 tests verdes.

## 4. Lecciones (las que costaron intentos)

1. **Grabar Claude Code sin tmux ni asciinema**: no hay tmux en esta maquina.
   `record.py` usa `pty.fork()` de Python, fija el tamano con `TIOCSWINSZ` y
   escribe asciicast v2. Detecta el fin de la respuesta por silencio de pantalla
   (el spinner escribe sin parar mientras trabaja, asi que 10 s sin salida
   significa que termino).
2. **Variables heredadas**: un `claude` lanzado desde dentro de otra sesion
   hereda `CLAUDE_CODE_CHILD_SESSION` y similares, apaga el guardado del
   transcript y lo dice en pantalla. `record.py` las borra (`PARENT_MARKERS`).
3. **Permisos**: en modo normal la sesion grabada pide permiso para cada Bash
   y no se puede aprobar por el usuario. NICO eligio `--permission-mode auto`.
   `record.py` aborta si ve un pedido de permiso.
4. **Idioma**: el agente grabado contesta en espanol (lee los handoffs). Se
   resolvio con `/kickoff reply in English` (los argumentos del comando).
5. **pyte descarta SGR 2 (texto atenuado)**: la sugerencia gris del prompt
   salia blanca y parecia texto escrito por el usuario. `DimScreen` lo guarda
   en el flag `italics`. Trampa en la que cai: al sacar el `2` de los
   atributos rompi los colores truecolor (`38;2;r;g;b`, donde ese 2 no es
   "faint"); hay que saltar los subparametros de 38/48.
6. **Emojis**: DejaVu Mono no tiene ✅ ❓ ⏵; se buscan en DejaVu Sans, Noto
   Symbols y Noto Color Emoji (este solo a tamano 109 y con
   `embedded_color=True`, despues se escala).
7. **chromium snap**: recorta el fondo del viewport en headless y no puede
   escribir en /tmp. Se renderiza a 1280x800 junto al HTML y ffmpeg recorta.
8. **Un revisor sospecho que "turns both off" solo valia en el canal plugin**:
   falso, `install.sh` (lineas ~256-273) tambien apaga la compactacion.

## 5. Estado operativo que git no captura

- **main** en `3bc7d13`. Release Latest: v0.25.1. PR #6, #7, #9 y #10 estan
  en main pero NO en ninguna release; los usuarios del plugin no ven la
  descripcion nueva hasta v0.25.2.
- **Descripcion del repo en GitHub**: ya es el parrafo nuevo.
- **Social preview**: subida.
- **Cuenta gh activa: AIDeepEconomics** (se desvia sola). Todo se hizo con el
  token de compota334 por comando, sin cambiar la cuenta global.
- **Ramas mergeadas que quedan** (no se borran sin el autor):
  `readme-pain-first`, `one-tagline`, mas las de antes.
- **Sesiones de Claude Code creadas por las grabaciones**: tres sesiones
  cortas de `/kickoff` en este proyecto (una en espanol, dos en ingles). Son
  ruido en la lista de sesiones; NICO decide si las borra.
- **Navegador integrado**: quedo abierto en el login de GitHub, sin usar.
- **Archivo `~/.relevio`**: sano, ~1433 conversaciones. Sin copia fuera de la
  PC y sellos apagados.

## 6. Pendiente, por prioridad

1. **Release v0.25.2** con PR #6, #7, #9 y #10. Mismo camino que v0.25.1
   (rama de version, los 10 archivos que llevan la version, PR, merge, tag,
   notas en ingles mostradas a NICO antes de publicar). Sirve tambien como
   "noticia" de la fase 3. Despues, actualizar relevio en este proyecto a mano
   (install.sh se niega dentro del propio repo).
2. **Pagina web con GitHub Pages**: superficie nueva, proponer a NICO antes.
3. **Fase 2 de difusion** (seccion 2): articulos, issues de Claude Code, listas
   awesome, estado del envio al directorio de Anthropic.
4. **Fase 3**: Show HN, Reddit, hilo en X, todo en una semana.
5. **Aviso raro del hook de contexto**: a mitad de sesion, al lanzar
   subagentes, `context-warn` dijo que el uso medido (213381) superaba la
   ventana asumida de 200000 y que pasaba a 1.000.000, y pidio sugerir
   `CLAUDE_CONTEXT_LIMIT=1000000` en `.claude/settings.local.json`. Pero sus
   reportes anteriores de esta misma sesion ya usaban 1.000.000. Hipotesis sin
   medir: algo en la deteccion de modelo o de ventana cambia cuando corren
   subagentes (otro modelo en el transcript, haiku). No se cambio la
   configuracion de NICO.
6. Siguen del handoff anterior (2026-11-28_relevio-v0251-readme-y-requisitos):
   terminal mas amigable (`scripts/relevio-ui.sh`), comando de chequeo
   (`relevio-check`, confirmar nombre), proyecto con una sola rama sin remoto
   (cambia una decision de NICO), Windows sin probar, llave `relevio-prueba`
   en B2 (la borra NICO), test intermitente de passphrase_prompts=2, y las
   propuestas viejas (merge-tree, md5/sha1 por fila, Drive nativo, equipos).

## 7. Cuadro completo

El repo ya convence en la primera pantalla: la frase de arriba nombra el
problema que la gente busca, un GIF de una sesion real muestra que hace, la
tarjeta al compartir el link es propia, y el pitch es el mismo en README,
listado del plugin y descripcion del repo (con un test que impide que se
separen). Las herramientas para rehacer el GIF y la imagen viven en
`tools/demo/`. Falta publicar v0.25.2 para que todo eso llegue a los usuarios
del plugin y empezar a traer gente: fase 2 (que Google y las listas lo
encuentren) y fase 3 (el pico concentrado).
