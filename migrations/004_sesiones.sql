-- Las sesiones (JWT) iniciadas antes de esta fecha dejan de valer: se actualiza al cambiar la contraseña o el rol.
ALTER TABLE usuario ADD COLUMN token_valido_desde TIMESTAMPTZ NOT NULL DEFAULT now();
