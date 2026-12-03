Session: 03-12-26 relevio difusion fase 2, pagina, articulos y v0.25.2
Date: 2026-12-03
Dev: NICO
Branch: handoff-2026-12-03
Commits: none
Areas: none
Resume: claude --resume 4145b3b0-a92a-4376-b517-bdd3a0ef15aa
Topics: relevio, marketing, difusion, faq, github-pages, sitio, articulos, devto, seo, release, v0.25.2, awesome-lists, issues-claude-code, context-warn, subagentes
Summary: FAQ en el README, pagina web en GitHub Pages generada desde el README con seccion de articulos (dos publicados), release v0.25.2, comentario en el issue #59248 de Claude Code y diagnostico del aviso raro de context-warn con subagentes

# relevio: difusion fase 2 (pagina web, FAQ, articulos, v0.25.2)

## 0. Nota sobre la cabecera

`Commits: none` y `Areas: none` son correctos para ESTA rama
(`handoff-2026-12-03`, creada solo para este handoff). El trabajo de la
sesion vive en tres ramas ya mergeadas a main: `site-and-faq` (PR #12),
`release-0.25.2` (PR #13) y `site-articles` (PR #14). Sus commits estan en la
seccion 3. El script de cabecera tambien da `none` parado en main, porque
cuenta commits de la rama actual y main solo tiene los merges.

## 1. Contexto general

relevio (`compota334/relevio`, publico) tenia 0 estrellas y 1 visita en 14
dias al empezar. La sesion anterior (2026-12-02) dejo la fase 1 de difusion
hecha (README que abre con el problema, GIF, imagen para compartir, un solo
pitch). NICO abrio esta con "continuaremos mejorando la visibilidad de
relevio, haciendo que mas gente pueda encontrarlo y usarlo".

Antes de la release pregunto "podemos hacer algo mas? tal vez crear una pagina
web?". Le propuse tres mejoras (A topics y website del repo, B FAQ en el
README, C pagina web) y respondio "Si, las tres". Despues: "Si, v0.25.2",
"Si, fase 2", "Si, publicarlo" (comentario en el issue), "Si, el articulo".

A mitad de sesion NICO pego la plantilla de modo autonomo ("I'm leaving you to
work alone ... including merging to main") y pidio un despertador cada 30 min.
Sus respuestas a las preguntas previas (AskUserQuestion):
- "cada cuanto me despierto? ..." -> "Cada 30 min".
- "Donde publico el articulo de cleanupPeriodDays? ... un link nuevo en el
  menu siempre lo decidis vos" -> "Pagina propia + texto dev.to".
- "Tu regla 37 dice que nunca empuje a main, y la plantilla me autoriza a
  mergear a main. Cual gana en esta sesion?" -> "Mergear".
- "Ademas del articulo, que mas hago solo?" -> "Segundo articulo
  (auto-compact)" e "Investigar el aviso del hook" (solo investigar y
  proponer, sin cambiar su configuracion).

## 2. Medicion de partida (para comparar despues)

- Estrellas 0, forks 0, visitas 1 en 14 dias (Insights -> Traffic), un solo
  referrer (github.com). Topics 7, campo website vacio, sin Pages.
- Al cerrar: topics 15, website `https://compota334.github.io/relevio/`,
  Pages activo, release Latest v0.25.2.

## 3. Lo que se hizo (todo como compota334; token por comando, la cuenta gh global sigue en AIDeepEconomics)

### 3.1 PR #12, rama `site-and-faq`, merge `73dd8e4`
- `fe0f82d`: seccion `## FAQ` en el README (7 preguntas escritas como se
  buscan: borrado a los 30 dias, auto-compact, ventana llena, continuar al
  dia siguiente, equipos, ZCode/GLM, privacidad). `site/build.py` +
  `site/template.html`: pagina de una pantalla generada DESDE el README
  (primer parrafo, Quick start entero, FAQ, descripcion del demo).
  `.github/workflows/pages.yml`: build y deploy en cada push a main que toque
  README, site/, docs/assets/ o plugin.json; actions fijadas por SHA,
  `contents: read`, `pages`/`id-token: write` solo en deploy,
  `persist-credentials: false`.
- `fc5658a` (/simplify): toda la seccion Quick start sale del README (antes
  dos pasos copiados a mano), demo como video `docs/assets/demo.mp4` (365 KB
  vs GIF 1,4 MB; `tools/demo/make-gif.sh` lo regenera), URL del repo leida de
  `plugin.json`, tests que leen el README en vez de repetir su texto.
- `e906ec2` (/code-review): FAQ de privacidad corregida (decia que no hay
  llamadas de red; `/kickoff` lee VERSION de GitHub y los sellos mandan
  huellas), video con `controls`, URL de Pages derivada del repo, una linea
  de parrafo que empieza con numero ya no abre lista.
- `a2407fd` (/security-review sin hallazgos): plantilla llenada en una pasada;
  se habia commiteado `site/__pycache__` por error, ahora en `.gitignore`.

### 3.2 Fuera del codigo (GitHub)
- Pages activado con `gh api -X POST repos/compota334/relevio/pages -f
  build_type=workflow` ANTES del merge (si no, la primera corrida falla).
- Topics agregados: claude-code-plugin, anthropic, claude, auto-compact,
  cleanupperioddays, agentic-coding, llm, developer-productivity.
- Campo website = la pagina (despues del merge, para no dejar un link 404).

### 3.3 PR #13, rama `release-0.25.2`, merge `169fb1c`, tag `v0.25.2`
- `9308ccc`: version en los 10 archivos (VERSION, plugin.json,
  marketplace.json, install.sh, 3 hooks y sus 3 templates, con la linea emit
  de session-start). Sin las tres revisiones: NICO acepto saltearlas porque el
  diff son 12 reemplazos del numero (se lo explique antes del "Si,
  publicar"). Notas en ingles aprobadas por NICO. `gh release create` con
  `--target` exige el SHA completo, no el corto.
- relevio de ESTE proyecto (`.claude/`, gitignorado) actualizado a mano a
  0.25.2: install.sh se niega dentro de su propio repo. Mapa: templates/*.sh
  -> .claude/hooks/, templates/{handoff,kickoff,revisit}.md ->
  .claude/commands/ (NO commands/), scripts/* -> .claude/scripts/. Verificado
  archivo por archivo con cmp. settings no cambio entre 0.25.1 y 0.25.2.

### 3.4 Fase 2 de difusion (sin codigo)
- **Comentario publicado** en anthropics/claude-code#59248 ("Silent retention
  cleanup deletes session transcripts"):
  https://github.com/anthropics/claude-code/issues/59248#issuecomment-7389864630
  Aporta el dato (36500 en ~/.claude/settings.json, no en un proyecto; el bug
  borra igual sesiones mas nuevas) y al final "Disclosure: I built relevio".
- **awesome-claude-code (hesreallyhim, 59k estrellas)**: sus reglas exigen el
  formulario web y que lo cree un humano (no gh, no agente; riesgo de bloqueo).
  Le deje a NICO los campos en el chat: categoria "Memory & Context
  Persistence", descripcion de una linea sin emojis. OJO: el ultimo casillero
  ("Do not check the following box") se deja SIN marcar. PENDIENTE de NICO.
- **Directorio de plugins de Anthropic**: el envio de julio 2026 nunca se
  aprobo (relevio no esta entre los 2280 plugins de
  anthropics/claude-plugins-community, marketplace.json bajado entero; ojo que
  pesa 1,5 MB y la API contents no lo devuelve en base64, hay que pedirlo con
  `Accept: application/vnd.github.raw`). Reenvio en
  clau.de/plugin-directory-submission, con la sesion de NICO. PENDIENTE de
  NICO.
- Descartadas: awesome-claude-code-mods (es para "mods" con hooks modules, no
  aplica), ccplugins y jqueryscript (no mergean PRs de afuera hace meses).

### 3.5 PR #14, rama `site-articles`, merge `ba075fd`
- `af35803`: `site/articles/<slug>.md` -> `articles/<slug>/` en la pagina,
  listado en la portada y el sitemap, JSON-LD TechArticle, menu arriba
  (Install, FAQ, Articles, GitHub; NICO aprobo el link nuevo en el menu).
  Front matter = el de dev.to (`title`, `published: false`, `description`,
  `tags`, `canonical_url`): el MISMO archivo se pega en dev.to como borrador
  que apunta al original. Dos articulos:
  - `claude-code-deletes-conversations` (cleanupPeriodDays, donde va, que no
    cubre, issues #41458 y #59248, comando para contar transcripts).
  - `claude-code-disable-auto-compact` (las tres compactaciones, como
    apagarlas, que cambia, cerrar con handoff, cita #42542 sobre limpieza de
    tool results que estas keys no controlan).
- `5dc327a` (/simplify): `site/head.html` y `site/foot.html` compartidos, CSS
  incrustado (style.css ya no se copia al sitio), `{{ROOT}}` para la
  profundidad, `jsonld()` unico. El build exige: links de articulos solo
  https://, los que apuntan al propio sitio deben ir a una pagina existente,
  los comandos /plugin iguales a los del README, el menu apunta a anclas
  reales.
- `48eb316` (/code-review): los bloques de codigo conservan sangria
  (textwrap.dedent; antes cada linea iba con strip y el JSON salia pegado),
  imagen Markdown y continuacion de lista sin sangria frenan el build, el
  chequeo de links no mira dentro de bloques de codigo.
- `6667f60` (nota de /security-review, sin hallazgos): el chequeo de links
  cierra bloques igual que el render.
- Bateria completa verde en cada fase; los tests nuevos se pusieron rojos al
  romper el codigo a proposito (backup con cp, restaurado con cp).

## 4. Diagnostico: el aviso raro de context-warn con subagentes (PROPUESTA, no aplicada)

Sintoma (handoff anterior, punto 5): a mitad de sesion, al lanzar subagentes,
context-warn dijo que el uso medido (213381) superaba la ventana asumida de
200000 y paso a 1.000.000, pidiendo sugerir CLAUDE_CONTEXT_LIMIT, aunque los
reportes previos ya usaban 1.000.000.

Causa medida en el transcript de esa sesion
(`~/.claude/projects/-home-no-VIBE-claude-baton/db209acf-....jsonl`):
- `templates/context-warn.sh` lee el modelo con
  `grep -o '"model":"[^"]*"' "$TRANSCRIPT" | tail -1`: el ULTIMO `"model":"..."`
  de cualquier parte del archivo.
- La linea assistant que lanza un subagente lleva `message.model`
  ("claude-opus-5-5") y DESPUES, dentro de `content[0].input`, el parametro
  del tool Agent `"model":"haiku"`. El transcript tenia 24 `"model":"haiku"`,
  todos inputs de Agent (lineas 483, 485, 487...).
- El hook PostToolUse:Agent corre justo despues de esa linea: tail -1 da
  haiku -> el case pone LIMIT=200000 -> USED 213381 > LIMIT -> salta el
  backstop "exceeds the assumed context window" (con `once`, por eso una sola
  vez). En la siguiente linea assistant vuelve a opus, de ahi lo transitorio.
- Esta sesion (subagentes sin parametro model) no lo reprodujo: todos los
  `"model"` del transcript son claude-opus-5-5.
- El mismo patron fragil existe para USED (`grep '"input_tokens"' | tail -1`):
  cualquier linea cuyo texto contenga "input_tokens" (por ejemplo un comando
  Bash que lo mencione) es candidata; hoy cae en lineas assistant con usage
  real, pero no esta garantizado.

Arreglo propuesto (cambio de codigo en hooks/ y templates/, decidir con NICO):
- Tomar modelo y uso de la ultima linea assistant de la sesion principal, con
  jq y no con grep sobre texto: por ejemplo
  `grep '"type":"assistant"' "$TRANSCRIPT" | tail -1 | jq -r 'select(.isSidechain != true) | .message.model'`
  y lo mismo para `.message.usage`. Mejor aun, una sola pasada de jq que
  filtre `type=="assistant" and (.isSidechain|not) and .message.usage`.
- Test de regresion: un transcript fixture con una linea assistant opus cuyo
  tool_use Agent lleva `"model":"haiku"` y usage > 200k; esperar porcentaje
  sobre 1M y ningun aviso de "exceeds".
- Riesgo: el formato del transcript es de Claude Code y puede cambiar; el
  parseo por jq de campos nombrados es igual de dependiente pero no confunde
  inputs de tools con metadatos.

## 5. Lecciones (las que costaron intentos)

1. **sed/replace de substring en CSS**: al unir `main ol` y `main ul` borre
   `main ul{...}` con un replace que tambien coincidia DENTRO de la regla
   recien creada y la rompio. Hacer el reemplazo de una sola linea anclada.
2. **Puerto ocupado por otro proceso**: un `http.server` en 8765 que crei mio
   era de otra sesion (`--directory dashboard`, probablemente
   `/home/no/POLY/poly-messages/dashboard`) y lo mate con kill. Antes de matar
   algo, mirar su comando completo con `ps -o args`. Avisado en el informe a
   NICO. La vista previa de este proyecto ahora usa 8766
   (`.claude/launch.json`, gitignorado).
3. **El guardia de rm**: `rm -rf $O/*` lo frena Claude Code; usar
   `"${O:?}"/*`.
4. **gh pr edit** falla con el aviso de Projects classic y NO aplica el body;
   usar `gh api -X PATCH repos/<r>/pulls/<n> -f body=...`.
5. **Regla 32**: en el body del PR #13 se colo "Lo decidi con NICO"
   (tercera persona); corregido. Escribir siempre en primera persona.
6. **Importar build.py para probar** crea `site/__pycache__`; quedo commiteado
   una vez. Ahora esta en .gitignore, pero borrar el pycache tras probar.

## 6. Estado operativo que git no captura

- **main** en `ba075fd`. Release Latest v0.25.2 (`169fb1c`). La pagina se
  publica sola en cada push a main que toque README, site/, docs/assets/ o
  plugin.json (workflow "Website").
- Pagina viva: https://compota334.github.io/relevio/ y los dos articulos en
  `/articles/<slug>/`, verificados con 200 y en el sitemap.
- **dev.to**: los articulos NO estan publicados alli. Para hacerlo NICO entra
  a dev.to, crea un post nuevo y pega el archivo entero de
  `site/articles/<slug>.md` (queda como borrador por `published: false`).
- **Cuenta gh activa: AIDeepEconomics** (se desvia sola). Todo se hizo con el
  token de compota334 por comando.
- **Ramas mergeadas que quedan** (no se borran sin el autor): site-and-faq,
  release-0.25.2, site-articles, handoff-2026-12-03, mas las anteriores.
- **Despertador**: un cron de sesion cada 30 min (minutos 7 y 37), borrado al
  cerrar.
- **Servidor de vista previa** local en 8766 sirviendo el scratchpad; muere
  con la sesion.

## 7. Pendiente, por prioridad

1. **NICO**: formulario de awesome-claude-code (campos en el chat de esta
   sesion; casillero trampa sin marcar).
2. **NICO**: reenviar al directorio de Anthropic (clau.de/plugin-directory-submission).
3. **NICO**: pegar los dos articulos en dev.to como borradores y publicarlos.
4. **Arreglo de context-warn** (seccion 4): proponerlo y, con OK, hacerlo con
   su test de regresion; va en hooks/ y templates/ y pide release.
5. **Seguir el hilo de #59248**: si alguien responde, contestar con datos.
   Una respuesta util por hilo, nunca el mismo texto en varios.
6. **Fase 3** (Show HN, Reddit, hilo en X, una semana concentrada), con la
   v0.25.2, la pagina y los articulos como material.
7. Mas articulos (ventana de contexto llena; continuar al dia siguiente con
   handoffs). El formato y los chequeos ya estan.
8. Deuda anotada en PRs: video y site/ suman ~370 KB a cada instalacion del
   plugin (el plugin copia el repo entero); regla de anchors de GitHub en
   build.py y en tests/check_links.py; og:title de la portada ahora es el
   titulo largo; el parser Markdown propio crece con cada formato nuevo
   (pasar a markdown-it-py cuando un articulo necesite imagenes o tablas).
9. Del handoff 2026-11-28: terminal con colores (`scripts/relevio-ui.sh`),
   comando de chequeo, proyecto de una rama sin remoto (cambia una decision de
   NICO), Windows sin probar, llave relevio-prueba en B2, test intermitente de
   passphrase_prompts=2, y las propuestas viejas.

## 8. Cuadro completo

relevio ya tiene vitrina y puertas de entrada: el README abre con el problema y
tiene FAQ; una pagina propia en GitHub Pages, generada del README con chequeos
que impiden que se desfase, con dos articulos que responden busquedas exactas
y que el mismo archivo sirve para dev.to; 15 topics y el website en el repo;
la v0.25.2 publicada con todo eso; y un primer comentario util en el issue mas
visible sobre el borrado de conversaciones. Lo que falta depende de NICO
(formulario de la lista grande, directorio de Anthropic, dev.to) y despues el
pico de la fase 3. En lo tecnico queda un arreglo concreto y ya diagnosticado
en context-warn, listo para proponer.
