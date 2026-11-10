/**
 * Caché en el navegador (patrón «mostrar lo que ya tengo y actualizar en segundo plano»):
 * al volver a una pantalla se pinta al instante lo último que se vio, y se revalida con el servidor.
 * Cualquier escritura (guardar, crear, eliminar) vacía todo, para no mostrar datos viejos.
 */
const almacen = new Map<string, unknown>();
export const leerCache = <T,>(clave?: string): T | undefined => (clave ? (almacen.get(clave) as T | undefined) : undefined);
export const guardarCache = (clave: string, valor: unknown) => { almacen.set(clave, valor); };
export const vaciarCache = () => { almacen.clear(); };
