package handoff

import (
	"fmt"
	"os"
	"strings"
)

// language is the one the panel is drawn in. Everything else relevio prints is for an
// agent, which puts it in the user's own; the panel has nobody in between.
type language string

const (
	english language = "en"
	spanish language = "es"
)

// computerLanguage is what the system is set to, for a panel nobody wrote yet.
func computerLanguage() language {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := os.Getenv(name); value != "" {
			if strings.HasPrefix(value, "es") {
				return spanish
			}
			return english
		}
	}
	return english
}

// say is a text of the program in that language. The English one is its name.
func (in language) say(format string, args ...any) string {
	if in == spanish {
		if other, known := inSpanish[format]; known {
			format = other
		}
	}
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}

// inSpanish is checked by a test against every text that goes through say.
var inSpanish = map[string]string{
	"Now": "Ahora", "What is on": "Qué tengo", "What's new": "Novedades",
	"In this project": "En este proyecto", "For you to do": "Tenés que hacer", "What to say": "Qué decir", "relevio %s": "relevio %s",
	"Waiting for you": "Te espera a vos", "Working": "Trabajando", "Open work": "Trabajo abierto", "Finished since yesterday": "Terminado desde ayer", "Computer": "Computadora",
	"nothing waits for you": "nada te espera", "nobody is working now": "nadie está trabajando ahora", "nothing is open": "no hay nada abierto", "nothing yet": "nada todavía",
	"the main branch is not set. Say \"set the main branch\"":                             "falta decir cuál es la rama principal. Decí \"configurá la rama principal\"",
	"the main branch is set to %s, which is not a branch. Say \"set the main branch\"":    "la rama principal configurada es %s, que no es una rama. Decí \"configurá la rama principal\"",
	"%s could not be read whole, something may be missing. Say \"look at the team mode\"": "%s no se pudo leer entero, puede faltar algo. Decí \"mirá el modo equipo\"",
	"%s has something to correct. Say \"look at the team mode\"":                          "%s tiene algo para corregir. Decí \"mirá el modo equipo\"",
	"not readable on this system":                                                         "no se puede leer en este sistema",
	"Yes":                                                                                 "Sí", "No": "No", "What you recommend": "Lo que recomendás", "In my own words": "Con mis palabras", "About \"%s\": ": "Sobre \"%s\": ",
	"I recommend: %s": "Recomiendo: %s", "in charge": "a cargo", "session %s": "sesión %s",
	"%d commit(s)": "%d commit(s)", "%d%%, plugged in": "%d%%, enchufada", "%d%%, on battery": "%d%%, a batería", "battery": "batería", "processor": "procesador", "memory free": "memoria libre", "disk free": "disco libre",
	"%d more": "%d más", "%d more, done": "%d más, listos", "See %d more": "Ver %d más", "See less": "Ver menos",
	"Question %d of %d": "Pregunta %d de %d", "answered: %d": "contestadas: %d", "recommended": "recomendada", "The message box took nothing: answer first what Claude Code is asking. Your answers are still here.": "La caja de mensaje no los tomó: contestá primero lo que pregunta Claude Code. Tus respuestas siguen acá.",
	"next →": "siguiente →", "← back": "← anterior",
	"yes to all I recommend (%d)": "sí a todo lo recomendado (%d)", "what I recommend for the others (%d)": "lo recomendado en las que faltan (%d)",
	"put my answers in the message (%d)": "pasar mis respuestas al mensaje (%d)", "another view": "otra vista",
	"measured now": "medido recién", "notes from %s ago": "notas de hace %s", "just now": "recién", "%d min": "%d min", "%d h": "%d h", "%d days": "%d días",

	"Handing over": "Pase de sesión", "Encrypted copy": "Copia cifrada", "Working alone": "Trabajar solo", "Team mode": "Modo equipo",
	"on. Before you close a session say \"write the handoff\"": "prendido. Antes de cerrar decí \"escribí el handoff\"",
	"on, with 1 session kept":                                  "prendido, con 1 sesión guardada",
	"on, with %d sessions kept":                                "prendido, con %d sesiones guardadas",
	"The encrypted copy of your conversations needs attention. Say \"look at the encrypted copy\"": "La copia cifrada de tus conversaciones necesita atención. Decí \"mirá la copia cifrada\"",
	"on, %d Claude Code conversations, here and elsewhere. Nothing to do":                          "prendida, %d conversaciones de Claude Code, acá y afuera. Nada que hacer",
	"on, %d Claude Code conversations, only on this computer. Say \"keep a copy elsewhere\"":       "prendida, %d conversaciones de Claude Code, solo en esta computadora. Decí \"guardá una copia afuera\"",
	"turned off. Say \"turn the encrypted copy back on\"":                                          "apagada. Decí \"volvé a prender la copia cifrada\"",
	"off: nothing is encrypted yet. Say \"set up the encrypted copy\"":                             "apagada: todavía no hay nada cifrado. Decí \"configurá la copia cifrada\"",
	"on for every session of this project, 12 hours each time":                                     "prendido para todas las sesiones de este proyecto, 12 horas cada vez",
	"when you leave, say \"I'm leaving, go on alone\"":                                             "cuando te vayas, decí \"me voy, seguí solo\"",
	"%s could not be read": "%s no se pudo leer", "on, in %s": "prendido, en %s",
	"for several agents in one project. Say \"turn on team mode\"": "para varios agentes en un proyecto. Decí \"prendé el modo equipo\"",
	"RECOMMENDED here: %s. Say \"turn on team mode\"":              "RECOMENDADO acá: %s. Decí \"prendé el modo equipo\"",
	"%d sessions are open": "hay %d sesiones abiertas", "%d branches have open work from this week": "%d ramas tienen trabajo abierto de esta semana",
	"%s is in git and no longer updated. Do you want to go on publishing it, or remove it?": "%s está en git y ya no se actualiza. ¿Lo seguimos publicando o lo sacamos?",
}
