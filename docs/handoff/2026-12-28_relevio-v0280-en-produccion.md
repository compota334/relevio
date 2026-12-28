Session: 28-12-26 relevio v0280 en produccion
Date: 2026-12-28
Dev: NICO
Branch: handoff-2026-12-28
Commits: none
Areas: none
Resume: claude --resume 52f25f60-9b03-4d19-a5ca-4a2fbf25a64c
Topics: relevio, v0.27.0, v0.28.0, go, archivo-cifrado, seguridad, windows, codex, subagentes, release, plan, marketing
Summary: v0.27.0 y v0.28.0 publicadas: relevio entero corre en un programa en Go en Linux, Mac y Windows, archivo cifrado incluido; queda actualizar los proyectos, difundir y lo que cierra las etapas 0 a 3 del plan

## Where it stands

La **v0.28.0 está publicada y en `main`** (`f800288`), con los tres sistemas en verde antes de mergear y el plugin instalado en limpio. relevio
entero corre en un programa en Go: medidor, handoffs, "¿cómo venimos?" y, desde hoy, el archivo cifrado, también en Windows. No hay PR
abiertos. De acá en más lo que falta es sobre todo uso y difusión, no programar.

## Pending, in order

1. **Mirar la corrida de Tests en `main`** (52398993317): Windows seguía corriendo al cerrar. Es el mismo árbol que ya pasó en el PR 33.
2. **Actualizar relevio en los proyectos de NICO.** Hay instalaciones entre la 0.20.1 y la 0.26.0, este repo incluido (0.26.0). Con
   `bash <relevio>/install.sh --update` desde cada uno. Ofrecido y sin contestar: preguntar en cuáles.
3. **Aviso después de una compactación:** lleva a cerrar la sesión y no dice que cierre primero a los agentes (`internal/hooks/start.go`,
   caso `compact`). Mostrarle el texto exacto a NICO antes de tocarlo.
4. **Difusión** (etapa 3 del blueprint). Los textos para dev.to, awesome-claude-code y Hacker News están en
   `docs/blueprints/2026-12-28_textos-difusion-0.26.md` (local). Hablan de la 0.26: hay que ponerlos al día, porque el archivo ya corre en
   Windows. dev.to se pega tal cual; los otros dos los escribe NICO. Regrabar el GIF, que muestra la apertura anterior.
5. **Cerrar la etapa 0:** una sesión larga real, con subagentes de varios modelos, que llegue al 80% con porcentajes correctos.
6. **Etapa 3, lo que queda de código:** Codex probado por dentro (hoy, experimental) y el archivo activo desde la instalación con la
   llave en el llavero del sistema (blueprint 10.9). Lo segundo nunca lo contestó NICO: construirlo apagado.
7. **El aviso al escribir un mensaje** (UserPromptSubmit): contestó "si" junto con otra cosa. Confirmarlo en una línea.
8. **Mejoras del archivo,** medidas y sin hacer: `pull` abre un rclone por conversación (200 locales, 14,8 s contra 0,12 s juntas);
   `backfill` usa un procesador (22,8 s contra 8,1 s con ocho); llevar a `internal/base` la escritura segura de archivos, que está tres veces.
9. **Heredado, para NICO:** sacar del README "What the methodology makes your agent do"; borrar ramas viejas (`ci-probe`, `opening-facts`,
   `unfinished-sessions`, `nico/heuristic-wright-9ce60a`) y las de hoy, ya mergeadas; unificar `closedBy` y `namesSession`.

## Decided by the user

Todo de NICO, el 28 de diciembre.

- "¿Uso compota334 [...] para relanzar la prueba de Mac del PR 28, publicar la v0.27.0 y mergear [...] y subir las ramas?": "Sí, con
  compota334".
- El texto corregido de "cerrá primero a tus agentes" (carpeta compartida, tarea larga, nadie mirando): "Sí, aplicalo".
- "Si tu llave de recuperación se filtra y la cambiás [...] ¿Cómo lo cierro?": "Pedir las dos llaves". Por eso `pull` pide ambas.
- Sobre publicar la 0.28.0: "avisame cunaod el ci termine. dejate de complivcra. yo solo queiro que mis arreglso esten en produccion".

## Do not try again, and why

- **Editar el borrador de un release sin mandar `tag_name`.** GitHub lo pasa a `untagged-...` y `gh release upload` contesta "release not
  found". Mandar siempre `tag_name` en el PATCH.
- **Activar Auto-fix en los PR de este repo.** La app exige que la cuenta activa de `gh` sea la del autor, y la activa es AIDeepEconomics.
- **Tomar una Mac `cancelled` por una falla.** GitHub no tenía máquinas (pasó varias veces hoy). `gh run rerun <id> --failed`.
- **Creer que el sello de la lista de llaves dice cuál es la última.** Prueba que fue del usuario alguna vez. No volver a un `pull` de una
  sola llave por comodidad.
- **Marcar "catálogo pendiente" en vez de "catálogo enviado".** Con la primera, una copia que ya venía atrasada nunca se corregía.
- **`rclone copy` sin `--ignore-times`:** se saltea un archivo alterado que conserva tamaño y hora.
- **Expresiones regulares compiladas al arrancar en `internal/archive`:** sumaban 1,3 ms a cada llamada del agente. Usar `pattern(...)`.
- Siguen valiendo las del handoff anterior: no mergear código sin su versión y sus huellas; no partir la batería; no confiar en `CronCreate`.

## Not verified

- Una PC con Windows real. En GitHub, Windows y Mac saltean los casos del archivo que necesitan `age`; esas partes las cubren las pruebas en Go.
- Codex por dentro. Nubes, calendarios y exploradores reales con la versión en Go.
- El cierre de agentes en una sesión real que coordine a otras.
- El conteo de clones del repo (143, de 74 orígenes en 14 días) puede ser en parte de las propias pruebas y de robots.

## Detail

### Cómo va el plan (blueprint maestro, sección 17)

| Etapa | Estado |
|---|---|
| 0. Que lo esencial no falle | Construida. Falta la sesión larga que la cierra |
| 1. Que empezar sea fácil | Construida. Se cierra cuando una persona ajena la usa dos días sin ayuda: todavía nadie |
| 2. Que alguien se quede | Depende de que llegue gente: 0 estrellas y 4 visitantes en 14 días |
| 3. Que lo use cualquiera | Programa único hecho. Faltan Codex real, archivo desde la instalación y el lanzamiento |
| 4 y 5. Cobrar y SaaS | Sin empezar, a propósito |

Quedan en bash solo los lanzadores, el instalador, el desinstalador y las pruebas: no hay más que portar.

### Qué se hizo

- v0.27.0: la Mac no había tenido máquina; relanzada, publicada y mergeada (PR 28, que incluye el 26 y el 27).
- `close-agents-first` (PR 31): `/simplify`, `/code-review` y seguridad; tres casos corregidos en `0985607`.
- `archive-go` (PR 32): las tres revisiones. Lo encontrado y cerrado está en el cuerpo del PR y en `21dc210`, `94e6b95`, `e48755a`, `bff63ba`.
- v0.28.0 (PR 33): junta los PR 29 a 32. `d8b92d1` hace que el primer envío ponga al día una copia atrasada.
- El `pull` con las dos llaves se probó con frase y llave reales en una terminal simulada (`tests/pty-drive.py`).

### Estado que git no captura

- Cuenta activa de `gh`: AIDeepEconomics. Todo se subió como compota334, con el alias `github-compota334` y `GH_TOKEN` por comando.
- Go en `~/.local/share/go1.26.12` (`GOTOOLCHAIN=local`).
- Esta carpeta quedó en `handoff-2026-12-28`. Los worktrees de `.claude/worktrees/` son de ramas ya mergeadas y están limpios: se pueden sacar.
- No quedó ningún agente ni vigía corriendo.
