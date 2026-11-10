# Seguridad del portal (backend Go + panel)

Resumen de cómo está protegido y cómo verificarlo. Ver `.env.example` para la configuración.

## Sesión
- Cookie `portal_sid`: **HttpOnly**, **Secure** (`COOKIE_SECURE`, true por defecto), **SameSite=Strict**, `Path=/`.
  JavaScript no puede leerla; el panel **no guarda ningún token** en `localStorage`/`sessionStorage`.
- JWT HS256 firmado con `JWT_SECRET` (≥ 32 caracteres, solo de entorno). Se valida algoritmo (rechaza `none`),
  emisor, audiencia y vencimiento. Vence tras 30 min sin actividad (se renueva con el uso) y a las 12 h como tope.
- Se revoca una sesión al cambiar la contraseña o el rol de la cuenta (`usuario.token_valido_desde`).
- **CSRF**: las peticiones que modifican datos exigen `X-CSRF-Token` (HMAC de la sesión, que el panel guarda solo en
  memoria) y que `Origin`/`Sec-Fetch-Site` sean del propio panel.

## Backend
- Autorización por objeto: cada endpoint carga el recurso y comprueba el ámbito del usuario antes de leer o escribir.
- Cuerpos JSON estrictos (`DisallowUnknownFields`, tope de 2 MB): no se puede inyectar `role`, `escuelaId`, etc.
- bcrypt coste 12 (se renueva el hash al iniciar sesión), contraseñas de ≥ 12 caracteres, tiempo constante al
  no existir la cuenta, límite por IP (10/5 min) y por cuenta (5 fallos/15 min).
- `X-Forwarded-For` solo se usa con `TRUST_PROXY=true` (y se toma la entrada del proxy).
- CORS: lista blanca exacta (sin `*`), solo para la API pública y sin credenciales. La API del panel es de mismo origen.
- Cabeceras: CSP (`frame-ancestors 'none'`, scripts solo propios), `X-Frame-Options: DENY`, `nosniff`, `Referrer-Policy`,
  `Permissions-Policy`, HSTS (`HSTS=true` cuando se sirva por HTTPS).
- Servidor HTTP con `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` y `MaxHeaderBytes`.
- Errores al cliente genéricos; el detalle solo va al registro del servidor.
- Eventos de seguridad (login fallido/bloqueado, CSRF rechazado) quedan en el registro, sin claves ni tokens.

## Verificación
```bash
go test -race ./...
gosec ./...
govulncheck ./...
cd panel && npm audit --omit=dev
```
El `go.mod` fija `toolchain go1.27.3` (corrige vulnerabilidades de la biblioteca estándar de Go 1.27.0/1.27.2).

## Pendiente / recomendaciones de despliegue
- Servir SIEMPRE por HTTPS (proxy inverso) y activar `HSTS=true`; con proxy delante, `TRUST_PROXY=true`.
- El panel carga la tipografía desde Google Fonts (permitido en la CSP): para un entorno cerrado, autoalojar las fuentes.
- La caché de respuestas del panel y los límites de intentos viven en memoria: con varias instancias del servidor
  habría que compartirlos (Redis) o desactivar la caché.
- Rotar `JWT_SECRET` invalida todas las sesiones.
