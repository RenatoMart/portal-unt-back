import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';
import { api, fijarCsrf, onNoAutorizado, type NodoUniversidad, type TipoAmbito, type Usuario } from './api';
import { vaciarCache } from './cache';

export interface AmbitoEditable { tipo: TipoAmbito; id: number; nombre: string; editable: boolean }

interface Sesion {
  usuario: Usuario | null;
  cargando: boolean;
  iniciar: (correo: string, clave: string) => Promise<void>;
  salir: () => void;
  arbol: NodoUniversidad[];
  escuelaId: number | null;
  escuelaSlug: string;
  escuelaNombre: string;
  escuelaDominio: string;
  elegirEscuela: (id: number) => void;
  /** Vuelve a pedir la jerarquía (tras crear o renombrar escuelas). */
  recargarArbol: () => Promise<void>;
  /** Ámbitos donde se puede editar, de la escuela hacia arriba (escuela, facultad, universidad). */
  ambitos: AmbitoEditable[];
}

const Ctx = createContext<Sesion>(null as never);
export const useSesion = () => useContext(Ctx);
const ESC_KEY = 'portal_escuela';

export function SesionProvider({ children }: { children: ReactNode }) {
  const [usuario, setUsuario] = useState<Usuario | null>(null);
  const [cargando, setCargando] = useState(true); // al abrir se pregunta al servidor si la cookie de sesión sigue vigente
  const [arbol, setArbol] = useState<NodoUniversidad[]>([]);
  const [escuelaId, setEscuelaId] = useState<number | null>(Number(localStorage.getItem(ESC_KEY)) || null);

  // La dirección del sitio de la escuela activa alimenta «Ver el sitio» y la vista previa.
  const dominioActivo = arbol.flatMap((u) => u.facultades.flatMap((f) => f.escuelas)).find((e) => e.id === escuelaId)?.dominio ?? '';
  useEffect(() => {
    try { if (dominioActivo) localStorage.setItem('portal_site_url', dominioActivo); else localStorage.removeItem('portal_site_url'); } catch { /* sin almacenamiento */ }
  }, [dominioActivo]);

  const salir = useCallback(() => {
    fijarCsrf('');
    vaciarCache();
    setUsuario(null);
    setArbol([]);
  }, []);
  /** Cierra la sesión también en el servidor (borra la cookie). */
  const cerrarSesion = useCallback(() => {
    api.post('/auth/logout').catch(() => {}).finally(salir);
  }, [salir]);

  useEffect(() => onNoAutorizado(salir), [salir]);

  const cargar = useCallback(async () => {
    const [u, a] = await Promise.all([api.get<Usuario & { csrf: string }>('/me'), api.get<NodoUniversidad[]>('/arbol')]);
    fijarCsrf(u.csrf);
    setUsuario(u);
    setArbol(a);
    const todas = a.flatMap((x) => x.facultades.flatMap((f) => f.escuelas));
    setEscuelaId((actual) => (todas.some((e) => e.id === actual) ? actual : todas[0]?.id ?? null));
    return u;
  }, []);

  useEffect(() => {
    cargar().catch(salir).finally(() => setCargando(false));
  }, [cargar, salir]);

  const iniciar = async (correo: string, clave: string) => {
    const r = await api.post<{ csrf: string }>('/auth/login', { correo, clave }); // el servidor deja la cookie HttpOnly
    fijarCsrf(r.csrf);
    const u = await cargar();
    // Cada ingreso del superadministrador empieza en su consola (aunque la última vez haya quedado dentro de una escuela).
    if (u.roles?.some((x) => x.rol === 'superadmin')) window.location.hash = '#/consola';
  };

  const recargarArbol = useCallback(async () => { vaciarCache(); await cargar(); }, [cargar]);

  const elegirEscuela = (id: number) => {
    localStorage.setItem(ESC_KEY, String(id));
    setEscuelaId(id);
  };

  const valor = useMemo<Sesion>(() => {
    let escuelaSlug = '', escuelaNombre = '', escuelaDominio = '';
    const ambitos: AmbitoEditable[] = [];
    for (const u of arbol) {
      for (const f of u.facultades) {
        const e = f.escuelas.find((x) => x.id === escuelaId);
        if (e) {
          escuelaSlug = e.slug;
          escuelaNombre = e.nombre;
          escuelaDominio = e.dominio ?? '';
          ambitos.push({ tipo: 'escuela', id: e.id, nombre: e.nombre, editable: e.editable });
          ambitos.push({ tipo: 'facultad', id: f.id, nombre: f.nombre, editable: f.editable });
          ambitos.push({ tipo: 'universidad', id: u.id, nombre: u.nombre, editable: u.editable });
        }
      }
    }
    return { usuario, cargando, iniciar, salir: cerrarSesion, arbol, escuelaId, escuelaSlug, escuelaNombre, escuelaDominio, elegirEscuela, recargarArbol, ambitos };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [usuario, cargando, arbol, escuelaId, cerrarSesion, recargarArbol]);

  return <Ctx.Provider value={valor}>{children}</Ctx.Provider>;
}
