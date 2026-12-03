Session: 03-12-26 relevio difusion fase 2, pagina, articulos y v0.25.2
Date: 2026-12-03
Dev: NICO
Branch: agent-discovery
Commits: 75e7bce..3867d48
Areas: .github/workflows, README.md, site/0d35ba040bb047c90d56e729e3c4a020.txt, site/article.html, site/articles, site/build.py, site/style.css, tests/install.sh
Resume: claude --resume 4145b3b0-a92a-4376-b517-bdd3a0ef15aa
Topics: relevio, marketing, geo, seo, agentes-ia, llms-txt, indexnow, articulos, brave, devto, issues-claude-code, fechas, sitemap
Summary: Continuacion de la sesion del 2026-12-03 enfocada en que los agentes de IA encuentren relevio: llms.txt, IndexNow, fechas desde git, cuatro articulos nuevos con agentes redactores y verificacion de datos, seccion Guides del README y dos comentarios mas en issues de Claude Code; rama agent-discovery subida sin mergear

# relevio: que los agentes de IA encuentren relevio (continuacion del 2026-12-03)

## 0. Relacion con el handoff anterior

Es la MISMA conversacion que
`2026-12-03_relevio-difusion-fase-2-pagina-articulos-v0252.md` (mismo
Session y Resume): despues de ese handoff NICO pidio seguir trabajando. Este
handoff cubre solo lo posterior. Lo anterior (pagina, FAQ, v0.25.2, primer
comentario en #59248, diagnostico de context-warn) sigue valiendo tal como
esta alli; sus pendientes se repiten abajo.

La PC se reinicio dos veces durante el trabajo; la conversacion se retomo y
siguio (no es un archivo reabierto).

## 1. Contexto

NICO pidio: "lets make it easy for agents (ai agentes) to find relevio. a lot
of user simply ask claude to solve the problem and claude searchs online ...
try to search for fixes to those problems online and see if relevio appears
... then try to optimize that so a claude session would find relevio". Luego:
"vamos a meterle mas cosas, mas ideas, mejor seo ... hacer mas blogs y
mejores, usar agentes especializados en marketing ... enfoquemonos en que
agentes de IA nos encuentren".

Despues pego la plantilla de modo autonomo (commit y push, despertador cada
15 min, handoff final). Preguntas y respuestas antes de que se fuera:
- "Mergeo los PR a main (eso publica la pagina y los articulos nuevos) o solo
  dejo las ramas subidas?" -> "sigue trabajando, mergearemos luego con mas
  cosas". NO se mergeo nada de esta rama.
- "Publico como compota334 los dos comentarios preparados (#41458 y
  #11455)?" -> "Publicar los dos".
- "Escribo la comparacion nombrando a las otras herramientas?" -> "Si,
  factual".

## 2. Medicion: relevio no aparece en ninguna busqueda

Busque como lo haria un agente (WebSearch): "claude code deletes old
conversations after 30 days fix", "claude code disable auto compact",
"claude code cleanupPeriodDays", "claude code session handoff plugin", y el
propio nombre "relevio claude code". relevio no aparece en ninguna, ni por
nombre. Lo que si aparece: github.com/anthropics/claude-code (issues),
claudeissues.com (espejo de esos issues), dev.to, blogs.

Investigacion GEO (agente experto, con fuentes; lo no verificado esta marcado
asi en su informe):
- La busqueda web de Claude (y la de Claude Code) usa **Brave**. Envio de URL
  sin cuenta en search.brave.com/submit-url (solo pedido de rastreo).
- ChatGPT: Bing documentado en 2024; lo de 2026 no verificado. Bing Webmaster
  Tools y Google Search Console piden la cuenta de NICO.
- IndexNow llega a Bing y Yandex, no a Google.
- FAQPage/HowTo schema: estudios sin mejora significativa de citas (Ahrefs);
  baratos e inofensivos.
- llms.txt: 97% sin pedidos (Ahrefs); lo leen sobre todo agentes de codigo
  (Claude-Code primero). Ayuda cuando el agente ya llego, no a descubrir.
- Lo que si pesa: respuesta primero, la frase exacta del usuario como titulo,
  numeros concretos, fuentes primarias enlazadas, fecha visible, una pagina
  por pregunta; y estar donde citan: issues de GitHub (y su espejo
  claudeissues.com), dev.to, Stack Overflow, HN.
- Reddit no aparecio en ninguna busqueda de Claude.
- Directorios extra: ComposioHQ/awesome-claude-plugins (PR),
  claudemarketplaces.com (Submit), chat2anyllm, Plum; el directorio oficial
  de Anthropic se envia desde claude.ai/directory/manage tras
  `claude plugin validate` (cuenta de NICO).

## 3. Lo que se hizo (rama agent-discovery, todo como compota334, subida, SIN mergear)

- `75e7bce` + `7a866fe` + `15c3e93`: **llms.txt** (mapa del sitio para
  agentes: que es, instalacion, cada pregunta de la FAQ y cada articulo) y
  **llms-full.txt** (Markdown completo de la FAQ, con links absolutos, y de
  los articulos con sus titulos bajados un nivel fuera de bloques de codigo).
  **IndexNow**: la clave es una constante en build.py
  (`INDEXNOW_KEY`, publica por diseno, se publica como `<clave>.txt`); un job
  `indexnow` en el workflow, despues del deploy, manda las paginas del sitemap
  a api.indexnow.org (`build.py _site --indexnow archivo`, argparse).
- `7593b5f`: **fechas desde git**: publicado = primer commit del archivo,
  actualizado = ultimo (un archivo sin commitear o con cambios cuenta como
  hoy). Visibles en el articulo, en el JSON-LD (datePublished,
  dateModified) y en el sitemap (lastmod). Un clon superficial frena el
  build; el workflow clona con `fetch-depth: 0` en los dos jobs.
- `ea3c10e`: **cuatro articulos nuevos** escritos por agentes redactores en
  paralelo, con reglas estrictas (solo datos verificables en README,
  docs/reference.md, docs/archive.md o fuentes primarias que abrieran) y una
  lista de cada dato con su fuente que revise:
  - `claude-code-context-window-full` (Prompt is too long, /context,
    statusline, ventana de auto-compact ~400K en modelos de 1M y 367K en
    auto, issues #66144 #63015 #46348 #42542). Verifique contra
    code.claude.com/docs/en/{model-config,statusline,errors}.md bajados.
  - `continue-claude-code-session-next-day` (--continue, --resume,
    /resume, --fork-session, que restaura un resume, limites, CLAUDE.md vs
    handoff, #11455). Corregi una frase no verificada ("reports no
    conversation found" -> "cannot open it").
  - `recover-deleted-claude-code-conversations` (no hay deshacer; donde viven;
    history.jsonl; como reponer un .jsonl segun el restore de relevio;
    #62959 #41458 #62476).
  - `claude-code-session-memory-tools-compared` (CLAUDE.md y auto memory,
    claude-mem, claude-remember, 392fyc/claude-handoff, rhuss/cc-handoff,
    obie/auto-handoff, marcj/handover, relevio; estrellas "as of December
    2026"; seccion de cuando relevio no conviene). Corregi una afirmacion
    sobre claude-remember que no tenia fuente.
  - **README: seccion `## Guides`** con los seis articulos (GitHub posiciona
    bien el README).
- `e5f117a`: al pie de cada articulo, "More guides" con los demas.
- `c4f2cda` (/simplify) y `3867d48` (/code-review): build.py verifica Guides
  en las dos direcciones (cada articulo listado; ningun link a un articulo que
  no existe), git() a nivel de modulo, chequeo de clon superficial una vez,
  articulos ordenados por fecha, sitemap como pares, fecha de la portada =
  max(README/plantilla/estilos, articulo mas reciente). Tests de los dos
  casos de Guides.
- /security-review de la rama (dos tandas): sin hallazgos.
- Bateria completa verde en cada fase; los tests nuevos se pusieron rojos al
  romper el codigo a proposito (backup con cp, restaurado con cp).

### Fuera del codigo
- Comentarios publicados (NICO aprobo):
  - https://github.com/anthropics/claude-code/issues/41458#issuecomment-7393076307
    (borrado aunque cleanupPeriodDays este alto: dos chequeos y la copia fuera
    de ~/.claude/projects).
  - https://github.com/anthropics/claude-code/issues/11455#issuecomment-7393077383
    (handoff con cabecera calculada desde git, contra el "dice hecho y no
    lo hizo").
- Borradores sin publicar (NICO los publica con su cuenta): hilo en X en
  ingles y post en espanol, post para r/ClaudeAI, Show HN con titulo y primer
  comentario. Estan en el scratchpad de la sesion (`posts.md`, efimero): si
  se perdio, se rehacen en minutos desde los articulos.

## 4. Lecciones

1. **Los agentes redactores sirven si el brief trae las reglas del
   generador y exige la lista dato-fuente.** Con eso, las cuatro paginas
   compilaron a la primera y la verificacion fue revisar la lista, no el
   texto entero. Aun asi cada uno se colo con una afirmacion sin fuente.
2. **Verificar contra la doc bajada, no con grep apurado**: casi borro
   "367K" por un `head -5` que corto la salida; la doc lo tenia.
3. **Un check del build que use git rompe los tests de copias "malas"** (no
   son repos): el orden importa; los chequeos de contenido van antes que
   git.
4. **El cron de despertador es de sesion**: muere con cada reinicio de la PC
   y hay que recrearlo.

## 5. Estado operativo

- **main** sigue en `ff023a1` (handoff anterior). La pagina viva NO tiene
  nada de esta rama (ni llms.txt, ni los cuatro articulos, ni fechas).
- **Rama agent-discovery** en origin, 8 commits mas este handoff. Para
  publicar: PR a main, mergear, y el workflow despliega y avisa a IndexNow.
  Antes del merge no hace falta nada mas (Pages ya activo).
- Cuenta gh activa: AIDeepEconomics; todo con el token de compota334 por
  comando.
- Despertador (cron de sesion) borrado al cerrar.

## 6. Pendiente, por prioridad

1. **Mergear agent-discovery** (NICO dijo "mergearemos luego con mas
   cosas"). Despues verificar en vivo llms.txt, los seis articulos, el
   sitemap con lastmod y que el job indexnow responda 200/202.
2. **NICO, con su cuenta** (es lo que mas mueve la aguja segun la
   investigacion):
   - Enviar la URL a Brave (search.brave.com/submit-url): es el buscador de
     Claude.
   - Google Search Console y Bing Webmaster Tools (verificacion por meta tag
     o archivo; si da el codigo, agregarlo al build es un cambio chico).
   - Publicar los articulos en dev.to (pegar el archivo entero; queda
     borrador con canonical a la pagina).
   - Formulario de awesome-claude-code (hesreallyhim) y reenvio al directorio
     de Anthropic.
   - Hilo en X, r/ClaudeAI, Show HN (borradores listos).
3. **PR a ComposioHQ/awesome-claude-plugins** (acepta PR; pedir OK a NICO
   antes, es publicar en un repo ajeno).
4. Seguir los hilos #59248, #41458 y #11455: responder con datos si alguien
   contesta.
5. Arreglo de context-warn con subagentes (ver handoff anterior, seccion 4):
   proponer y hacer con OK, con test de regresion; pide release.
6. Deuda de esta rama: commits menores mueven la fecha "updated" (se podria
   excluir con un trailer); "More guides" lista todos los articulos (con
   15-20 conviene filtrar por tema); la comparacion congela estrellas y datos
   de terceros a diciembre 2026; el workflow construye dos veces
   (0,3 s); el job indexnow pone rojo el run si IndexNow falla aunque el
   deploy haya salido.
7. **Observacion sobre relevio mismo**: al regenerar el indice con este
   handoff, el catalogo muestra solo este y deja fuera
   `2026-12-03_relevio-difusion-fase-2-pagina-articulos-v0252.md` ("1 older
   copy superseded"): el indice identifica un handoff por su sesion, y los dos
   son de la misma conversacion. El archivo viejo sigue en el repo, pero
   desaparece del catalogo. Decidir con NICO si una conversacion continuada
   despues de su handoff debe tener dos filas (probablemente si: son dos
   tramos de trabajo distintos).
8. Pendientes que siguen del handoff anterior (seccion 7 de ese archivo):
   deuda del PR #12, terminal con colores, comando de chequeo, Windows, etc.

## 7. Cuadro completo

relevio todavia no existe para los buscadores: la pagina tiene horas y nada la
enlaza desde sitios con autoridad. Esta rama deja el sitio listo para cuando
lo encuentren: seis guias que responden las busquedas reales con la respuesta
primero y fuentes primarias, fechas, sitemap con lastmod, llms.txt para los
agentes que ya llegaron, IndexNow para Bing, y el README de GitHub listando
las guias. Los tres comentarios en los issues mas citados ya apuntan a
relevio. Lo que falta para que aparezca es mergear y, sobre todo, lo que
solo NICO puede hacer con sus cuentas: Brave, Search Console, Bing, dev.to y
las listas.
