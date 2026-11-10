-- Jerarquía: universidad > facultad > escuela
CREATE TABLE universidad (
  id BIGSERIAL PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  nombre TEXT NOT NULL,
  siglas TEXT NOT NULL DEFAULT '',
  activa BOOLEAN NOT NULL DEFAULT true,
  creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE facultad (
  id BIGSERIAL PRIMARY KEY,
  universidad_id BIGINT NOT NULL REFERENCES universidad(id),
  slug TEXT NOT NULL,
  nombre TEXT NOT NULL,
  activa BOOLEAN NOT NULL DEFAULT true,
  creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (universidad_id, slug)
);

CREATE TABLE escuela (
  id BIGSERIAL PRIMARY KEY,
  facultad_id BIGINT NOT NULL REFERENCES facultad(id),
  slug TEXT NOT NULL UNIQUE,
  nombre TEXT NOT NULL,
  dominio TEXT NOT NULL DEFAULT '',
  activa BOOLEAN NOT NULL DEFAULT true,
  creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Usuarios y permisos por ámbito
CREATE TABLE usuario (
  id BIGSERIAL PRIMARY KEY,
  correo TEXT NOT NULL UNIQUE,
  nombre TEXT NOT NULL,
  hash TEXT NOT NULL,
  activo BOOLEAN NOT NULL DEFAULT true,
  creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE rol_asignacion (
  id BIGSERIAL PRIMARY KEY,
  usuario_id BIGINT NOT NULL REFERENCES usuario(id) ON DELETE CASCADE,
  rol TEXT NOT NULL CHECK (rol IN ('superadmin','admin','editor')),
  ambito_tipo TEXT NOT NULL CHECK (ambito_tipo IN ('universidad','facultad','escuela')),
  ambito_id BIGINT NOT NULL,
  UNIQUE (usuario_id, rol, ambito_tipo, ambito_id)
);

-- Contenido por clave y ámbito (JSON validado por esquema) con historial
CREATE TABLE contenido (
  ambito_tipo TEXT NOT NULL CHECK (ambito_tipo IN ('universidad','facultad','escuela')),
  ambito_id BIGINT NOT NULL,
  clave TEXT NOT NULL,
  datos JSONB NOT NULL,
  version INT NOT NULL DEFAULT 1,
  actualizado_por BIGINT REFERENCES usuario(id),
  actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (ambito_tipo, ambito_id, clave)
);

CREATE TABLE contenido_version (
  id BIGSERIAL PRIMARY KEY,
  ambito_tipo TEXT NOT NULL,
  ambito_id BIGINT NOT NULL,
  clave TEXT NOT NULL,
  version INT NOT NULL,
  datos JSONB NOT NULL,
  autor_id BIGINT REFERENCES usuario(id),
  creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (ambito_tipo, ambito_id, clave, version)
);
