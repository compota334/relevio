Session: 30-12-26 relevio articulos al dia con 0300
Date: 2026-12-30
Dev: NICO
Branch: articles-0.30
Commits: 89c74e5..89c74e5
Areas: site/articles
Resume: claude --resume a05337c1-b59c-4ec7-9772-75ad9b5e5aa9
Topics: relevio, articulos, sitio, codex, llavero, v0.30.0, temperatura
Summary: Tres artículos del sitio al día con la 0.29.0 y la 0.30.0, en su rama y sin publicar; la v0.30.0 sigue esperando el OK de NICO

## Where it stands

Los siete artículos de `site/articles` están repasados contra la 0.29.0 y la 0.30.0: tres tenían datos viejos y quedaron corregidos en
`articles-0.30` (`89c74e5`), subida, sin PR. La **v0.30.0 sigue lista en `release-0.30.0`** (`878ae59`), sin PR ni publicar. Todo lo que queda
necesita a NICO. No quedó nada corriendo y el reloj de esta sesión está apagado.

## Pending, in order

1. **OK de NICO para la v0.30.0.** Después: llevar `articles-0.30` a `release-0.30.0` (sale de ahí, avanza sin conflictos), PR a `main` (una sola
   corrida), release con los seis archivos en borrador, comprobarlos bajándolos, publicar y recién entonces mergear. Los archivos se arman con
   `tools/release/build.sh --check <carpeta>`. Los artículos se publican solos al mergear: no mergearlos antes de publicar la 0.30.0, porque uno
   cuenta algo que solo hace esa versión.
2. **Preguntas para NICO:**
   a. ¿En qué proyectos actualizo relevio? Es lo más urgente: el cierre de relojes y tareas llegó en la 0.28.0 y sus proyectos están entre la 0.20.1 y
      la 0.26.0, este incluido. Recomendado: en todos, con la 0.30.0.
   b. ¿El archivo se arma solo desde la instalación (`RELEVIO_ARCHIVE_AUTO`)? Recomendado: seguir apagado unos días.
   c. ¿Agregamos el aviso al escribir un mensaje (UserPromptSubmit)? Contestó "si" junto con otra cosa.
   d. Proyecto sin remoto y con varias ramas: la apertura propone como principal la rama en la que uno está, aunque exista `main`. Corregirlo cambia
      una decisión anterior.
   e. ¿Borro las ramas y worktrees ya mergeados? Eran ocho worktrees y más de treinta ramas. El de `articles-0.30` es nuevo y no está mergeado.
   f. ¿Saco del README "What the methodology makes your agent do"?
   g. ¿Paso la PC al perfil equilibrado (`powerprofilesctl set balanced`)? Sigue en "performance". Hoy tuvo picos de 97 grados sin pruebas corriendo.
3. **NICO tiene que rotar una clave de API de Twilio**, que quedó a la vista en la conversación anterior.
4. **Difusión:** los textos y su handoff son locales (`docs/handoff/2026-12-30_marketing-textos-0.29.md`). dev.to se pega tal cual: su artículo no
   es ninguno de los tres que cambiaron. En los otros dos sitios escribe NICO. Hacker News espera la prueba en una PC con Windows real.
5. **Regrabar el GIF.** Una sola vez, NICO abre `claude` en `tools/demo/shop-api`, contesta si confía en la carpeta y sale; después
   `bash tools/demo/make-gif.sh`.
6. **Cerrar la etapa 0:** una sesión larga con subagentes de varios modelos que llegue al 80%.

## Decided by the user

Todo de NICO, el 30 de diciembre, tomado del handoff anterior.

- "¿Puedo publicar la v0.29.0 y mergear el PR 35 si la Mac pasa?": "si". Vale para la 0.29.0, no para la 0.30.0.
- Sobre GitHub: "intenta hacer lo minimo posible usando la nuene de github para computar o inferencia". Sobre la corrida repetida al mergear: "si no
  nos cobran nada dejala asi".
- Sobre los cierres: "o bien debe cerrarse toads esas cosas *incluido un reloj [...] o bien pasarselo al proximo agente para que lo controle el".
- Sobre la PC: "no quiero que la sobrecalientes... su ventilador esta un poco viejo".
- Sobre el relevo entre orquestadores: "asi hasta que tengamos relevio funciando como queremos acorde al plan.. recuerda el amrketing tambine.. y
  hanodofff sobre marketing van githignorados".

## Do not try again, and why

- **Tomar un solo valor de temperatura como calor sostenido.** Hubo picos de 97 grados que bajaron a menos de 60 en unos 30 segundos. Medir varias
  veces antes de decidir que hay que esperar.
- **Lanzar el orquestador siguiente desde un turno que empezó un aviso automático.** La app lo rechaza: se deja como tarjeta, o se lanza cuando NICO
  escribe.
- **Listar procesos con sus argumentos.** Algunos llevan claves.
- **Activar Auto-fix en los PR de este repo.** La app exige que la cuenta activa de `gh` sea la del autor, y la activa es AIDeepEconomics.
- Siguen valiendo las de `2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md` y las del 28 y 29 de diciembre.

## Not verified

- La batería completa no se corrió sobre `89c74e5`: solo cambian textos. Se corrieron los 12 casos del sitio y la prueba de enlaces, en verde.
- Lo que los artículos dicen de las otras herramientas, sus estrellas y los issues de Claude Code no se volvió a mirar: es de la fecha que cada uno
  indica.
- La v0.30.0 en Mac y Windows: compila y pasa `go vet`, pero ahí no corrió ninguna prueba.
- Un traspaso real entre dos sesiones con la 0.30.0 instalada, el llavero real de Mac y Windows, Codex con un modelo real, y una nube real.

## Detail

### Qué se corrigió

| Artículo | Qué decía | Qué dice |
|---|---|---|
| `claude-code-session-memory-tools-compared.md` | relevio no sirve fuera de Claude Code y ZCode | Codex es experimental, con sus límites |
| El mismo | Un `INDEX.md` generado, y "keeps everything in git" | El índice queda fuera de los commits; en git van los handoffs |
| `recover-deleted-claude-code-conversations.md` | El archivo cifrado siempre pide elegir una contraseña | También `setup --keychain`, y qué se pierde con la computadora |
| `continue-claude-code-session-next-day.md` | Nada sobre lo que queda corriendo | Se cierra o se anota; en Linux se nombran los procesos |

Los otros cuatro no tenían nada que corregir. Los datos se compararon con `docs/archive.md`, `docs/reference.md` y el código, no solo con el README.

### Estado que git no captura

- La carpeta principal queda en `release-0.30.0`. `articles-0.30` se trabajó en `.claude/worktrees/articles-0.30`, que queda suelto de la rama.
- Se subió como compota334, con el alias `github-compota334`. La cuenta activa de `gh` es AIDeepEconomics.
