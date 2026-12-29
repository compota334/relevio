Session: 29-12-26 relevio v0290 lista llavero y codex
Date: 2026-12-29
Dev: NICO
Branch: archive-from-install
Commits: 72d9674..e184f54
Areas: .claude-plugin, .gitignore, README.md, VERSION, docs, go.mod, go.sum, hooks, install.sh, internal, scripts, templates, tests, tools
Resume: claude --resume c4d8a6b2-b9ae-4606-bf96-48ec5494bf61
Topics: relevio, v0.29.0, archivo-cifrado, llavero, codex, compactacion, rclone, difusion, demo, pruebas
Summary: v0.29.0 lista en su rama y sin publicar: archivo con las llaves en el llavero (apagado de fábrica), archivado y descarga más rápidos, Codex probado por dentro y agentes cerrados tras una compactación; los textos de difusión están al día y sin publicar

## Where it stands

La **v0.29.0 está terminada en `archive-from-install`** (`e184f54`), subida, sin PR, sin release y sin mergear. La batería local pasa (913 casos) y en
GitHub están en verde Linux, Windows y `program`; la Mac no llegó a correr: GitHub la canceló dos veces por falta de máquinas (corrida 52608432768). En `main` sigue la v0.28.0.
Los textos para dev.to, awesome-claude-code y Hacker News están al día y no se publicó ninguno.

## Pending, in order

1. **Mirar la Mac:** `gh run view 52608432768`, relanzada por tercera vez al cerrar. Sin ese verde no se publica. Si da `cancelled`, GitHub no tenía máquinas: `gh run rerun 52608432768 --failed`.
2. **NICO prueba la 0.29.0** (lista en Detail). Después: PR, release con sus seis archivos y recién entonces el merge. Publicar y mergear
   necesitan su OK.
3. **Preguntas para NICO:**
   a. ¿El archivo se arma solo desde la instalación (`RELEVIO_ARCHIVE_AUTO`)? Hoy está apagado. Recomendado: dejarlo así hasta que él lo use
      unos días. Si se prende para todos, resolver antes el punto 6.
   b. ¿Agregamos el aviso al escribir un mensaje (UserPromptSubmit)? Contestó "si" junto con otra cosa.
4. **Difusión:** `docs/blueprints/2026-12-28_textos-difusion-0.28.md` (local). dev.to se pega tal cual; en los otros dos escribe NICO. Hacker News
   espera la prueba en una PC con Windows real, que NICO dejó "para después".
5. **Regrabar el GIF.** El script está listo. Una sola vez, NICO abre `claude` en `tools/demo/shop-api`, contesta si confía en la carpeta y
   sale; después `bash tools/demo/make-gif.sh`. La carpeta ya existe solo si se corrió el script una vez.
6. **Computadora nueva con el armado automático prendido:** arma un archivo vacío y después `pull` se niega hasta mover esa carpeta. El mensaje lo
   explica, pero es un tropiezo.
7. **Proyecto sin remoto y con varias ramas:** la apertura propone la rama en la que uno está como principal, aunque exista `main`. Se vio al
   armar la demo. Cambia una decisión anterior: preguntar.
8. **Actualizar relevio en los proyectos de NICO** (entre la 0.20.1 y la 0.26.0, este incluido). Preguntar en cuáles.
9. **Cerrar la etapa 0:** una sesión larga con subagentes de varios modelos que llegue al 80%. Esta llegó al 50% con subagentes del mismo modelo
   y porcentajes sin saltos.
10. **Mejora medida a medias:** `backfill` reescribe el índice entero por cada conversación. Con miles va a limitar lo ganado.
11. **Heredado, para NICO:** sacar del README "What the methodology makes your agent do"; borrar ramas ya mergeadas y sus worktrees; unificar
    `closedBy` y `namesSession`, cuyas reglas difieren.

## Decided by the user

Todo de NICO.

- 28 de diciembre: mergear el PR 34 "con compota334". Hecho (`388b748`).
- 28 de diciembre: "No publiques nada sin mi OK", sobre los textos de difusión.
- "¿Probamos relevio en una PC con Windows real antes de Hacker News?": "Lo dejo para después".
- 29 de diciembre: dejó la sesión trabajando sola, con commits y push de la rama autorizados. No habló de mergear ni de publicar, y no se hizo.
- Sin contestar, y se usó el valor anunciado: el armado automático del archivo, apagado.

## Do not try again, and why

- **Contestar por NICO si Claude Code puede confiar en una carpeta.** Es un permiso suyo. Por eso el GIF no se regrabó; tampoco sirve grabar en
  una subcarpeta de este repo, porque es otro repositorio de git y vuelve a preguntar.
- **Escribirle a NICO el texto de Hacker News o la descripción de awesome-claude-code.** Los dos sitios piden que lo escriba una persona.
- **Sumar una carpeta `skills/` para que Codex muestre los comandos.** Claude Code y ZCode también la leerían y quedarían repetidos.
- **Usar la última versión de Codex sin mirar su fecha.** La 0.180.0 tenía 7 días; se usó la 0.179.0.
- **Tomar por falla del programa el caso que pedía la frase dos veces.** Era el simulador de terminal (`cbce1a9`), y está reproducido.
- **Dejar que `keys check` lea el llavero cuando el usuario ya guardó sus llaves.** Decía que la frase funcionaba sin probarla.
- Siguen valiendo las del handoff del 28 de diciembre, sobre todo no mergear código sin su versión y sus huellas.

## Not verified

- La 0.29.0 en Mac: ninguna prueba corrió todavía ahí.
- El llavero en Mac y Windows. En Linux se probó con un GNOME Keyring real y aislado.
- Codex con un modelo de verdad y en trabajo diario. Lo probado usó un modelo simulado, en Linux.
- El archivado en paralelo y la descarga por tandas contra una nube real: se midió con rclone sobre un disco local.
- Una PC con Windows real.

## Detail

### Qué cambia en la 0.29.0

| Qué | Commit | Cómo se comprobó |
|---|---|---|
| `backfill` en paralelo y `pull` de a cien | `72d9674` | 200 conversaciones: 23,6 s a 10,0 s y 15,3 s a 4,3 s; pruebas con el detector de carreras, y sin el candado fallan |
| Tras una compactación, cerrar primero a los agentes | `42abf55` | Mismo texto que el del 80%, ya aprobado; prueba nueva y visto dentro de Codex |
| `setup --keychain`, `keys save` y `RELEVIO_ARCHIVE_AUTO=1` | `5ea0428`, `379b8a3`, `4aac929` | Ciclo completo hasta una máquina nueva; llavero real aislado |
| Codex: la apertura nombra el archivo del kickoff | `1929d79` | Codex 0.179.0: apertura, avisos, 80%, reanudación y compactación |
| Demo en un proyecto de ejemplo | `43f5ad3` | El proyecto se arma; la grabación, no |

Los avisos de los hooks suman entre 300 y 22.750 caracteres por sesión, alrededor del 1% o menos de lo que tuvo la conversación en su punto más alto
(estimado a 4 caracteres por token; está en `docs/reference.md`).

### Lista de prueba para NICO

1. En una terminal, con una carpeta de prueba: `RELEVIO_HOME=/tmp/prueba-relevio bash scripts/relevio-archive.sh setup --keychain`. No debe pedir nada.
   Mientras no esté el release, hace falta `RELEVIO_BIN` con el programa armado por `tools/release/build.sh`.
2. `... status` tiene que decir que las llaves están en el llavero. Falla si pide una frase.
3. `... remote set folder /tmp/copia` tiene que negarse y mandar a `keys save`.
4. `... keys save` pide elegir una frase, muestra la llave de recuperación una vez y la pide de vuelta. Después, el paso 3 funciona.
5. Sin llavero (un servidor): tiene que decirlo y no dejar nada armado.

Su archivo de verdad, en `~/.relevio`, sigue con frase y no cambia.

### Dependencia nueva

`github.com/zalando/go-keyring` 0.2.9 (12 de diciembre), con `godbus/dbus` 5.2.2 y `wincred` 1.2.3. El programa crece unos 0,6 MB y no se midió
diferencia al arrancar.

### Estado que git no captura

- Todo se subió como compota334, con el alias `github-compota334` y `GH_TOKEN` por comando. La cuenta activa de `gh` es AIDeepEconomics.
- Esta carpeta quedó en `archive-from-install`.
- Revisiones hechas: `/simplify`, `/code-review` y `/security-review`. Lo encontrado está en `379b8a3` y `4aac929`; seguridad no encontró nada.
