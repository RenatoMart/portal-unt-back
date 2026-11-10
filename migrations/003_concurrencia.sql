-- Control de concurrencia optimista: cada edición declara la versión que vio; si otra persona guardó antes, se rechaza.
ALTER TABLE docente ADD COLUMN version INT NOT NULL DEFAULT 1;
ALTER TABLE docente ADD COLUMN actualizado_por BIGINT REFERENCES usuario(id);
ALTER TABLE noticia ADD COLUMN version INT NOT NULL DEFAULT 1;
ALTER TABLE noticia ADD COLUMN actualizado_por BIGINT REFERENCES usuario(id);
