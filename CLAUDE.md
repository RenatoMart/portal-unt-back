# CLAUDE.md — portal-unt-back (API Go + panel React)

Backend Go (`cmd/server`, `internal/*`) y panel único (`panel/`, embebido en el binario). Sitio: `/home/renatomr/WebstormProjects/informatica-web`.

## Comandos
- Go no está en el PATH: `export PATH=$HOME/sdk/go1.27.0/bin:$HOME/go/bin:$PATH`.
- `go test -race ./...`, `gosec ./...`, `govulncheck ./...` — deben quedar limpios antes de dar algo por terminado.
- Panel: `cd panel && npx tsc --noEmit && npx vite build`; luego `go build -o bin/server ./cmd/server` y reiniciar (matar el pid que escucha :8080; las credenciales están en `.env`, no imprimirlas).

## Reglas de seguridad INNEGOCIABLES (AppSec / OWASP Top 10, Zero Trust)
Aplicar en TODO código nuevo (backend y frontend). Origen: auditoría pedida por el usuario.
1. **Frontend limpio:** nada de usuarios, claves, roles, secretos ni tokens en JS/TS, JSON estáticos ni variables `VITE_*`. Prohibido guardar tokens/JWT en `localStorage`/`sessionStorage`. Los permisos se validan SIEMPRE en el servidor (ocultar un menú no es seguridad). Llamadas con `credentials: 'include'`.
2. **Sesión:** JWT solo en cookie `HttpOnly`, `Secure`, `SameSite`, `Path=/`, expiración corta; nunca en el body. Middleware que valida firma (solo HS256, rechazar `alg:none`), `exp`, y pone `user_id` y rol en `r.Context()`. CSRF en métodos no seguros.
3. **Autorización por objeto (IDOR/BOLA):** todo endpoint con id verifica que el recurso pertenezca al ámbito del usuario autenticado (`permitir`/`permitirEscuela`); rutas de administración general con `soloSuperadmin`.
4. **SQL:** solo consultas parametrizadas (`$1`); nada de `fmt.Sprintf`/concatenación con datos del usuario (si hay un nombre de tabla, sale de una lista fija y lleva `#nosec` justificado).
5. **DTOs estrictos:** entrada/salida separadas del modelo de BD; `httpx.Decode` rechaza campos desconocidos (anti mass assignment); `json:"-"` en hashes y datos internos; `http.MaxBytesReader` en bodies.
6. **Errores:** nunca devolver `err.Error()` crudo de BD/sistema al cliente (usar `a.fallo`, que traduce); registrar el detalle en el log.
7. **Cripto:** bcrypt coste ≥ 12 (`auth.CosteBcrypt`), contraseñas ≥ 12 caracteres; secretos solo desde `os.Getenv`/`.env` (documentar en `.env.example`), nunca hardcodeados.
8. **Servidor:** `http.Server` con `ReadTimeout`, `ReadHeaderTimeout`, `WriteTimeout`, `IdleTimeout`; sin data races (usar `sync.Mutex`/`memo.Cache`); CORS con lista blanca estricta (nunca `*` con credenciales); CSP y cabeceras de seguridad.
9. **Auditoría de acciones sensibles** con `auditar(...)`; invalidar sesiones al cambiar clave/rol (`token_valido_desde`).
10. Verificación final: `go test -race ./...`, `gosec ./...`, `govulncheck ./...`.

## Convenciones del panel
- Paleta del sitio únicamente (primary #12377B, gold #E6AD09, gold-deep #C49308, gold-bright #FDF107, ink #1E1A17, graphite #373435, success #0C8F3D, danger #D82610, blanco y grises Tailwind); títulos Roboto Slab, texto Arial.
- Superadmin: entra a su propia **Consola** (`/consola`, `ConsolaLayout`) con todas las escuelas por facultad y las cuentas; desde ahí «entra» a una escuela (panel normal + barra «Superadmin · Volver a la consola»).

## Despliegue (Railway)
- Guía: `DESPLIEGUE-RAILWAY.md`. `railway.json` usa el `Dockerfile`; healthcheck en `/health`; volumen en `/data`.
- `docker-entrypoint.sh` arranca como root solo para dar permisos al volumen y baja a `app` con `su-exec`.
- `seed/uploads/` son copias de los archivos iniciales (nombre = id en la tabla `media`); al arrancar se reponen los que falten (`UPLOADS_SEED_DIR`).
- Consultas de contacto: los cambios de estado van siempre por `contacto.CambiarEstado` (transiciones atómicas); el panel repite el mismo mapa en `panel/src/pages/Consultas.tsx`.

## Convención de commits
Se usa **Conventional Commits**, en español y a nombre único del autor (sin líneas `Co-Authored-By`).

- Formato: `tipo(ámbito): resumen` — en imperativo, minúscula inicial, sin punto final, máximo ~72 caracteres.
- Tipos: `feat` (función nueva), `fix` (corrección), `perf` (rendimiento), `refactor`, `style` (formato), `docs`, `test`, `build` (Docker, dependencias, compilados), `ci` (GitHub Actions), `chore` (mantenimiento).
- Ámbito: el módulo tocado (`contacto`, `perfil`, `panel`, `auth`, `noticias`, `railway`…).
- **Un commit = un cambio lógico.** No mezclar una función nueva con formato o documentación ajena.
- Cada commit debe compilar y pasar las comprobaciones del proyecto.
- El cuerpo (opcional, tras una línea en blanco) explica el **porqué**, no el cómo.
- Cambios incompatibles: `tipo(ámbito)!: …` y una línea `BREAKING CHANGE: …` en el cuerpo.
- No reescribir el historial ya subido (`push --force`) salvo acuerdo expreso.

Ejemplos: `feat(contacto): validar las transiciones de estado`, `fix(auth): renovar la sesión al cambiar la clave`, `docs: guía de despliegue en Railway`.

## Sesión e intentos de acceso (decisiones)
- Freno de login: 10/5 min por IP, 5/15 min por **cuenta+IP** y 60/h por cuenta sumando todas las IP. No volver a un freno bajo solo por cuenta: permite que un tercero bloquee al dueño.
- Las sesiones se invalidan con un **número de versión por cuenta** (`usuario.sesion_version`, claim `ver` del token): cerrar sesión (`auth.CerrarSesiones`), cambiar la clave o desactivar la cuenta lo suben, y un token solo vale si lleva el número vigente. No volver a compararlas por fechas: con segundos enteros fallaba cuando todo ocurría en el mismo segundo.
- En el panel, dentro de una escuela NO hay botones Escuela/Facultad/Universidad: se trabaja sobre la escuela, y el contenido compartido (facultad, universidad) se entra con el enlace «Editar contenido compartido» (`components/SelectorAmbito.tsx`), que avisa de que afecta a otras escuelas.
- Las noticias públicas se sirven desde `a.publicas` (60 s) y se vacían al invalidar; toda ruta pública nueva que lea la base debe cachearse igual.
- Perfil público (`internal/perfil`): caché en memoria + copia en disco (`PERFIL_CACHE_DIR`, por defecto `perfiles/` junto a `UPLOAD_DIR`; en Railway `/data/perfiles`). Tras un reinicio, las copias se sirven al instante (sin esperar a la base) y se rearman por detrás. La invalidación es **por ámbito**: tras escribir, usar `a.invalidarEscuela(id)` o `a.invalidarAmbito(amb)` (escuela → solo esa; facultad → sus escuelas; universidad → todas). `a.invalidar()` (todo) queda solo para cambios de jerarquía. El precalentamiento arma hasta 4 escuelas a la vez.
- `origenDeSitio` solo admite `dominio[:puerto]` (acaba en la cabecera CSP). La IP del visitante sale de `httpx.IP` (`TRUST_PROXY`, `CLIENT_IP_HEADER`).
- Los esquemas pueden marcar en qué nivel se edita cada campo con `"x-ambito": ["escuela"]` o `["universidad"]` (ver `identidad.json`). El editor del panel solo muestra los campos del nivel en que se trabaja y, dentro de una escuela, avisa de los que define la universidad. Un campo sin `x-ambito` aparece en todos los niveles. Al agregar contenido que viene de la universidad o la facultad, márcalo así para no mezclarlo con el de la escuela.
