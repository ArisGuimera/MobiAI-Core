package i18n

func init() {
	registerES(map[string]string{
		// ── internal/cmd/brain.go ────────────────────────────────────────────
		// root + brainCommonFlags
		"Per-project memory for mobile agents": "Memoria por proyecto para agentes mobile",
		"MobiAI Brain stores living per-project context: detected stack, decisions, bugfixes, testing patterns and knowledge about how the app and its services behave. Lives at <repo>/.mobiai/brain/ — separate from the CLI's global state.": "MobiAI Brain guarda contexto vivo por proyecto: stack detectado, decisiones, bugfixes, patrones de testing y conocimiento sobre cómo se comportan la app y sus servicios. Vive en <repo>/.mobiai/brain/ — separado del estado global de la CLI.",
		"project path (default: detected from cwd)": "ruta del proyecto (default: detectado desde el cwd)",

		// show
		"Print the full text of one note": "Imprime el texto completo de una nota",
		"Prints the note with the given id as Markdown. When `brain context` lists a note in its index, use this to read it if you can't open the note file directly.": "Imprime como Markdown la nota con el id dado. Cuando `brain context` lista una nota en su índice, usalo para leerla si no podés abrir el archivo de la nota.",

		// verify
		"Mark a note as checked against the current code": "Marca una nota como revisada contra el código actual",
		"Sets the note's verified date to today, after you checked that it still matches the code. Use it on notes that `brain context` or `brain review` flag with ⚠. With --files, also replaces the note's list of files.": "Pone la fecha verified de la nota en hoy, después de revisar que sigue coincidiendo con el código. Usalo en las notas que `brain context` o `brain review` marcan con ⚠. Con --files también reemplaza la lista de archivos de la nota.",
		"replace the note's files with these, comma-separated (optional)": "reemplaza los archivos de la nota por estos, separados por coma (opcional)",
		"✓ %s verified (%s)\n": "✓ %s verificada (%s)\n",
		"A file that no longer exists is not cleared by verify alone: if it moved or was deleted, update the note's list with `mobiai brain verify <id> --files <paths>`.\n\n": "Un archivo que ya no existe no se limpia solo con verify: si se movió o se borró, actualizá la lista de la nota con `mobiai brain verify <id> --files <rutas>`.\n\n",
		"\n⚠ %d note(s) may be out of date. Check them against the code, then run `mobiai brain verify <id>` (or fix or deprecate them):\n\n":                                  "\n⚠ %d nota(s) pueden estar desactualizadas. Revisalas contra el código y después corré `mobiai brain verify <id>` (o corregilas o pasalas a deprecated):\n\n",

		// hook
		"Commands called by agent hooks (internal)":                    "Comandos que llaman los hooks de los agentes (uso interno)",
		"Print the Brain notes for the file in a hook payload (stdin)": "Imprime las notas del Brain para el archivo de un payload de hook (stdin)",
		"Reads a PostToolUse hook payload (Claude Code or Cursor) on stdin and prints the hook output that hands the agent the Brain notes for that file's folder, each note once per session. Never migrates the Brain and never fails: on any problem it prints nothing.": "Lee por stdin un payload de hook PostToolUse (Claude Code o Cursor) e imprime la salida del hook que le entrega al agente las notas del Brain para la carpeta de ese archivo, cada nota una vez por sesión. Nunca migra el Brain y nunca falla: ante cualquier problema no imprime nada.",

		// relations + crash
		"ids of the notes this one replaces, comma-separated (optional)":                                                                    "ids de las notas que esta reemplaza, separados por coma (opcional)",
		"save even if a note with a similar title already exists":                                                                           "guardar aunque ya exista una nota con un título parecido",
		"crash signatures this fix solves: Crashlytics issue id, Sentry fingerprint or exception signature, comma-separated (optional)":     "firmas de los crashes que resuelve este fix: issue ID de Crashlytics, fingerprint de Sentry o firma de la excepción, separadas por coma (opcional)",
		"find bugfixes for a crash signature (Crashlytics issue id, Sentry fingerprint or exception signature); the query becomes optional": "busca bugfixes por firma de crash (issue ID de Crashlytics, fingerprint de Sentry o firma de la excepción); la consulta pasa a ser opcional",

		// until + doctor
		"<dependency>@<version>: the note holds while the project uses a lower version, comma-separated (optional)": "<dependencia>@<versión>: la nota vale mientras el proyecto use una versión menor, separadas por coma (opcional)",
		"Brain:":                             "Brain:",
		"  ⚠ could not read the Brain: %v\n": "  ⚠ no se pudo leer el Brain: %v\n",
		"  ✓ every until condition can be checked":                                     "  ✓ todas las condiciones until se pueden verificar",
		"  ⚠ %d until condition(s) can't be checked and will never flag their note:\n": "  ⚠ %d condición(es) until no se pueden verificar y nunca van a marcar su nota:\n",

		// migrateBrain
		"⚠ Could not write the Brain's new format (%v); reading both formats.\n":                           "⚠ No se pudo escribir el formato nuevo del Brain (%v); se leen los dos formatos.\n",
		"Brain migrated to the new format: %d notes. Include .mobiai/brain/ in your next commit.\n":        "Brain migrado al formato nuevo: %d notas. Incluí .mobiai/brain/ en tu próximo commit.\n",
		"Brain migrated to the new format: 1 note. Include .mobiai/brain/ in your next commit.\n":          "Brain migrado al formato nuevo: 1 nota. Incluí .mobiai/brain/ en tu próximo commit.\n",
		"⚠ %s has unresolved merge conflicts: its notes stay in the old format until they are resolved.\n": "⚠ %s tiene conflictos de merge sin resolver: sus notas siguen en el formato viejo hasta que se resuelvan.\n",

		// init
		"Initialize .mobiai/brain in the current project":     "Inicializa .mobiai/brain en el proyecto actual",
		"⚠ %s (using %s)\n":                                   "⚠ %s (usando %s)\n",
		"Detected project: %s\n":                              "Proyecto detectado: %s\n",
		"✓ created %s\n":                                      "✓ creado %s\n",
		"= %s already exists (not overwritten)\n":             "= %s ya existe (no se sobrescribe)\n",
		"✓ memories initialized: %s\n":                        "✓ memorias inicializadas: %s\n",
		"= memories already exist (not overwritten)":          "= memorias ya existentes (no se sobrescriben)",
		"Next step: `mobiai brain scan` to detect the stack.": "Siguiente paso: `mobiai brain scan` para detectar el stack.",

		// scan
		"Scan the project and detect the mobile stack": "Escanea el proyecto y detecta el stack mobile",
		"Scanning %s ...\n":                            "Escaneando %s ...\n",
		"✓ scan saved to %s\n":                         "✓ scan guardado en %s\n",

		// context
		"Print the Brain's Markdown context (config + scan + memories)": "Imprime el contexto Markdown del Brain (config + scan + memorias)",
		"Prints the Brain context as Markdown. Without flags, dumps everything. With --section, --platform, --status or --area, filters memory entries so only what's relevant appears (useful as the brain grows).": "Imprime el contexto del Brain como Markdown. Sin flags, vuelca todo. Con --section, --platform, --status o --area filtra entradas de las memorias para que solo aparezca lo relevante (útil cuando el brain crece).",
		"limit sections to render (stack,rules,decisions,bugfixes,testing,knowledge,releases,warnings; integrations = knowledge). Repeatable or comma-separated.":                                                    "limita las secciones a renderizar (stack,rules,decisions,bugfixes,testing,knowledge,releases,warnings; integrations = knowledge). Repetible o coma-separado.",
		"filter entries by platform (android|ios|shared|kmp|flutter|react-native)":                                                                                                                                   "filtra entradas por platform (android|ios|shared|kmp|flutter|react-native)",
		"filter entries by status (active|temporary|deprecated)":                                                                                                                                                     "filtra entradas por status (active|temporary|deprecated)",
		"filter entries whose area contains this string (substring)":                                                                                                                                                 "filtra entradas cuyo area contenga este string (substring)",

		// search
		"Free-text search across Brain memories": "Busca texto libre en las memorias del Brain",
		"Performs a case-insensitive match against the title and body of each memory entry. The --platform/--status/--area flags filter results with AND semantics.": "Hace match case-insensitive sobre el título y el cuerpo de cada entrada de las memorias. Los flags --platform/--status/--area filtran los resultados con semántica AND.",
		"limit to entries with this platform":              "limita a entradas con este platform",
		"limit to entries with this status":                "limita a entradas con este status",
		"limit to entries whose area contains this string": "limita a entradas cuya area contenga este string",
		"No results for %q.\n":                             "Sin resultados para %q.\n",
		"%d result(s) for %q:\n\n":                         "%d resultado(s) para %q:\n\n",

		// review
		"List temporary entries whose review_after has passed": "Lista entradas temporales cuyo review_after ya pasó",
		"Walks the memories and shows entries with status: temporary whose review_after <= today. Designed to keep temporary workarounds from drifting into permanence by inertia. By default exits with status 1 if there are overdue entries (useful as a CI / pre-commit gate); pass --no-fail to only report. With --include-no-date it also lists temporary entries without a review_after assigned.": "Recorre las memorias y muestra las entradas con status: temporary cuyo review_after <= hoy. Pensado para evitar que workarounds temporales se vuelvan permanentes por inercia. Por defecto sale con exit 1 si hay vencidas (útil como gate en CI / pre-commit); usá --no-fail para que solo informe. Con --include-no-date también lista las temporary sin review_after asignado.",
		"also list temporary entries without review_after (printed under a separate heading)": "también lista entradas temporary sin review_after (sección aparte en la salida)",
		"always exit 0, even if there are overdue entries (informational mode)":               "siempre exit 0, incluso si hay entradas vencidas (modo solo-informativo)",
		"✓ No overdue temporary entries.":                                                     "✓ No hay entradas temporales vencidas.",
		"⚠ %d overdue temporary entry(ies):\n\n":                                              "⚠ %d entrada(s) temporal(es) vencida(s):\n\n",
		"✓ No overdue entries.":                                                               "✓ No hay entradas vencidas.",
		"\n%d temporary entry(ies) without review_after:\n\n":                                 "\n%d entrada(s) temporal(es) sin review_after:\n\n",
		"    review_after: %s (overdue by %s)\n":                                              "    review_after: %s (vencido hace %s)\n",

		// promote
		"Change the status of an existing entry": "Cambia el status de una entrada existente",
		"Updates the status: of the entry with the given id (active|temporary|deprecated). Designed as the wrap-up flow after `brain review`: once you no longer need a temporary entry, promote it to active (it became permanent) or deprecated (no longer applies). Optionally also updates review_after in the same call, or removes it with --clear-review-after.": "Actualiza el status: de la entrada con el id dado (active|temporary|deprecated). Pensado como flujo de cierre tras `brain review`: cuando ya no necesitás una entrada temporary, la promovés a active (se volvió definitiva) o deprecated (ya no aplica). Opcionalmente también actualiza review_after en la misma llamada, o lo elimina con --clear-review-after.",
		"new status: active|temporary|deprecated (required)":          "nuevo status: active|temporary|deprecated (requerido)",
		"also update review_after to this YYYY-MM-DD date (optional)": "actualizar también review_after a esta fecha YYYY-MM-DD (opcional)",
		"remove review_after (incompatible with --review-after)":      "eliminar review_after (incompatible con --review-after)",

		// bump
		"Extend the review_after of an existing entry": "Extiende review_after de una entrada existente",
		"Updates review_after of the entry with the given id, without touching status. Useful after `brain review` when a temporary entry is still valid and you want to extend its review deadline. For status changes use `promote`.": "Actualiza review_after de la entrada con el id dado, sin tocar status. Útil tras `brain review` cuando una entrada temporary sigue siendo válida y querés extender su plazo de revisión. Para cambios de status usá `promote`.",
		"new YYYY-MM-DD date for review_after (required)": "nueva fecha YYYY-MM-DD para review_after (requerido)",

		// doBrainUpdate
		"✓ %s updated (%s)\n": "✓ %s actualizada (%s)\n",

		// save
		"Save an entry into the Brain's memories": "Guardar una entrada en las memorias del Brain",
		"Writes a structured entry as its own note file under .mobiai/brain/memories/<section>/. Requires the Brain to be initialized in the project (run `mobiai brain init` first).": "Escribe una entrada estructurada como su propio archivo de nota en .mobiai/brain/memories/<sección>/. Requiere que el Brain esté inicializado en el proyecto (corré `mobiai brain init` primero).",
		"Save an architecture decision":                   "Guardar una decisión de arquitectura",
		"Save a bugfix or workaround":                     "Guardar un bugfix o workaround",
		"Save a reusable testing pattern":                 "Guardar un patrón de testing reusable",
		"Save how the app or an external service behaves": "Guardar cómo se comporta la app o un servicio externo",
		"Saves knowledge about how the app and the services it talks to behave: happy paths of the flows, server answers and error codes, SDK and third-party behavior. Save only what you can't learn by reading the code: \"the server returns 409 when the order is closed\" belongs here; \"function X does Y\" does not.": "Guarda conocimiento sobre cómo se comportan la app y los servicios con los que habla: happy paths de los flujos, respuestas y códigos de error del servidor, comportamiento de SDKs y de terceros. Guardá solo lo que no se ve leyendo el código: \"el servidor devuelve 409 si el pedido está cerrado\" va; \"la función X hace Y\" no va.",
		"short entry title (required)":                           "título corto de la entrada (requerido)",
		"android|ios|shared|kmp|flutter|react-native (optional)": "android|ios|shared|kmp|flutter|react-native (opcional)",
		"project area (free-form, optional)":                     "área del proyecto (libre, opcional)",
		"active|temporary|deprecated":                            "active|temporary|deprecated",
		"YYYY-MM-DD date to review (optional)":                   "fecha YYYY-MM-DD para revisar (opcional)",
		"Markdown body (if omitted, read from stdin)":            "cuerpo Markdown (si se omite, se lee de stdin)",
		"related files, comma-separated (optional)":              "archivos relacionados, separados por coma (opcional)",
		"✓ saved to %s\n  id: %s\n":                              "✓ guardado en %s\n  id: %s\n",

		// mcp
		"Start an MCP server that exposes the Brain as tools": "Arranca un servidor MCP que expone el Brain como tools",
		"Starts an MCP (Model Context Protocol) server that exposes the Brain's operations (context, search, scan, save) as tools the agent can invoke directly. Communicates over stdio — designed for an MCP client (Claude Code, Cursor, Copilot CLI, etc.) to launch it as a subprocess. See brain/MCP-SETUP.md.": "Arranca un servidor MCP (Model Context Protocol) que expone las operaciones del Brain (context, search, scan, save) como tools que el agente puede invocar directamente. Comunica por stdio — pensado para que un cliente MCP (Claude Code, Cursor, Copilot CLI, etc.) lo lance como subproceso. Ver brain/MCP-SETUP.md.",

		// install-mcp
		"Register the Brain MCP server in AI clients (Claude Code, Cursor)": "Registra el server MCP de Brain en clientes IA (Claude Code, Cursor)",
		"Adds the `mobiai-brain` server to each supported AI client's config, preserving the rest of the file. By default detects which clients are present (presence of ~/.claude or ~/.cursor); use --client to force a single one. Idempotent: re-running it with the same config is a no-op. Use --dry-run to preview without touching files, or --uninstall to remove the registration.": "Añade el server `mobiai-brain` al config de cada cliente IA soportado, preservando el resto del archivo. Por defecto detecta los clientes presentes (presencia de ~/.claude o ~/.cursor); con --client podés forzar uno solo. Idempotente: re-correrlo con la misma config no hace nada. Usá --dry-run para previsualizar sin tocar archivos, o --uninstall para quitar el registro.",
		"clients to register: claude|cursor (repeatable or comma-separated; default: all detected)": "clientes a registrar: claude|cursor (repetible o coma-separado; default: todos los detectados)",
		"show which files would be touched without writing anything":                                "muestra qué archivos se tocarían sin escribir nada",
		"remove the registration instead of creating it":                                            "elimina el registro en lugar de crearlo",
		"path to the mobiai binary to register (default: the binary in use)":                        "ruta al binario mobiai a registrar (default: el binario en uso)",

		// printInstallResults
		"Done. Restart the client for changes to take effect.": "Listo. Reiniciá el cliente para que tome efecto.",
		"Done. Restart the client so it loads the MCP server.": "Listo. Reiniciá el cliente para que cargue el server MCP.",
	})
}
