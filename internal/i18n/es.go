package i18n

// es holds the Spanish translations, keyed by the English message.
var es = map[string]string{
	// main.go
	"Git was not found. Install it (on Windows, Git for Windows: https://git-scm.com/download/win) and reopen Hiedra.": "No se encuentra git. Instálalo (en Windows, Git for Windows: https://git-scm.com/download/win) y vuelve a abrir Hiedra.",

	// app.go
	"repository %s is not open": "el repositorio %s no está abierto",
	"Open repository":           "Abrir repositorio",

	// session_remote.go
	"HEAD is detached: check out a branch first": "HEAD está separado: haz checkout de una rama primero",

	// session_worktree.go
	"no unstaged changes to discard in %s": "no hay cambios sin stage que descartar en %s",
	"the commit summary cannot be empty":   "el resumen del commit no puede estar vacío",

	// cli.go
	"the terminal command is only installed this way on macOS": "el comando de terminal solo se instala así en macOS",
	"%s already exists and is not a link; remove it first":     "%s ya existe y no es un enlace; bórralo primero",
	"Hiedra wants to install the 'hiedra' terminal command.":   "Hiedra quiere instalar el comando de terminal 'hiedra'.",
	"could not install the terminal command: %s":               "no se pudo instalar el comando de terminal: %s",

	// update.go
	"could not check for the latest version: %w":                   "no se pudo consultar la última versión: %w",
	"This is a development build (wails3 dev).":                    "Es una versión de desarrollo (wails3 dev).",
	"Version %s has no download for %s/%s yet.":                    "La versión %s aún no tiene descarga para %s/%s.",
	"The release has no %s to verify the download.":                "La versión no trae %s para verificar la descarga.",
	"Cannot replace the current installation: %v":                  "No se puede reemplazar la instalación actual: %v",
	"there is no pending update":                                   "no hay ninguna actualización pendiente",
	"download failed: %w":                                          "descarga fallida: %w",
	"download of %s failed: %w":                                    "descarga de %s fallida: %w",
	"could not install: %w":                                        "no se pudo instalar: %w",
	"Hiedra was updated but could not restart (open it again): %w": "Hiedra se ha actualizado, pero no se pudo reiniciar (ábrela de nuevo): %w",

	// internal/git/repo.go
	"%s is not a git repository: %w": "%s no es un repositorio git: %w",
	"\n… (%d more bytes)":            "\n… (%d bytes más)",

	// internal/git/ops.go
	"stash %s no longer exists": "el stash %s ya no existe",
	"unknown reset mode %q":     "modo de reset desconocido %q",

	// internal/git/config.go
	"invalid config scope: %q":    "ámbito de configuración no válido: %q",
	"the key name is missing":     "falta el nombre de la clave",
	"unknown config operation %q": "operación de configuración desconocida %q",

	// internal/git/conflict.go
	"%s has no conflicts":             "%s no tiene conflictos",
	"unknown side: %q":                "lado desconocido: %q",
	"path outside the repository: %s": "ruta fuera del repositorio: %s",

	// internal/update/update.go
	"unexpected response from GitHub: %w": "respuesta inesperada de GitHub: %w",
	"invalid version: %q":                 "versión no válida: %q",
	"GET %s: response too large":          "GET %s: respuesta demasiado grande",
	"%s does not match %s: the download is corrupt or has been tampered with": "%s no coincide con %s: descarga corrupta o manipulada",
	"%s is not listed in %s":                                    "%s no aparece en %s",
	"Hiedra is not running from an .app bundle":                 "Hiedra no se está ejecutando desde un paquete .app",
	"the release .zip does not contain exactly one .app bundle": "el .zip de la release no contiene un único paquete .app",
	"invalid path in the .zip: %s":                              "ruta no válida en el .zip: %s",
}
