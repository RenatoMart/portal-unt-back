# Desplegar el backend en Railway

El repositorio ya trae lo necesario: `Dockerfile`, `railway.json` (usa el Dockerfile y vigila `/health`) y
`docker-entrypoint.sh`. Un solo servicio sirve la API, el panel (`/panel/`) y los archivos subidos (`/media/`).

## 1. Crear el servicio
1. Railway → **New Project → Deploy from GitHub repo** → `portal-unt-back`.
2. **Settings → Networking → Generate Domain**. Railway inyecta `PORT`; no hay que definirlo.

## 2. Volumen para los archivos subidos (obligatorio)
El disco de Railway se borra en cada despliegue. Sin volumen se pierden las imágenes y PDF subidos desde el panel.

- Servicio → **Volumes → New Volume** → *Mount path*: `/data`

El contenedor arranca, entrega `/data` al usuario sin privilegios `app` y sigue como él (nunca corre como root).
Si el volumen está vacío, repone solo los archivos iniciales de `seed/uploads/` (logos, portada, PDF).
En el mismo volumen se guardan las copias del perfil público (`/data/perfiles`): al despertar, el sitio recibe su perfil al instante aunque la base todavía esté despertando.

## 3. Variables (Service → Variables)
| Variable | Valor |
|---|---|
| `DATABASE_URL` | La cadena de Neon (la misma del `.env` local) |
| `DB_SCHEMA` | `portal` |
| `JWT_SECRET` | Uno **nuevo** para producción: `openssl rand -base64 48` |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | Cuenta del superadministrador (solo se crea si no existe) |
| `COOKIE_SECURE` | `true` |
| `HSTS` | `true` |
| `TRUST_PROXY` | `true` (Railway pone un proxy delante; así el límite de intentos ve la IP real) |
| `CLIENT_IP_HEADER` | Opcional. Solo si en los registros la IP de `seguridad: login correcto ip="…"` no es la del visitante: poner la cabecera donde Railway entrega la IP real (p. ej. `X-Real-IP`) |
| `CORS_ORIGINS` | Dirección del sitio público, p. ej. `https://informatica.unitru.edu.pe` |
| `SITE_ORIGINS` | La misma dirección del sitio (vista previa del panel) |

No se definen: `PORT`, `UPLOAD_DIR`, `SEED_FILE`, `UPLOADS_SEED_DIR` (ya vienen en la imagen).
Los secretos van **solo** en Railway; el archivo `.env` no se sube al repositorio.

Las escuelas nuevas no necesitan tocar `CORS_ORIGINS`: su dirección se registra en la Consola
(«Conectar el sitio») y el backend la acepta sola.

## 4. Comprobar
- `https://<dominio>/health` → `{"ok":true}`
- `https://<dominio>/panel/` → pantalla de inicio de sesión
- `https://<dominio>/api/v1/public/escuelas/informatica/perfil` → JSON del sitio

## 5. Conectar el sitio (repositorio informatica-web)
En el hosting del sitio (variables de compilación):

```
VITE_API_URL=https://<dominio-de-railway>
VITE_ESCUELA_SLUG=informatica
VITE_PANEL_ORIGINS=https://<dominio-de-railway>
```

Y en GitHub → Settings → Secrets and variables → Actions → **Variables** del repo del sitio:
`API_URL=https://<dominio-de-railway>` y `ESCUELA_SLUG=informatica` (para el respaldo automático).

## Suspender el servicio cuando no hay visitas (opcional)
Servicio → **Settings → Deploy → Serverless** (activar). Railway lo duerme tras ~10 minutos sin tráfico de
salida y lo despierta con la siguiente visita (la primera tarda unos segundos; el sitio muestra su respaldo mientras).
Requiere `DB_MIN_CONNS=0` (valor por defecto): con conexiones abiertas a la base el servicio nunca duerme.
Un panel abierto en un navegador mantiene el servicio despierto (conexión en tiempo real).

## Notas
- **Una sola instancia.** La caché, los límites de intentos y el tiempo real viven en memoria: no subir réplicas.
- **Respaldos.** La base está en Neon (activar sus copias); el volumen `/data` conviene respaldarlo desde Railway.
- Al arrancar se aplican solas las migraciones pendientes.
