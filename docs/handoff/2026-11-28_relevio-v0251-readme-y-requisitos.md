Session: 28-11-26 relevio v0.25.1, README nuevo y requisitos
Date: 2026-11-28
Dev: NICO
Branch: handoff-2026-11-28
Commits: none
Areas: none
Resume: claude --resume 091be7d2-f4e7-4942-8848-3c751d7f2b67
Topics: relevio, release, v0.25.1, readme, docs, onboarding, jq, git-init, requisitos, check-links, terminal-ui, pendientes
Summary: v0.25.1 publicada, README reescrito con la referencia en docs/ (PR #6), avisos fuertes cuando falta jq o git y requisitos en el README (PR #7), todo mergeado; quedan como pendientes la terminal con colores, el comando de chequeo, la rama unica sin remoto, Windows y la v0.25.2

# relevio: v0.25.1, README nuevo y requisitos para un usuario nuevo

## 0. Nota sobre la cabecera

`Commits: none` y `Areas: none` son correctos para ESTA rama
(`handoff-2026-11-28`, creada solo para este handoff). El trabajo de este
tramo vive en ramas ya mergeadas a main; sus commits estan en la seccion 2,
rama por rama. Es la misma conversacion que los handoffs
`2026-11-28_relevio-v0250-pr-listo-tablero-y-avisos.md` y
`2026-11-28_relevio-v0250-publicada-tablero-y-avisos.md`; este es el tercer
tramo.

## 1. Contexto general

relevio es la metodologia de sesiones de este repo (`compota334/relevio`,
publico). Al empezar este tramo, main tenia v0.25.0 publicada y los PR #3
(tablero por contenido) y #4 (avisos de 85-99%) recien abiertos. NICO pidio,
en orden: mergear #3 y #4, publicar una version, limpiar (worktrees, relevio
instalado en este proyecto, llave de B2), y despues mirar el repo con ojos de
usuario nuevo: que entienda que es relevio y que el setup sea facil. Termino
pidiendo que todas las ideas que quedaron sin hacer pasen a este handoff.

## 2. Lo que se hizo, en orden (todo como compota334, cuenta confirmada cada vez)

### 2.1 PR #3 y #4 mergeados
- PR #3 (tablero por contenido): merge commit `529b6b3`.
- PR #4 (avisos de 85-99%): merge commit `9cc1514`.
- Bateria en main: 702 verde. Tablero real: "No active lanes".

### 2.2 v0.25.1 publicada
- Pregunta de NICO: "can we release it as v0.25.0?" (v0.25.0 ya estaba
  publicada). Respuesta: no mover un tag publicado (regla 35 de su
  CLAUDE.md). NICO: "ok. lets go with your recommended release number".
- Rama `release-0.25.1`: `82ac24c` (version en los 10 archivos que la
  llevan, los mismos que en `93468df`). PR #5, merge `76f39c4`.
- Tag anotado `v0.25.1` sobre `76f39c4` y release en GitHub, Latest, con
  notas en ingles aprobadas por NICO.

### 2.3 Limpieza
- Worktrees de PR #3 y #4: borrados con `git worktree remove` (limpios y
  mergeados). Las ramas quedan.
- relevio instalado en este proyecto (`.claude/`): pasado a v0.25.1 a mano.
  `install.sh` se niega a correr dentro del propio repo de relevio (guarda a
  proposito), asi que se copiaron los mismos archivos con los mismos
  permisos que usa el instalador. Respaldo de la version anterior:
  `/home/no/relevio-claude-backup-0250` (en el home, no en /tmp).
- Llave `relevio-prueba` en Backblaze: NO borrada. El navegador de la app
  choco con el chequeo antibots y el login; NICO dijo "Later".

### 2.4 README para alguien que llega de cero (rama `readme-first-screen`, PR #6)
- `2203efa`: primera pantalla nueva (que es, inicio rapido de 3 pasos, dos
  salidas reales: el aviso de contexto y el tablero, cinco lineas de que
  hace, nota sobre `docs/handoff/` de este repo).
- `1fdb16f`: la referencia larga pasa a `docs/teams.md`,
  `docs/reference.md` y `docs/archive.md`. Verificado que no se perdio
  ninguna linea del README anterior.
- `d2e4c89` (/simplify): `tests/check_links.py` (links de README y docs/*,
  que todo doc este enlazado, links al repo dentro de scripts/ y hooks/);
  los dos ejemplos del README fijados contra la salida real; un puntero por
  doc.
- `28e1d9d` (/code-review, 6 hallazgos): el mensaje de limite de Google
  medía 239 caracteres y se cortaba (el estado guarda 200, el aviso de
  inicio 150, y los filtros cambian ':' y '#' por '?'), ahora 138 y un test
  exige que todo motivo literal entre en 150; la primera pantalla prometia
  de mas (compactacion y retencion solo en Claude Code; un bug de Claude
  Code todavia borra); "The core idea" sin hogar, ahora en docs/reference.md.
- Topics de GitHub agregados: ai-agents, claude-code, context-window,
  developer-tools, handoff, session-memory, zcode.
- Merge `7e73f59`. 706 verde.

### 2.5 Requisitos y avisos para el usuario nuevo (rama `setup-requirements`, PR #7)
- Medido: sin `jq` los tres hooks fallaban escribiendo solo en su stderr; el
  agente no recibia nada y nadie se enteraba. Sin git, el inicio no decia
  nada y /kickoff fallaba con "not inside a git repository" sin decir que
  hacer.
- `6f0758e`: sin jq, session-start arma a mano un JSON valido que dice que
  relevio esta apagado y como instalar jq; context-warn se calla. El error de
  "no es un repo git" dice "run 'git init'".
- `5e6d944`: linea "You need" al principio del inicio rapido; age, rclone y
  python3 con su comando en docs/archive.md; mensajes con el comando de macOS.
- `5384bcc` (/simplify): el test sin jq usa solo bash y cat en el PATH.
- `aced7f2` (/code-review): kickoff decia "dos" tipos de falla del indice y
  sin git es un tercero; session-end con su propia guarda de jq.
- Merge `75535b4`. 711 verde. GitHub ya muestra la linea "You need".

## 3. Lecciones (las que costaron intentos)

1. **Un mensaje de error tiene dos limites ocultos**: el archivo de estado
   (200 caracteres) y el aviso de inicio (150), y los filtros `relevio_safe`
   y `safe_msg` cambian ':' '#' ',' '(' por '?'. Un URL dentro de un motivo
   de falla nunca llega entero. Ahora hay un test de largo; para el resto,
   escribir esos mensajes sin URL y con caracteres que pasen los dos filtros.
2. **Un archivo de docs/ no llega al proyecto del usuario**: install.sh no
   instala docs/. Un mensaje que diga "ver docs/x.md" apunta a la nada en el
   proyecto del usuario.
3. **Un heredoc mal cerrado** (`EOF` en vez de `PYEOF`) hizo que Python no
   aplicara nada; se verifico con `git status` antes de repetir.
4. **El presupuesto del inicio de sesion** (6000 caracteres, peor caso 5949)
   decide donde va un aviso nuevo: el de "no es repo git" no entraba ahi y
   se resolvio mejorando el error que ya ve /kickoff.

## 4. Estado operativo que git no captura

- **main** en `75535b4`. Release Latest: v0.25.1. PR #6 y #7 estan en main
  pero NO en ninguna release.
- **Checkout principal** en la rama `handoff-2026-11-28` (este handoff). La
  proxima sesion deberia trabajar desde main.
- **relevio instalado en este proyecto**: v0.25.1 copiado a mano; NO tiene
  todavia lo de PR #6 y #7 (el aviso sin jq). Respaldo de v0.25.0 en
  `/home/no/relevio-claude-backup-0250`.
- **Cuenta gh activa: AIDeepEconomics** (se desvia sola). Todo se hizo con el
  token de compota334 por comando.
- **Ramas mergeadas que quedan** (nunca se borran sin el autor):
  `session-archive`, `index-merged-by-content`, `context-warn-window-full`,
  `release-0.25.1`, `readme-first-screen`, `setup-requirements`, mas las
  viejas `retention`, `disable-all-compaction`, `claude/project-check-f091c8`.
- **Archivo real `~/.relevio`**: sano, 1401 conversaciones.

## 5. Pendiente, por prioridad (NICO: "me gustan todas tus ideas")

1. **Terminal mas amigable** (aprobada en idea; NICO vio una maqueta). Plan:
   - `scripts/relevio-ui.sh`, una sola caja de herramientas visual: encabezado
     con nombre y version, ✔ verde, ⚠ amarillo, ✖ rojo, recuadros. Hoy esas
     piezas (`ui_box`, `ui_title`, `ui_ok`, `ui_warn`, `ui_step`, `ui_dim`,
     colores `C_*`) viven solo dentro de `scripts/relevio-archive.sh`: se
     mueven ahi (regla 12) e install.sh la baja como los demas scripts.
   - install.sh agrupado: de 30 lineas a unas 10 (3 hooks, 3 comandos, 10
     scripts, configuracion, y un recuadro "Siguiente: abri una sesion nueva
     y escribi /kickoff").
   - `status` del archivo con color por estado.
   - el resto de los comandos del archivo con el estilo de `setup`.
   - Reglas: colores solo con terminal real (`-t 1` y `-t 2`), respetar
     `NO_COLOR`, `TERM=dumb` sin color, y fallback ASCII sin locale UTF-8
     (`[ok]`, `[!]`, `+--+`): ya hubo un bug de esquinas cortadas en LC_ALL=C.
     Lo que lee el agente (index, trace, header) queda en texto plano. Los
     textos siguen en ingles. Test nuevo con `tests/pty-drive.py` para ver los
     colores en una terminal simulada.
   - En fases de hasta 5 archivos.
2. **Comando de chequeo general** (`relevio-check`, un "doctor"): revisa
   jq, git, hooks registrados, version instalada contra la publicada, y las
   dependencias del archivo, y dice que falta y como arreglarlo. Es
   superficie nueva: NICO dijo que le gustan las ideas, pero confirmar el
   nombre y donde vive antes de crearlo (regla 11).
3. **Proyecto sin remoto en GitHub**: medido, el primer /kickoff se detiene y
   pide `git config relevio.main <rama>`. Es una decision cerrada desde
   v0.22.4 ("relevio nunca adivina la rama principal"). Idea propuesta: si el
   repo tiene UNA sola rama local, usarla (no hay nada que adivinar). Como
   cambia una decision de NICO, pedir su OK explicito con esa redaccion antes
   de tocar el codigo.
4. **Windows**: los hooks son bash; con WSL probablemente funciona, pero NO
   esta probado. No prometer nada en el README sin una prueba real.
5. **Release v0.25.2** con PR #6 y #7 (README nuevo, avisos sin jq y sin
   git, requisitos). Mismo camino que v0.25.1: rama de version (10 archivos),
   PR, merge, tag, notas en ingles mostradas a NICO antes de publicar.
   Despues, actualizar relevio en este proyecto (a mano, como en 2.3).
6. **Llave `relevio-prueba` en el panel de B2**: la borra NICO
   (https://secure.backblaze.com/app_keys.htm, Delete).
7. **Sin medir**: que con la compactacion apagada el proximo mensaje "falla
   por demasiado largo" al llenarse la ventana (lo dice el STOP del 99%).
8. **Test intermitente**: "archive: ... and that passphrase opens the archive
   afterwards (keys check)" dio una vez `passphrase_prompts=2`; probable doble
   conteo de `tests/pty-drive.py` cuando la pantalla se redibuja.
9. **Propuestas sin decidir** (de tramos anteriores): `git merge-tree
   --write-tree` para que un squash merge tambien salga del tablero (git >=
   2.38); md5 y sha1 por fila en la copia en vez de `remote_hash` por copia.
10. Siguen de antes: Drive nativo, equipos (invitar, sacar, compartir de a
    una conversacion), test del camino exitoso de `remote connect`, RFC 3161,
    la capa `~/.claude.json`, E5 (SessionEnd en la app de escritorio),
    off_notice para Devin, RAG, medir el negocio.

## 6. Cuadro completo

relevio esta en v0.25.1 y main ya tiene lo que sigue: un README que alguien
que llega de cero entiende en la primera pantalla (con la parte tecnica en
docs/ y tests que impiden que sus links y ejemplos se rompan), y avisos
claros cuando falta jq o el proyecto no es un repo git, en vez de fallar en
silencio. Lo proximo, con las ideas que NICO aprobo: que la terminal se vea
como la de herramientas modernas (colores, simbolos, recuadros) sin
ensuciar lo que lee el agente, un comando que revise todo de una vez, y
publicar v0.25.2.
