Session: 28-12-26 relevio programa en go, tres sistemas
Date: 2026-12-28
Dev: NICO
Branch: go-program
Commits: 0cf048b..8623ba3
Areas: .github, README.md, cmd, docs, go.mod, hooks, install.sh, internal, scripts, site, templates, tests, tools, uninstall.sh
Resume: claude --resume bc595ee0-25ac-4273-81fe-56fb98d72459
Topics: relevio, go, windows, macos, ci, kickoff, handoff, sesiones-a-medias, indice, release, v0.25.4, v0.26.0, seguridad, marketing, readme
Summary: v0.25.4 publicada (medidor y README), etapa 1 completa en main (apertura sin preguntas, sesiones a medias, primera pagina, indice fuera de git) y relevio portado a un programa en Go en la rama go-program, PR 24 en borrador, verde en Linux y Mac

## Where it stands

La v0.25.4 está publicada y toda la etapa 1 del blueprint está en `main`, sin publicar como versión. relevio entero (avisos y
handoffs) ya corre en un programa en Go, en la rama `go-program`, con el PR 24 en borrador. Linux y Mac pasan toda la batería en
GitHub. Windows pasa 617 casos y
fallan 20; por lectura casi todos parecen de la batería y no de relevio, sin comprobar.

## Pending, in order

1. **Windows en verde** (job `test (windows-2025)` del PR 24, 20 fallas; la lista y la hipótesis de cada grupo están en Detail). Hasta
   entonces no mergear: el README, `docs/reference.md`, la web y un artículo de esa rama ya dicen que funciona en Windows.
2. **Lo que falta de la compuerta del PR 24:** `/simplify` y `/code-review` (la de seguridad ya se hizo y su hallazgo está cerrado).
   Después completar el cuerpo del PR, que hoy dice "En preparación".
3. **Publicar la v0.26.0**, en este orden, porque los plugins se instalan desde `main` y el lanzador baja el programa del release:
   a. cambiar el número en `VERSION`, `install.sh`, los dos JSON de `.claude-plugin/`, la línea 2 de los tres avisos y sus copias en
      `templates/`, `scripts/relevio.sh` (línea 2 y `VERSION=`) e `internal/base/base.go`;
   b. `bash tools/release/build.sh <carpeta>` con Go 1.26.12, que reescribe `scripts/relevio-checksums.txt`; commit;
   c. crear el release `v0.26.0` sobre ese commit **con los seis archivos subidos**, y recién después mergear a `main`. Si se mergea
      antes, quien instale en el medio queda con relevio apagado (lo dice, pero queda apagado);
   d. instalar el plugin de verdad en una carpeta limpia y abrir una sesión: es lo único que prueba la descarga real.
4. **Marketing, después de publicar:** el artículo nuevo sale solo al mergear. Actualizar el comentario del issue 11455 de
   anthropics/claude-code contando lo que cambió (una vez, avisando que es el autor). Dejarle a NICO los textos para dev.to,
   awesome-claude-code y Hacker News. Cargar a mano la imagen social en Settings. Regrabar el GIF: muestra la apertura anterior, y
   grabarlo abre una sesión real que gasta (ver "Do not try again").
5. **Decisión chica de NICO:** sacar del README "What the methodology makes your agent do", que repite "How it works" y "The cycle".
6. **Resto del programa:** el archivo cifrado sigue en bash y no corre en Windows (el blueprint 10.9 lo quiere en Go con `age` y el
   llavero del sistema). Después, Codex.
7. Etapa 0, sin empezar: el caso de ZCode que no informa la ventana, y que el cierre funcione sin nadie mirando (hoy se frena si falta
   `relevio.dev`; el blueprint propone tomar el nombre de git, pero hay un test que fija "nunca se adivina").
8. Ramas remotas que ya no hacen falta, para que NICO decida borrarlas: `ci-probe` (solo pruebas mías), `opening-facts`,
   `unfinished-sessions`, `nico/heuristic-wright-9ce60a`.

## Decided by the user

Todo de NICO, entre el 27 y el 28 de diciembre.

- Qué hacer con el PR de la 0.25.4 con las pruebas en verde: "Mergear y publicar".
- "Si abrís con /kickoff sin escribir una tarea, ¿el agente espera o arranca solo?": "Espera".
- "¿El tablero del equipo aparece solo cuando otra rama abierta te afecta, o siempre?": "Solo si afecta".
- "¿Hasta dónde llevo las fases nuevas mientras no estás?": "Mergear también".
- "quieor que avances autonomamenet haste teenr el nuevo relevio, para windws mac y linux, con funciones mejoradas como el plan,, con
  marketing para que la gente lo enconutrntre". Habilita la etapa 3, que el blueprint tenía en espera.
- "¿Lo bajo del sitio oficial (go.dev, go1.26.12...)?": "Sí, bajalo".
- "¿Publico versiones nuevas de relevio mientras no estás, cuando las pruebas estén en verde en los tres sistemas?": "Sí,
  publicalas". Windows se anuncia solo si sus pruebas automáticas pasan.
- "Marketing: ¿hasta dónde llego sin vos?": "También afuera", es decir contestar reclamos públicos en GitHub con compota334 avisando
  que es el autor. Reddit sigue afuera.

## Do not try again, and why

- **Partir la batería en tandas paralelas.** Los casos 14 en adelante dependen del estado que dejan los anteriores. Para iterar
  rápido: copiar el prólogo (hasta `# --- Case 1:`) más los casos que hagan falta a un archivo temporal dentro de `tests/`.
- **`strings.Fields` sobre lo que imprime git.** También parte en U+00A0, que git permite en un nombre de rama. Una rama subida por
  otro pasaba por un commit u opción de git y podía pisar un archivo al abrir. Usar `base.Words`; una prueba lo exige.
- **`head` al final de una tubería con `pipefail`** en los scripts: con listas largas corta al que escribe y el script muere sin mensaje.
- **Volver a la caché de lectura de handoffs** (`handoffs.cache`): existió unas horas en bash. En Go no hace falta (1 s con 1.260
  handoffs) y una caché dañada escondía sesiones. El programa borra el archivo si lo encuentra.
- **Grabar el GIF o correr `claude` desde un script sin avisar:** usa la `ANTHROPIC_API_KEY` de `~/.bashrc` y cobra aparte del plan.
- **Pasarle rutas `/tmp/...` al programa en Windows** desde las pruebas: no significan nada fuera de Git Bash. El host manda `C:/...`.
- **Que la lectura de la fecha del autor o su correo valgan como prueba** de que una rama es de la persona: son texto libre.

## Not verified

- Nadie usó todavía la apertura nueva, la primera página ni el aviso de sesiones a medias en trabajo real; solo pruebas y un agente
  siguiendo los textos en repositorios de prueba.
- La descarga real del programa desde un release: probada solo contra archivos locales.
- El plugin instalado de verdad en Windows o en una Mac. En GitHub corre la batería, no Claude Code. En Windows sin Git Bash, Claude
  Code usa PowerShell y los avisos no arrancarían: por eso el README pide Git for Windows.
- ZCode con el programa nuevo.
- El archivo cifrado en Mac con el bash de Homebrew: el job lo instala, pero esos casos se saltean si falta `age`.

## Detail

### Qué se hizo, en orden

La cabecera cuenta solo los commits de `go-program`; lo anterior entró a `main` por tres PR.

| PR | Qué trae | Estado |
|---|---|---|
| 21 | Medidor corregido, README nuevo, v0.25.4 | Mergeado (`d294f7a`) y publicado, con la descripción del repositorio cambiada |
| 22 | `relevio-open.sh` y `/kickoff` corto; funciona sin escribir `/kickoff` | Mergeado (`3ca7b0f`) |
| 23 | Sesiones a medias, primera página del handoff, índice en `.git/relevio/` | Mergeado (`00187dd`) |
| 24 | Programa en Go, pruebas en tres sistemas, artículo de handoffs | Borrador, rama `go-program` |

En `go-program`: `0cf048b` base y lanzador; `2220d8e` pruebas en los tres sistemas, compilación repetible, artículo y arreglo del
archivo en Mac; `c1e1092` el porte; `de99ac2` rutas de Windows en la batería; `1bcafb8` agujero de seguridad y textos;
`8623ba3` detalle de rutas en una prueba.

### Cómo está armado el programa

- `cmd/relevio` reparte; `internal/hooks` son los tres avisos; `internal/handoff` son apertura, índice, rastreo, cabecera, áreas y
  migración; `internal/base` tiene lo común (git, texto seguro, versión).
- Los `.sh` de `hooks/` y `scripts/` son puertas de pocas líneas que pasan por `scripts/relevio.sh`. Ese lanzador busca el programa en
  `~/.cache/relevio/bin`, lo baja una vez por versión y lo corre solo si su SHA-256 está en `relevio-checksums.txt`. El medidor y el
  cierre nunca descargan: con mala red trabarían cada herramienta.
- `RELEVIO_BIN=<archivo>` usa otra compilación. La batería compila la suya si no se la dan (necesita Go en el PATH).
- `scripts/relevio-handoffs-lib.sh` queda solo porque el archivo cifrado, en bash, la usa.
- Medido: el medidor baja de 37 a 13 ms por herramienta; índice y rastreo con 1.260 handoffs y 60 ramas, de 30 s a 1. El agente que
  portó comparó lo viejo y lo nuevo en 340 repositorios al azar, sin diferencias.

### Las 20 fallas de Windows, por grupo (hipótesis, sin comprobar)

| Casos | Qué creo que es |
|---|---|
| 7 del archivo cifrado y su aviso | A propósito: ahí no corre. Saltearlos con `$WINDOWS` |
| 5 de enlaces simbólicos (marcas, ajustes, archivo) | `ln -s` de Git Bash copia el archivo; hace falta `MSYS=winsymlinks:nativestrict` |
| `open`: 2 de la rama abierta en otra carpeta | La prueba compara `RUNNER~1` con el nombre largo que imprime git |
| `half way`: conversación abierta | `$!` es un número de proceso de Git Bash; el de Windows está en `/proc/$!/winpid` |
| `index and trace`: git falso en el PATH | Un script sin `.exe` no reemplaza a `git.exe` para un programa nativo |
| `index`: nombre con caracteres de control | Git Bash los traduce a otros caracteres al crear el archivo |
| `retention`: 6.079 de 6.000 caracteres | La ruta de los scripts es más larga ahí. **Puede ser real:** achicar el mensaje de inicio |
| `format`: 2 que buscan texto en los comandos | No lo sé. Mirarlo primero |

### Lecciones que costaron

1. **Las pruebas en Mac nunca se habían corrido.** La primera vez fallaron 78 casos; casi todos eran de la batería (el bash 3.2 deja la
   barra en `"\}"`, `sed -i` y `wc` distintos, `/var` es un enlace). Uno era real: el archivo cifrado no funciona con el bash de fábrica.
2. **Que un agente use el producto encuentra lo que la lectura no:** ofrecía como pendiente algo ya terminado, frenaba por un archivo que
   no estorbaba y decía "es la primera sesión" cuando había handoffs en otra rama.
3. **Cada compuerta encontró algo real.** `/simplify` un "40%, todo bien" después del STOP del 99%; `/security-review`, tres veces, texto
   ajeno hablando en nombre de relevio o pisando archivos.
4. **La red de esta PC se corta** (VPN sobre el teléfono) y mata a los agentes largos. Se los retoma con `SendMessage` y conservan todo;
   conviene pedirles que guarden en disco temprano.
5. **El guardia de autor de git** bloquea commits en un clon cuyo `origin` es una carpeta: poner el remoto verdadero, no saltearlo.
6. Un caso mide "menos de un segundo" y falla con la PC cargada (1.080 ms con carga 22). Aislado, el inicio de sesión tarda 0,18 s.

### Estado operativo que git no captura

- Go 1.26.12 en `~/.local/share/go1.26.12` (huella verificada). Usar `PATH=~/.local/share/go1.26.12/bin:$PATH GOTOOLCHAIN=local`.
- La cuenta activa de `gh` es AIDeepEconomics. Todo se subió como compota334, con el alias `github-compota334` y
  `gh auth token --user compota334` por comando, sin cambiar la cuenta global.
- El checkout principal está en `main` `00187dd`, con su `.claude/` al día (0.25.4 más la etapa 1, en bash). `install.sh` no corre desde
  adentro del propio repo: llamarlo desde el worktree.
- `docs/handoff/INDEX.md` ya no existe en git; el índice se lee en `.git/relevio/INDEX.md`.
- Documentos locales, fuera de git, solo en `/home/no/VIBE/claude-baton/docs/blueprints/`: el blueprint maestro, el diseño de la apertura
  y el borrador de la 0.25.4.
- Sin servidores ni tareas programadas: el recordatorio de cada 15 minutos quedó apagado.
