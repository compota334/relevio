# State
<!-- relevio:state v1. Only what is true now, and only the session in charge writes here. How it works: relevio-state.sh -h -->

## Now

Updated: 2026-12-31
Project: relevio hace que el trabajo con agentes siga de una sesión a la otra. Qué es y cómo se usa: `README.md`
Goal: el modo agéntico, un paso por vez. Publicada la 0.31.0
In charge: 31-12-26 relevio modo agentico y state (claude --resume a05337c1-b59c-4ec7-9772-75ad9b5e5aa9)
Read first: 2026-12-31_relevio-modo-agentico-y-state.md
Taken in: d3b8d3692ae20510d4b6619a61065221020b928a

## Open work

| ID | What | Owner | Branch | Next step | Due | Read |
|---|---|---|---|---|---|---|
| R-01 | Estado del proyecto en `docs/STATE.md`, comprobado al abrir y al cerrar | orquestador | agentic-state | Corregir los cuatro bloqueantes de la última revisión (A a D), después E y F | - | 2026-12-31_relevio-modo-agentico-y-state.md |
| R-02 | Panel: el estado y git contestan "¿cómo va todo?" en el chat | orquestador | - | Después de R-01, sobre `relevio-recap.sh` | - | - |
| R-03 | Sueño chico: rescatar pendientes, marcar contradicciones y podar, solo con handoffs nuevos | orquestador | - | Después de R-02 | - | - |
| R-04 | Línea de la computadora en macOS y Windows | nadie | - | Ver qué se puede leer sin permisos de administrador | - | - |
| R-05 | Regrabar el GIF del README | NICO | - | Abrir `claude` una vez en `tools/demo/shop-api`; después `tools/demo/make-gif.sh` | - | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| R-06 | Probar de verdad el trabajo solo: una noche, y un pase entre dos orquestadores | NICO | - | Usarlo en un proyecto y contar qué pasó | - | - |
| R-10 | Rotar la clave de API de Twilio que quedó a la vista el 30 de diciembre | NICO | - | Cambiarla en la cuenta de Twilio | - | - |
| R-11 | Cerrar la etapa 0: una sesión larga con subagentes de varios modelos que llegue al 80% | nadie | - | Esta llegó al 70% con porcentajes sin saltos, y subagentes de un solo modelo | - | - |

## Waiting for the user

| ID | Question | Recommended | Meanwhile | Since |
|---|---|---|---|---|
| R-07 | ¿Borro las ramas y carpetas de trabajo ya mergeadas? | Sí, mostrando la lista antes | Quedan | 2026-12-30 |
| R-08 | Un proyecto sin remoto y con varias ramas propone como principal la rama en la que uno está, aunque exista `main`. ¿Tomo `main`? | Sí | Queda como está | 2026-12-30 |
| R-09 | ¿Saco del README "What the methodology makes your agent do"? | Sí, repite otras partes | Queda | 2026-12-30 |

## In force

| What | Since | Source |
|---|---|---|
| No se publica, mergea ni abre un PR sin el OK de NICO, versión por versión | 2026-12-30 | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| NICO actualiza relevio en sus proyectos, uno por uno. Desde acá no se tocan | 2026-12-31 | NICO: "yo los actualizare por mi cuneta uuno por uno" |
| Usar la nube de GitHub lo mínimo posible, y no relanzar corridas sin preguntar | 2026-12-30 | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| Antes de pedir el OK pasan los tres controles, y la revisión de código la hace alguien que no escribió el código | 2026-12-31 | NICO: "paso los 3 gates?" y "hacé la revisión independiente antes de publicar" |
| El estado tiene que estar al día y no contradecirse. No hay un tope de tamaño | 2026-12-31 | NICO: "el problema no es que sea largo, el problmea es que tenga informacion vieja o contradictoria" |
| relevio comprueba y anota, y no lanza ni vigila agentes | 2026-12-30 | NICO: "si a todo lo que propone.s" |
| El relevio básico no cambia: el agéntico se prende por proyecto | 2026-12-30 | NICO: "tal vez dejar el relvio basico y una opcion para el relvio agentico" |
