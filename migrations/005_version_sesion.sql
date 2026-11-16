-- Versión de sesión: cada token lleva el número vigente de su cuenta. Cambiar la clave, desactivar la cuenta o cerrar
-- sesión sube el número, y los tokens con un número anterior dejan de valer. Sustituye a la comparación por fechas
-- (token_valido_desde), que fallaba cuando todo ocurría dentro del mismo segundo. La columna antigua se deja sin uso.
ALTER TABLE usuario ADD COLUMN sesion_version INTEGER NOT NULL DEFAULT 0;
