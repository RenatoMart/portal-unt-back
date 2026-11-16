import { useSesion } from './sesion';

/** El panel se está usando en la máquina de desarrollo (no en un servidor publicado). */
export const enLocal = ['localhost', '127.0.0.1'].includes(window.location.hostname);

const CLAVE_LOCAL = 'portal_site_url_local';
const SITIO_CONFIG = ((import.meta.env.VITE_SITE_URL as string | undefined) ?? '').replace(/\/$/, '');

const leerLocal = (): string => {
  try { return localStorage.getItem(CLAVE_LOCAL) ?? ''; } catch { return ''; }
};

/** Guarda la dirección elegida a mano con el engranaje (solo en desarrollo). */
export function guardarSitioLocal(url: string): void {
  try { localStorage.setItem(CLAVE_LOCAL, url); } catch { /* sin almacenamiento */ }
}

/**
 * Deja la dirección como «https://dominio» o devuelve '' si no sirve. Un nombre suelto (p. ej. «inf.unitru.edu.pe»,
 * como lo dejaba la carga inicial de datos) se toma como https; cualquier otro esquema se descarta.
 */
export function normalizarSitio(v: string | undefined | null): string {
  const t = (v ?? '').trim();
  if (!t) return '';
  try {
    const u = new URL(/^[a-z][a-z0-9+.-]*:\/\//i.test(t) ? t : `https://${t}`);
    if ((u.protocol !== 'https:' && u.protocol !== 'http:') || !u.hostname.includes('.') && u.hostname !== 'localhost') return '';
    return u.origin;
  } catch {
    return '';
  }
}

/**
 * Dirección del sitio público de la escuela activa. Sale de la dirección registrada en la Consola
 * («Conectar el sitio»). Solo en desarrollo, si no hay ninguna, se usa el sitio local.
 * Devuelve '' cuando la escuela todavía no tiene sitio conectado.
 */
export function useSitio(): string {
  const { escuelaDominio } = useSesion();
  const registrada = normalizarSitio(escuelaDominio);
  if (registrada) return registrada;
  const configurada = normalizarSitio(SITIO_CONFIG);
  if (configurada) return configurada;
  return enLocal ? (normalizarSitio(leerLocal()) || 'http://localhost:5173') : '';
}
