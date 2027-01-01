# State
<!-- relevio:state v1. Only what is true now, and only the session in charge writes here. How it works: relevio-state.sh -h -->

## Now

Updated: 2027-01-01
Project: relevio hace que el trabajo con agentes siga de una sesión a la otra. Qué es y cómo se usa: `README.md`
Goal: una 0.34.0 de seguridad y confianza antes de difundir o de sumar el panel. Publicada la 0.33.0
In charge: 01-01-27 relevio 0340 tres ataques y el relevo (claude --resume 922afeb0-5f5c-49fc-b983-33f68c143b8e)
Read first: 2027-01-01_relevio-0340-tres-ataques-y-el-relevo.md
Taken in: b7a4f7319bde8603f6e2318cf7dfd15d7fa7b3e5, 2027-01-01_relevio-idiomas-confianza-y-seguridad.md@7d955cae6a7b, 2027-01-01_relevio-0340-tres-ataques-y-el-relevo.md@3b84f4d93405

## Open work

| ID | What | Owner | Branch | Next step | Due | Read |
|---|---|---|---|---|---|---|
| R-27 | La 0.34.0: preguntar antes de cambiar ajustes, límite para trabajar solo, control de lo ajeno, e instalar y desinstalar sin tocar lo de otros | quien tenga el mando | trust | Los tres controles a lo último (`ae9fabb..9386688`), y un cuarto ataque, solo al relevo de noche. Está lista cuando vuelve sin críticas ni graves | - | 2027-01-01_relevio-0340-tres-ataques-y-el-relevo.md |
| R-30 | Publicar la 0.34.0 | quien tenga el mando | trust | Después de R-27 y con OK de NICO: versión, programas, sumas, los tres controles y las noticias | - | 2027-01-01_relevio-idiomas-confianza-y-seguridad.md |
| R-31 | Proteger el repo: reglas para `main` y versiones inmutables | quien tenga el mando | - | Pedir el OK. NICO confirma la verificación en dos pasos | - | 2027-01-01_relevio-idiomas-confianza-y-seguridad.md |
| R-32 | Difundir: dev.to, awesome-claude-code y Hacker News | NICO, con textos del agente | - | Después de la 0.34.0 | - | 2027-01-01_relevio-idiomas-confianza-y-seguridad.md |
| R-23 | Presentar relevio por lo que resuelve, con todo el sitio en ocho idiomas (portada, índice y once artículos), y lo que leen los buscadores y los agentes de IA | quien tenga el mando | positioning | PR a main. NICO decide el merge. Después, cambiar la descripción y los temas del repo en GitHub, y subir la imagen a mano | - | - |
| R-25 | Entrar al directorio de plugins de Claude. Primero, retirar el envío viejo de julio y usar "Validate" en el portal, que no envía nada | quien tenga el mando | directory | Subir la rama al PR 40. Después, NICO abre el portal | - | - |
| R-21 | Codex y ZCode: probarlos de verdad y achicar lo que falta ahí; un modo básico para cualquier agente con AGENTS.md | nadie | - | Codex primero. Diseño en el handoff | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-34 | Que ninguna sesión se dé por cerrada con algo suyo corriendo, tampoco de sus subagentes: comprobarlo en el último paso del cierre, con el usuario presente | quien tenga el mando | trust | Sumarlo a la 0.34.0, antes del cuarto ataque | - | 2027-01-01_relevio-0340-tres-ataques-y-el-relevo.md |
| R-16 | Avisar antes de borrar algo que el proyecto usa, `relevio check` para el CI, e índice publicado en todo el equipo | nadie | - | Diseño en la sección 4 del blueprint | - | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| R-02 | Panel en el chat y al costado, con datos medidos | quien tenga el mando | panel | Hecho, revisado y subido. Traerle la 0.33.0. Falta que NICO lo pruebe. Iría en la 0.34.0 | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-03 | Sueño chico: rescatar pendientes, marcar contradicciones y podar, solo con handoffs nuevos | orquestador | - | Después de R-02 | - | - |
| R-04 | Línea de la computadora en macOS y Windows | nadie | - | Ver qué se puede leer sin permisos de administrador | - | - |
| R-05 | GIF nuevo del README: la bienvenida y el modo equipo | NICO | - | Abrir `claude` una vez en `tools/demo/shop-api`; después `tools/demo/make-gif.sh` | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-06 | Probar de verdad el trabajo solo: una noche, y un pase entre dos orquestadores | NICO | - | En otro proyecto, con un relevio viejo, la sesión nueva quedó atada a la que cerraba. Probarlo con la 0.34.0 | - | 2027-01-01_relevio-0340-tres-ataques-y-el-relevo.md |
| R-11 | Cerrar la etapa 0: una sesión larga con subagentes de varios modelos que llegue al 80% | nadie | - | Esta llegó al 70% con porcentajes sin saltos, y subagentes de un solo modelo | - | - |

## Waiting for the user

| ID | Question | Recommended | Meanwhile | Since |
|---|---|---|---|---|
| R-33 | ¿Unimos en un solo lugar dónde se guarda que el usuario se fue? Hoy son dos, el repo y la carpeta de Claude | Decidirlo antes de publicar: después hay que convertir lo de quien ya la usa | Quedan los dos, y andan | 2027-01-01 |
| R-18 | ¿Agrego un comando `/relevio`, además de poder preguntar "¿qué es relevio?"? | Sí | Sin comando | 2026-12-31 |
| R-19 | ¿Te gusta el panel, probado con datos reales? ¿Se abre solo cuando hay un orquestador? | Sí a todo | Está en la rama panel | 2026-12-31 |
| R-22 | ¿Alguien que hable chino, japonés, coreano, ruso o ucraniano puede leer su traducción? | Sí, antes de difundirla | Revisadas por otro agente, no por una persona | 2026-12-31 |
| R-28 | ¿Cuándo sube el agente los handoffs a internet? | Guarda siempre; sube solo a ramas propias, y para la principal o un repo público pregunta una vez | Sube con el trabajo, como hoy | 2027-01-01 |
| R-29 | ¿El mensaje principal empieza por los chats que se borran a los 30 días? | Sí, con la memoria compartida en segundo lugar | Queda como está en el PR 40 | 2027-01-01 |
| R-24 | ¿Hacemos que un equipo comparta conversaciones cifradas? Hoy no existe: `pull` se niega si la computadora ya tiene su archivo | Sí, eligiendo cuál y para quién, nunca todas solas | El sitio dice que no se comparten | 2026-12-31 |
| R-26 | ¿Cambio el nombre "modo equipo"? Confunde: "equipo" suena a personas y es de agentes | Sí, "modo orquestador", en la 0.34.0 junto con el panel | La página ya lo separa y lo aclara | 2026-12-31 |
| R-07 | ¿Borro las 44 ramas de GitHub que ya están en main? | Sí: no se pierde ningún cambio. Quedarían main, positioning, panel y ci-probe, que tiene 2 commits propios | Quedan | 2026-12-30 |
| R-08 | Un proyecto sin remoto y con varias ramas propone como principal la rama en la que uno está, aunque exista `main`. ¿Tomo `main`? | Sí | Queda como está | 2026-12-30 |

## In force

| What | Since | Source |
|---|---|---|
| relevio se presenta como memoria compartida, y no como un framework. La primera frase habla del problema que resuelve, y no solo de equipos de agentes | 2026-12-31 | NICO: "relevio es mucho mas de lo que la pagina dice y su descripcion es muy pobre. arregla eso" |
| La seguridad y la confianza van antes que el panel y que difundir. relevio pregunta antes de cambiar ajustes | 2027-01-01 | A "¿Empiezo por una versión dedicada a seguridad y confianza?", NICO: "Sí, con subagentes" |
| Un idioma en el sitio es todo el sitio en ese idioma: el selector lleva a la misma página, y sin una traducción no se publica | 2026-12-31 | NICO: "si cmabio a espa;o me lleva a la pagina de incio en espa;ol. esto e smuy poco profesional" |
| El panel usa piezas de tamaño fijo, con estilo de cajas, y se conecta a datos medidos | 2026-12-31 | NICO: "Sí, piezas fijas", "b- cajas." y "Sí, conectalo" |
| No se publica, mergea ni abre un PR sin el OK de NICO, versión por versión | 2026-12-30 | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| NICO actualiza relevio en sus proyectos, uno por uno. Desde acá no se tocan | 2026-12-31 | NICO: "yo los actualizare por mi cuneta uuno por uno" |
| Usar la nube de GitHub lo mínimo posible, y no relanzar corridas sin preguntar | 2026-12-30 | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| Todo código nuevo pasa los tres controles, también el de los subagentes, y la revisión de código la hace alguien que no escribió el código | 2027-01-01 | NICO: "recuerda simrpe que todo lo codeado nuevo debe pasar los 3 gates" y "hacé la revisión independiente antes de publicar" |
| El estado tiene que estar al día y no contradecirse. No hay un tope de tamaño | 2026-12-31 | NICO: "el problema no es que sea largo, el problmea es que tenga informacion vieja o contradictoria" |
| relevio comprueba y anota, y no lanza ni vigila agentes | 2026-12-30 | NICO: "si a todo lo que propone.s" |
| El relevio básico no cambia: el agéntico se prende por proyecto | 2026-12-30 | NICO: "tal vez dejar el relvio basico y una opcion para el relvio agentico" |
| El nombre con fecha se pone recién al cerrar, sin agentes, tareas ni reloj, y con el handoff hecho | 2026-12-31 | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| Bienvenida y panel van dentro del chat, sin página ni localhost | 2026-12-31 | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
