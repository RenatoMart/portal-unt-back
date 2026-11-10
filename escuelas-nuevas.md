# Cómo agregar una escuela nueva al portal UNT

Este backend (y su panel) sirve a **todas** las páginas web de la UNT. No se crea un backend por escuela: se registra la escuela aquí y se conecta su sitio.

## Cómo encajan las piezas

```
Backend Go + panel (UN solo servidor, UNA base de datos)
  universidad → facultades → escuelas
        ▲            ▲             ▲
        │            │             │
   sitio de      sitio de      sitio de      (un sitio por escuela: copia de la plantilla)
  informatica   agroindustrial     …
```

- Cada sitio le pide su contenido a `GET /api/v1/public/escuelas/{identificador}/perfil`.
- Lo que se guarda en el panel aparece en el sitio al instante, sin volver a publicarlo.
- Si el backend no responde, el sitio muestra lo que trae su carpeta `profiles/` (respaldo).
- Solo hay que volver a publicar el sitio cuando cambia el **diseño o el código** de la plantilla, no el contenido.

## Pasos para una escuela nueva (ej. Agroindustrial)

### 1. Crear el sitio desde la plantilla
1. Copia el repo de la plantilla (`informatica-web`) a un repo nuevo.
2. Deja `profiles/escuela/` **en blanco**, con la estructura de `profiles/_template/`. Si quedan datos de Informática, se verían en el sitio de la nueva escuela mientras no se llene su contenido.

### 2. Crear la escuela en la consola
1. Entra al panel con la cuenta de **superadministrador** (`/panel/`): llegas a la **Consola**.
2. **Nueva escuela** → elige la facultad (o crea una nueva), escribe el nombre y confirma el **identificador** (solo minúsculas, números y guiones; ej. `agroindustrial`). El identificador no se cambia después.

### 3. Conectar el sitio al backend
En la tarjeta de la escuela, botón con ícono de enchufe (**Conectar el sitio**):

1. Copia las líneas que muestra al archivo `.env` del sitio:
   ```
   VITE_API_URL=https://<dirección-del-backend>
   VITE_ESCUELA_SLUG=agroindustrial
   VITE_PANEL_ORIGINS=https://<dirección-del-backend>
   ```
2. Escribe en el mismo cuadro la **dirección donde se publicará el sitio** (ej. `https://agroindustrial.unitru.edu.pe`, sin ruta) y guarda. Con eso el backend autoriza a ese sitio a conectarse (CORS) y a mostrarse en la vista previa del panel. **No hace falta editar el `.env` del backend ni reiniciarlo.**
   - Solo se aceptan direcciones `https://`; `http://` únicamente para `localhost` (desarrollo).

### 4. Crear la cuenta de la escuela
Consola → **Cuentas** → **Nueva cuenta**: nombre, correo, contraseña inicial (mínimo 12 caracteres), rol (Editor o Administrador) y dónde trabaja (esa escuela o toda su facultad). Esa cuenta solo verá lo suyo.

### 5. Llenar el contenido
Consola → **Entrar a la escuela** (o entrar con la cuenta de la escuela). Todo se edita en el panel: contenido del sitio, docentes, noticias, plan de estudios, archivos.

### 6. Publicar el sitio
Compila (`npm run build`) y publica el sitio en su hosting/dominio (cualquier hosting estático que sirva `index.html` para rutas desconocidas; debe permitir ser incrustado por el panel, sin `X-Frame-Options: DENY`).

## Qué configuración del backend sigue siendo global
Archivo `.env` del backend (no por escuela): `DATABASE_URL`, `JWT_SECRET`, `COOKIE_SECURE=true` en producción, `TRUST_PROXY` si hay proxy inverso, `SESSION_*`. Ver `.env.example`. `CORS_ORIGINS` y `SITE_ORIGINS` quedan para orígenes fijos (p. ej. desarrollo); los sitios de las escuelas se autorizan solos con la dirección registrada.

## Antes de producción
- Dominio propio del backend (ej. `api.unitru.edu.pe`) con HTTPS.
- Respaldo periódico de la base de datos.
- Revisar que las cuentas de prueba no existan y que `ADMIN_*`/`SUPERADMIN_*` del `.env` tengan contraseñas robustas.
- `go test -race ./...`, `gosec ./...` y `govulncheck ./...` limpios (ver `CLAUDE.md`).
