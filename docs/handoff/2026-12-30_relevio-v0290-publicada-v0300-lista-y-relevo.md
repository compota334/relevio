Session: 30-12-26 relevio v0290 publicada v0300 lista y relevo
Date: 2026-12-30
Dev: NICO
Branch: release-0.30.0
Commits: 388ddca..a824a5f
Areas: .claude-plugin, README.md, VERSION, commands, docs, hooks, install.sh, internal, scripts, templates, tests
Resume: claude --resume d0d8c6d2-7224-4110-8d16-c1ce64f0be5a
Topics: relevio, v0.29.0, v0.30.0, release, procesos, agentes, relojes, traspaso, archivo-cifrado, pull, temperatura, marketing
Summary: v0.29.0 publicada y mergeada; v0.30.0 lista en su rama, sin PR ni publicar: al cerrar, relevio nombra lo que quedó corriendo y se lo pasa a la sesión siguiente, y pull ya no se traba con un archivo que se armó solo

## Where it stands

La **v0.29.0 está publicada y mergeada** (PR 35, `5b7394d`), con los tres sistemas en verde sobre `bc12f5c`, e instalada desde cero en una carpeta
aislada. La **v0.30.0 está lista en `release-0.30.0`** (`a824a5f`), subida, con la batería en verde (919 casos en Linux) y las revisiones hechas.
Falta el OK de NICO para el PR, el release y el merge. No quedó ningún agente ni proceso corriendo, y el reloj de esta sesión se apagó al cerrar.
El próximo orquestador quedó como tarjeta en esta conversación: lo inicia NICO con un clic.

## Pending, in order

1. **OK de NICO para la v0.30.0.** Después: PR de `release-0.30.0` a `main` (dispara una sola corrida), release con los seis archivos en borrador,
   comprobarlos bajándolos, publicar y recién entonces mergear. Los archivos se arman con `tools/release/build.sh --check <carpeta>`.
2. **Preguntas para NICO:**
   a. ¿En qué proyectos actualizo relevio? Es lo más urgente: el cierre de relojes y tareas llegó en la 0.28.0 y sus proyectos están entre la 0.20.1 y
      la 0.26.0, este incluido. Hasta que se actualicen, los agentes van a seguir dejando cosas corriendo. Recomendado: en todos, con la 0.30.0.
   b. ¿El archivo se arma solo desde la instalación (`RELEVIO_ARCHIVE_AUTO`)? Recomendado: seguir apagado unos días. El tropiezo de la computadora
      nueva, que era la condición, quedó resuelto.
   c. ¿Agregamos el aviso al escribir un mensaje (UserPromptSubmit)? Contestó "si" junto con otra cosa.
   d. Proyecto sin remoto y con varias ramas: la apertura propone como principal la rama en la que uno está, aunque exista `main`. Corregirlo cambia
      una decisión anterior.
   e. ¿Borro las ramas y worktrees ya mergeados? Son ocho worktrees y más de treinta ramas.
   f. ¿Saco del README "What the methodology makes your agent do"?
   g. ¿Paso la PC al perfil equilibrado (`powerprofilesctl set balanced`)? Está en "performance" y llegó a 98 grados con varias sesiones a la vez.
3. **NICO tiene que rotar una clave de API de Twilio.** Otra sesión suya la pasa como argumento a un servidor de herramientas, y quedó a la vista en
   esta conversación.
4. **Sin NICO se puede hacer:** repasar los artículos de `site/articles` contra la 0.29.0 y la 0.30.0 (el que compara herramientas nombra versiones o
   Codex), en una rama y sin publicar.
5. **Difusión:** los textos y su handoff son locales. dev.to se pega tal cual; en los otros dos sitios escribe NICO. Hacker News espera la prueba en
   una PC con Windows real.
6. **Regrabar el GIF.** Una sola vez, NICO abre `claude` en `tools/demo/shop-api`, contesta si confía en la carpeta y sale; después
   `bash tools/demo/make-gif.sh`.
7. **Cerrar la etapa 0:** una sesión larga con subagentes de varios modelos que llegue al 80%. Esta llegó al 40%, con subagentes del mismo modelo y
   porcentajes sin saltos.

## Decided by the user

Todo de NICO, el 30 de diciembre.

- "¿Puedo publicar la v0.29.0 y mergear el PR 35 si la Mac pasa?": "si". Hecho. Vale para la 0.29.0, no para la 0.30.0.
- "¿Y si la Mac se cancela otra vez?": "no la relanzas". No hizo falta.
- Sobre GitHub: "ten cuidaod con crear CI en github [...] intenta hacer lo minimo posible usando la nuene de github para computar o inferencia". Y
  sobre quitar la corrida repetida al mergear: "Dejala así", "si no nos cobran nada dejala asi".
- Sobre los cierres: "o bien debe cerrarse toads esas cosas *incluido un reloj [...] o bien pasarselo al proximo agente para que lo controle el".
- Sobre la PC: "no quiero que la sobrecalientes... su ventilador esta un poco viejo". El reloj mide la temperatura cada vez.
- Sobre el relevo: "puedes lanzar un nuevo agente como orquetsador comunicarte con el y pasarle el control y recien luego hacer le hanodff [...]
  apagar tu depertador y cerarr tu sesion [...] asi hasta que tengamos relevio funciando como queremos acorde al plan.. recuerda el amrketing
  tambine.. y hanodofff sobre marketing van githignorados".

## Do not try again, and why

- **Lanzar el orquestador siguiente desde un turno que empezó un aviso automático.** La app lo rechaza: solo acepta el pedido en un turno que empezó
  NICO. Se deja como tarjeta (`own_initiative`), o se lanza cuando él escribe.
- **Dejar de reescribir el índice en cada conversación archivada.** Medido: 5 ms con 1.700 filas y 18 ms con 5.000, contra unos 50 ms de cifrar cada
  una. No paga el riesgo de perder lo hecho si se corta la luz.
- **Pausar las pruebas parando también el proceso que lanzó la app.** La app lo toma por terminado y falla. Se para solo el grupo hijo.
- **Listar procesos con sus argumentos.** Algunos llevan claves. relevio muestra programa, número, edad y carpeta.
- **Activar Auto-fix en los PR de este repo.** La app exige que la cuenta activa de `gh` sea la del autor, y la activa es AIDeepEconomics.
- Siguen valiendo las de los handoffs del 28 y del 29 de diciembre.

## Not verified

- La v0.30.0 en Mac y Windows: compila y pasa `go vet`, pero ahí no corrió ninguna prueba.
- La detección de procesos fuera de Linux no existe: en Mac y Windows depende de lo que escriba el agente.
- Un traspaso real entre dos sesiones con la 0.30.0 instalada. Se probó con procesos y sesiones simulados, y `relevio-header.sh` nombró una tarea real.
- El llavero real de Mac y Windows, Codex con un modelo real, y una nube real.

## Detail

### Qué cambia en la 0.30.0

| Qué | Commit | Cómo se comprobó |
|---|---|---|
| `relevio-header.sh` avisa lo que la sesión deja corriendo y `relevio-open.sh` lo muestra a la siguiente en `RUNNING` | `03a8430` | Prueba de Go y cinco casos en la batería |
| `pull` aparta un archivo que se armó solo, si sus llaves nunca salieron del llavero | `bc7ebed` | Prueba que falla sin el arreglo; lo apartado se abre |
| Una sola regla para saber si un handoff cierra una sesión | `887f72e` | Prueba nueva |
| Lo que se pidió olvidar no vuelve cuando `pull` aparta un archivo | `a824a5f` | Prueba que falla sin el arreglo |
| El traspaso de una tarea se pide con las mismas palabras al 80% y al 85% | `393dd8c` | Batería |

La 0.29.0 sumó `388ddca` y `bc12f5c`: la fecha y los mensajes de fallo salían con signos de pregunta.

### Cómo se reconoce lo que dejó una sesión

Claude Code pone `CLAUDE_CODE_SESSION_ID` en el entorno de lo que lanza, y `CLAUDE_CODE_CHILD_SESSION` solo en los comandos del agente, no en los
servidores de herramientas. La marca sigue ahí aunque el proceso quede huérfano. Una sesión abierta se reconoce por el campo `sessionId` de su
archivo; la lista `formerNames` del mismo archivo tiene otros, y tomarlos marcaba como abandonadas tareas de una sesión abierta.

### Revisiones de la 0.30.0

Revisión de errores sobre todos los commits menos el último, y seguridad, reutilización, simpleza, eficiencia y diseño sobre los tres primeros. Lo
encontrado está corregido. `a824a5f` es el arreglo de lo último que se encontró: no tuvo otra revisión, solo su prueba y la batería.

### Estado que git no captura

- Todo se subió como compota334, con el alias `github-compota334` y `GH_TOKEN` por comando. La cuenta activa de `gh` es AIDeepEconomics.
- Esta carpeta queda en `release-0.30.0`. `close-background-work` y `new-computer-pull` son pasos previos, contenidos en ella.
- El reloj de esta sesión medía la temperatura y seguía el plan. Se apaga al cerrar; el próximo orquestador pone el suyo.
- El corredor de pruebas que se pausa con el calor estaba en la carpeta temporal de esta sesión: dos procesadores, `nice`, pausa a 84 grados y sigue
  a 72.
