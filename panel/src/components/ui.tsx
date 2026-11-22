import { createContext, useCallback, useContext, useEffect, useRef, useState, type ButtonHTMLAttributes, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { AlertTriangle, CheckCircle2, Loader2, X, XCircle, type LucideIcon } from 'lucide-react';
import { guardarCache, leerCache } from '../lib/cache';

// ───────── Botones ─────────
type Variante = 'primario' | 'secundario' | 'peligro' | 'fantasma';
const estilos: Record<Variante, string> = {
  primario: 'bg-primary text-white shadow-sm hover:bg-primary/90',
  secundario: 'bg-white text-primary ring-1 ring-inset ring-gray-300 hover:bg-gray-50 hover:ring-gray-400',
  peligro: 'bg-danger text-white shadow-sm hover:bg-danger/90',
  fantasma: 'text-graphite hover:bg-gray-100',
};

export function Boton({
  variante = 'primario', tamano = 'md', cargando = false, className = '', disabled, children, ...p
}: ButtonHTMLAttributes<HTMLButtonElement> & { variante?: Variante; tamano?: 'sm' | 'md'; cargando?: boolean }) {
  return (
    <button
      type="button"
      {...p}
      disabled={disabled || cargando}
      className={`inline-flex items-center justify-center gap-2 rounded-xl font-semibold transition duration-150 active:scale-[0.98] disabled:pointer-events-none disabled:opacity-50 ${tamano === 'sm' ? 'px-3 py-1.5 text-[13px]' : 'px-4 py-2.5 text-sm'} ${estilos[variante]} ${className}`}
    >
      {cargando && <Loader2 className="h-4 w-4 animate-spin" aria-hidden="true" />}
      {children}
    </button>
  );
}

// ───────── Formularios ─────────
export const claseInput =
  'w-full rounded-xl border border-gray-300 bg-white px-3.5 py-2.5 text-sm text-ink placeholder:text-gray-400 transition-colors hover:border-gray-400 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/15';

/** Botón de icono: 44 px en pantallas táctiles, 36 px en escritorio. */
export const claseIcono =
  'inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-lg text-gray-500 transition-colors hover:bg-gray-200 hover:text-ink disabled:opacity-30 disabled:hover:bg-transparent sm:h-9 sm:w-9';

export function Campo({ etiqueta, ayuda, children, className = '' }: { etiqueta: string; ayuda?: string; children: ReactNode; className?: string }) {
  return (
    <label className={`block ${className}`}>
      <span className="mb-1.5 block text-[13px] font-semibold text-graphite">{etiqueta}</span>
      {children}
      {ayuda && <span className="mt-1.5 block text-xs text-gray-500">{ayuda}</span>}
    </label>
  );
}

// ───────── Superficies ─────────
export function Tarjeta({ children, className = '', id }: { children: ReactNode; className?: string; id?: string }) {
  return <div id={id} className={`rounded-2xl border border-gray-200 bg-white p-5 ${className}`}>{children}</div>;
}

const puntos = { gris: 'bg-gray-400', verde: 'bg-success', azul: 'bg-primary', dorado: 'bg-gold', rojo: 'bg-danger' } as const;
/** Etiqueta de estado: texto neutro (legible) y un punto de color que lleva el significado. */
export function Insignia({ children, tono = 'gris' }: { children: ReactNode; tono?: keyof typeof puntos }) {
  return (
    <span className="inline-flex items-center gap-1.5 rounded-full bg-gray-100 px-2.5 py-0.5 text-xs font-semibold text-graphite">
      <span className={`h-1.5 w-1.5 rounded-full ${puntos[tono]}`} aria-hidden="true" />
      {children}
    </span>
  );
}

/** Círculo con iniciales (no usamos fotos de personas). */
export function Avatar({ nombre, tamano = 36 }: { nombre: string; tamano?: number }) {
  const ini = nombre.replace(/^(dr|dra|mg|ing|lic|mgtr)\.?\s+/i, '').split(/\s+/).filter(Boolean).slice(0, 2).map((x) => x[0]?.toUpperCase()).join('');
  return (
    <span aria-hidden="true" style={{ width: tamano, height: tamano, fontSize: tamano * 0.38 }} className="inline-grid shrink-0 place-items-center rounded-full bg-primary/10 font-bold text-primary">{ini || '·'}</span>
  );
}

// ───────── Carga y estados ─────────
export function Esqueleto({ className = '' }: { className?: string }) {
  return <div className={`esqueleto ${className}`} aria-hidden="true" />;
}

/** Marcador de posición con la forma de una tabla: la página no «salta» al llegar los datos. */
export function EsqueletoTabla({ filas = 6 }: { filas?: number }) {
  return (
    <div role="status" aria-label="Cargando" className="overflow-hidden rounded-2xl border border-gray-200 bg-white">
      <div className="border-b border-gray-200 bg-gray-50 px-4 py-3"><Esqueleto className="h-3 w-40" /></div>
      {Array.from({ length: filas }).map((_, i) => (
        <div key={i} className="flex items-center gap-3 border-b border-gray-100 px-4 py-3.5 last:border-0">
          <Esqueleto className="h-9 w-9 !rounded-full" />
          <div className="flex-1 space-y-2"><Esqueleto className="h-3.5 w-1/3" /><Esqueleto className="h-3 w-1/2" /></div>
          <Esqueleto className="hidden h-5 w-20 !rounded-full sm:block" />
        </div>
      ))}
    </div>
  );
}

export function EsqueletoBloques({ n = 3 }: { n?: number }) {
  return (
    <div role="status" aria-label="Cargando" className="grid gap-3">
      {Array.from({ length: n }).map((_, i) => (
        <div key={i} className="rounded-2xl border border-gray-200 bg-white p-5"><Esqueleto className="mb-3 h-4 w-1/4" /><Esqueleto className="h-3 w-3/4" /></div>
      ))}
    </div>
  );
}

export function Cargando({ texto = 'Cargando…' }: { texto?: string }) {
  return (
    <div role="status" className="flex items-center justify-center gap-2 py-16 text-sm text-gray-500">
      <Loader2 className="h-4 w-4 animate-spin" aria-hidden="true" /> {texto}
    </div>
  );
}

export function ErrorCaja({ mensaje, onReintentar }: { mensaje: string; onReintentar?: () => void }) {
  return (
    <div role="alert" className="flex items-start gap-3 rounded-xl border border-danger/25 bg-danger/5 p-3.5 text-sm text-ink">
      <XCircle className="mt-0.5 h-4 w-4 shrink-0 text-danger" aria-hidden="true" />
      <span className="min-w-0 flex-1 break-words">{mensaje}</span>
      {onReintentar && <button type="button" onClick={onReintentar} className="shrink-0 font-semibold text-primary hover:underline">Reintentar</button>}
    </div>
  );
}

/** Estado vacío que explica qué hacer, no solo «no hay nada». */
export function EstadoVacio({ icono: Icono, titulo, texto, accion }: { icono: LucideIcon; titulo: string; texto?: string; accion?: ReactNode }) {
  return (
    <div className="flex flex-col items-center rounded-2xl border border-dashed border-gray-300 bg-white px-6 py-14 text-center">
      <span className="mb-4 grid h-12 w-12 place-items-center rounded-full bg-primary/10 text-primary"><Icono className="h-6 w-6" aria-hidden="true" /></span>
      <h2 className="text-lg font-bold text-primary">{titulo}</h2>
      {texto && <p className="mt-1 max-w-sm text-sm text-gray-600">{texto}</p>}
      {accion && <div className="mt-5">{accion}</div>}
    </div>
  );
}

export function Encabezado({ titulo, descripcion, acciones }: { titulo: string; descripcion?: string; acciones?: ReactNode }) {
  return (
    <div className="mb-7 flex flex-wrap items-end justify-between gap-4">
      <div className="min-w-0">
        <h1 className="text-[1.75rem] font-bold leading-tight text-primary">{titulo}</h1>
        {descripcion && <p className="mt-1.5 max-w-2xl text-sm leading-relaxed text-gray-600">{descripcion}</p>}
      </div>
      {acciones && <div className="flex flex-wrap items-center gap-2">{acciones}</div>}
    </div>
  );
}

// ───────── Ventana ─────────
export function Modal({ titulo, onCerrar, children, ancho = 'max-w-2xl' }: { titulo: string; onCerrar: () => void; children: ReactNode; ancho?: string }) {
  const caja = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const previo = document.activeElement as HTMLElement | null;
    caja.current?.focus();
    const f = (e: KeyboardEvent) => e.key === 'Escape' && onCerrar();
    window.addEventListener('keydown', f);
    return () => { window.removeEventListener('keydown', f); previo?.focus?.(); };
  }, [onCerrar]);
  return createPortal(
    <div className="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-ink/45 p-4 sm:p-10" onMouseDown={(e) => e.target === e.currentTarget && onCerrar()}>
      <div ref={caja} tabIndex={-1} role="dialog" aria-modal="true" aria-label={titulo} className={`anim-emerge w-full ${ancho} rounded-2xl bg-white shadow-xl outline-none`}>
        <div className="flex items-center justify-between gap-3 border-b border-gray-200 px-6 py-4">
          <h2 className="text-lg font-bold text-primary">{titulo}</h2>
          <button type="button" aria-label="Cerrar" onClick={onCerrar} className="grid h-8 w-8 place-items-center rounded-lg text-gray-500 transition-colors hover:bg-gray-100 hover:text-ink"><X className="h-5 w-5" /></button>
        </div>
        <div className="p-6">{children}</div>
      </div>
    </div>,
    document.body,
  );
}

// ───────── Confirmaciones (reemplazan al confirm() del navegador) ─────────
interface OpcionesConfirmar { titulo: string; texto?: ReactNode; confirmar?: string; cancelar?: string; peligro?: boolean }
const ConfirmarCtx = createContext<(o: OpcionesConfirmar) => Promise<boolean>>(async () => false);
/** `if (!(await confirmar({ titulo: '¿Eliminar…?', peligro: true }))) return;` */
export const useConfirmar = () => useContext(ConfirmarCtx);

export function ConfirmarProvider({ children }: { children: ReactNode }) {
  const [estado, setEstado] = useState<{ o: OpcionesConfirmar; res: (v: boolean) => void } | null>(null);
  const pedir = useCallback((o: OpcionesConfirmar) => new Promise<boolean>((res) => setEstado({ o, res })), []);
  const cerrar = (v: boolean) => { estado?.res(v); setEstado(null); };
  return (
    <ConfirmarCtx.Provider value={pedir}>
      {children}
      {estado && (
        <Modal titulo={estado.o.titulo} onCerrar={() => cerrar(false)} ancho="max-w-md">
          {estado.o.texto && <div className="text-sm leading-relaxed text-gray-700">{estado.o.texto}</div>}
          <div className="mt-6 flex flex-wrap justify-end gap-2">
            <Boton variante="fantasma" onClick={() => cerrar(false)}>{estado.o.cancelar ?? 'Cancelar'}</Boton>
            <Boton variante={estado.o.peligro ? 'peligro' : 'primario'} onClick={() => cerrar(true)}>{estado.o.confirmar ?? 'Aceptar'}</Boton>
          </div>
        </Modal>
      )}
    </ConfirmarCtx.Provider>
  );
}

// ───────── Avisos (toast) ─────────
interface Aviso { id: number; tipo: 'ok' | 'error'; texto: string }
const ToastCtx = createContext<(tipo: 'ok' | 'error', texto: string) => void>(() => {});
export const useAviso = () => useContext(ToastCtx);

export function AvisosProvider({ children }: { children: ReactNode }) {
  const [avisos, setAvisos] = useState<Aviso[]>([]);
  const mostrar = useCallback((tipo: 'ok' | 'error', texto: string) => {
    const id = Date.now() + Math.random();
    setAvisos((a) => [...a, { id, tipo, texto }]);
    setTimeout(() => setAvisos((a) => a.filter((x) => x.id !== id)), 4500);
  }, []);
  return (
    <ToastCtx.Provider value={mostrar}>
      {children}
      {createPortal(<div className="fixed bottom-4 right-4 z-[60] flex w-[22rem] max-w-[calc(100vw-2rem)] flex-col gap-2" aria-live="polite">
        {avisos.map((a) => (
          <div key={a.id} className="anim-emerge flex items-start gap-3 rounded-xl border border-gray-200 bg-white px-4 py-3 text-sm text-ink shadow-lg">
            {a.tipo === 'ok' ? <CheckCircle2 className="mt-0.5 h-5 w-5 shrink-0 text-success" aria-hidden="true" /> : <AlertTriangle className="mt-0.5 h-5 w-5 shrink-0 text-danger" aria-hidden="true" />}
            <span className="break-words">{a.texto}</span>
          </div>
        ))}
      </div>, document.body)}
    </ToastCtx.Provider>
  );
}

/**
 * Carga datos al montar y cuando cambian las dependencias.
 * Con `clave` (la URL de la consulta) recuerda lo último visto: al volver se pinta al instante
 * y se actualiza en segundo plano, sin esqueleto ni parpadeo.
 */
export function useCarga<T>(f: () => Promise<T>, deps: unknown[], clave?: string) {
  const [datos, setDatos] = useState<T | null>(() => leerCache<T>(clave) ?? null);
  const [error, setError] = useState('');
  const [cargando, setCargando] = useState(() => leerCache<T>(clave) === undefined);
  const [n, setN] = useState(0);
  useEffect(() => {
    let vivo = true;
    const recordado = leerCache<T>(clave);
    if (recordado !== undefined) { setDatos(recordado); setCargando(false); } else setCargando(true);
    setError('');
    f()
      .then((d) => { if (vivo) { setDatos(d); if (clave) guardarCache(clave, d); } })
      .catch((e: Error) => vivo && setError(e.message))
      .finally(() => vivo && setCargando(false));
    return () => { vivo = false; };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, n, clave]);
  return { datos, error, cargando, recargar: () => setN((x) => x + 1), setDatos };
}
