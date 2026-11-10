-- Biblioteca de archivos (imágenes y PDFs). Las URLs se guardan donde se usan.
CREATE TABLE media (
  id BIGSERIAL PRIMARY KEY,
  ambito_tipo TEXT NOT NULL CHECK (ambito_tipo IN ('universidad','facultad','escuela')),
  ambito_id BIGINT NOT NULL,
  nombre_original TEXT NOT NULL,
  mime TEXT NOT NULL,
  extension TEXT NOT NULL,
  tamano BIGINT NOT NULL,
  ancho INT,
  alto INT,
  subido_por BIGINT REFERENCES usuario(id),
  creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX media_ambito_idx ON media (ambito_tipo, ambito_id);

CREATE TABLE docente (
  id BIGSERIAL PRIMARY KEY,
  escuela_id BIGINT NOT NULL REFERENCES escuela(id),
  nombre TEXT NOT NULL,
  grado TEXT NOT NULL DEFAULT '',
  departamento TEXT NOT NULL DEFAULT '',
  curso_principal TEXT NOT NULL DEFAULT '',
  condicion TEXT CHECK (condicion IN ('Nombrado','Contratado')),
  es_investigador BOOLEAN NOT NULL DEFAULT false,
  categoria_renacyt TEXT,
  foto_url TEXT,
  foto_posicion TEXT,
  orden INT NOT NULL DEFAULT 0,
  publicado BOOLEAN NOT NULL DEFAULT true,
  creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
  actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT renacyt_solo_investigador CHECK (es_investigador OR categoria_renacyt IS NULL)
);
CREATE INDEX docente_escuela_idx ON docente (escuela_id, orden);

CREATE TABLE docente_especialidad (
  docente_id BIGINT NOT NULL REFERENCES docente(id) ON DELETE CASCADE,
  orden INT NOT NULL,
  especialidad TEXT NOT NULL,
  PRIMARY KEY (docente_id, orden)
);

CREATE TABLE noticia (
  id BIGSERIAL PRIMARY KEY,
  escuela_id BIGINT NOT NULL REFERENCES escuela(id),
  titulo TEXT NOT NULL,
  resumen TEXT NOT NULL DEFAULT '',
  contenido TEXT NOT NULL DEFAULT '',
  categoria TEXT NOT NULL DEFAULT '',
  color TEXT NOT NULL DEFAULT 'primary' CHECK (color IN ('primary','gold','ink')),
  imagen_url TEXT,
  enlace TEXT NOT NULL DEFAULT '',
  fecha DATE NOT NULL DEFAULT CURRENT_DATE,
  publicada BOOLEAN NOT NULL DEFAULT false,
  creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
  actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX noticia_escuela_idx ON noticia (escuela_id, fecha DESC);

CREATE TABLE plan_estudios (
  id BIGSERIAL PRIMARY KEY,
  escuela_id BIGINT NOT NULL REFERENCES escuela(id),
  anio INT NOT NULL,
  version TEXT NOT NULL DEFAULT '1.0',
  nombre TEXT NOT NULL DEFAULT '',
  vigente BOOLEAN NOT NULL DEFAULT false,
  pdf_url TEXT,
  creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (escuela_id, anio, version)
);
CREATE UNIQUE INDEX plan_vigente_unico ON plan_estudios (escuela_id) WHERE vigente;

CREATE TABLE curso (
  id BIGSERIAL PRIMARY KEY,
  plan_id BIGINT NOT NULL REFERENCES plan_estudios(id) ON DELETE CASCADE,
  codigo TEXT NOT NULL,
  nombre TEXT NOT NULL,
  area TEXT NOT NULL CHECK (area IN ('general','especifico','especialidad')),
  creditos INT NOT NULL CHECK (creditos >= 0),
  horas_teoria INT NOT NULL DEFAULT 0,
  horas_practica INT NOT NULL DEFAULT 0,
  ciclo INT NOT NULL CHECK (ciclo BETWEEN 1 AND 14),
  electivo BOOLEAN NOT NULL DEFAULT false,
  descripcion TEXT NOT NULL DEFAULT '',
  UNIQUE (plan_id, codigo)
);

CREATE TABLE prerrequisito (
  curso_id BIGINT NOT NULL REFERENCES curso(id) ON DELETE CASCADE,
  requerido_id BIGINT NOT NULL REFERENCES curso(id) ON DELETE CASCADE,
  PRIMARY KEY (curso_id, requerido_id),
  CHECK (curso_id <> requerido_id)
);

CREATE TABLE consulta_contacto (
  id BIGSERIAL PRIMARY KEY,
  escuela_id BIGINT NOT NULL REFERENCES escuela(id),
  nombre TEXT NOT NULL,
  correo TEXT NOT NULL,
  asunto TEXT NOT NULL DEFAULT '',
  mensaje TEXT NOT NULL,
  estado TEXT NOT NULL DEFAULT 'recibida' CHECK (estado IN ('recibida','en_atencion','atendida','descartada')),
  respuesta TEXT NOT NULL DEFAULT '',
  creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
  actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX consulta_escuela_idx ON consulta_contacto (escuela_id, creado_en DESC);
