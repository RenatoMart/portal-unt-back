import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { ExternalLink, Monitor, Settings2, Smartphone } from 'lucide-react';
import type { PaginaPrevia } from '../lib/previa';
import { Boton, ErrorCaja, Insignia, claseInput } from './ui';

const SITIO_KEY = 'portal_site_url';
const sitioInicial = (): string => localStorage.getItem(SITIO_KEY) || (import.meta.env.VITE_SITE_URL as string | undefined) || 'http://localhost:5173';

export interface Borrador { clave: string; datos: unknown }
interface Props {
  paginas: PaginaPrevia[];
  /** Datos que se muestran en el sitio en lugar de los publicados (se reenvían al cambiar). */
  borradores: Borrador[];
  /** Cambia para pedir al sitio que vuelva a leer lo publicado. */
  recargar?: number;
  nota?: string;
  /** Ruta que se quiere ver (p. ej. al elegir otra página en el editor). */
  ruta?: string;
}

/** El sitio real dentro de un iframe, mostrando el borrador en vivo (protocolo: src/data/perfilRemoto.ts del sitio). */
export default function VistaPrevia({ paginas, borradores, recargar = 0, nota, ruta }: Props) {
  const [sitio, setSitio] = useState(sitioInicial);
  const [editando, setEditando] = useState(false);
  const [urlNueva, setUrlNueva] = useState(sitio);
  const [idx, setIdx] = useState(() => Math.max(0, paginas.findIndex((p) => p.ruta === ruta)));
  useEffect(() => {
    const i = paginas.findIndex((p) => p.ruta === ruta);
    if (i >= 0) setIdx(i);
  }, [ruta, paginas]);
  const [dispositivo, setDispositivo] = useState<'escritorio' | 'movil'>('escritorio');
  const [estado, setEstado] = useState<'conectando' | 'listo' | 'error'>('conectando');
  const marco = useRef<HTMLIFrameElement>(null);
  const caja = useRef<HTMLDivElement>(null);
  const [anchoCaja, setAnchoCaja] = useState(560);

  const pagina = paginas[Math.min(idx, paginas.length - 1)];
  const origen = useMemo(() => { try { return new URL(sitio).origin; } catch { return ''; } }, [sitio]);
  // El marco se carga una sola vez por sitio; al cambiar de página se navega dentro de él (sin recargar todo).
  const rutaInicial = useRef(pagina.ruta);
  const src = useMemo(() => {
    const [ruta, ancla] = rutaInicial.current.split('#');
    return `${origen}${ruta}${ruta.includes('?') ? '&' : '?'}preview=1${ancla ? '#' + ancla : ''}`;
  }, [origen]);
  const firma = JSON.stringify(borradores);

  useEffect(() => {
    const el = caja.current;
    if (!el) return;
    const ro = new ResizeObserver(() => setAnchoCaja(el.clientWidth));
    ro.observe(el);
    setAnchoCaja(el.clientWidth);
    return () => ro.disconnect();
  }, []);

  useEffect(() => {
    setEstado('conectando');
    const t = setTimeout(() => setEstado((e) => (e === 'conectando' ? 'error' : e)), 9000);
    return () => clearTimeout(t);
  }, [src]);

  useEffect(() => {
    const f = (e: MessageEvent) => {
      if (e.origin !== origen || e.source !== marco.current?.contentWindow) return;
      if (e.data?.fuente === 'portal-site' && e.data.tipo === 'ready') setEstado('listo');
    };
    window.addEventListener('message', f);
    return () => window.removeEventListener('message', f);
  }, [origen]);

  const enviar = useCallback((m: Record<string, unknown>) => {
    marco.current?.contentWindow?.postMessage({ fuente: 'portal-panel', ...m }, origen);
  }, [origen]);

  useEffect(() => {
    if (estado !== 'listo') return;
    const t = setTimeout(() => (JSON.parse(firma) as Borrador[]).forEach((b) => enviar({ tipo: 'borrador', clave: b.clave, datos: b.datos })), 250);
    return () => clearTimeout(t);
  }, [estado, firma, enviar]);

  const rutaMostrada = useRef(rutaInicial.current);
  useEffect(() => {
    if (estado !== 'listo' || pagina.ruta === rutaMostrada.current) return;
    rutaMostrada.current = pagina.ruta;
    enviar({ tipo: 'ir', ruta: pagina.ruta.split('#')[0] });
  }, [estado, pagina.ruta, enviar]);

  useEffect(() => {
    if (estado === 'listo' && recargar > 0) enviar({ tipo: 'recargar' });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [recargar]);

  const anchoMarco = dispositivo === 'escritorio' ? 1280 : 390;
  const escala = Math.min(1, Math.max(0.2, (anchoCaja - 24) / anchoMarco));
  const altoVisible = Math.max(440, Math.round(window.innerHeight * 0.66));

  const guardarUrl = () => {
    const limpia = urlNueva.trim().replace(/\/$/, '');
    try { new URL(limpia); } catch { return; }
    localStorage.setItem(SITIO_KEY, limpia);
    setSitio(limpia);
    setEditando(false);
  };

  return (
    <section aria-label="Vista previa del sitio" className="rounded-xl border border-gray-200 bg-white shadow-sm">
      <div className="flex flex-wrap items-center gap-2 border-b border-gray-200 px-3 py-2">
        <h2 className="text-sm font-bold text-primary">Vista previa</h2>
        {estado === 'listo' ? <Insignia tono="verde">en vivo</Insignia> : estado === 'conectando' ? <Insignia>conectando…</Insignia> : <Insignia tono="rojo">sin conexión</Insignia>}
        {paginas.length > 1 && (
          <select value={idx} onChange={(e) => setIdx(Number(e.target.value))} aria-label="Página a mostrar" className="rounded-lg border border-gray-300 bg-white px-2 py-1 text-xs font-semibold text-primary">
            {paginas.map((p, i) => <option key={p.ruta} value={i}>{p.etiqueta}</option>)}
          </select>
        )}
        <div className="ml-auto flex items-center gap-1">
          <button type="button" aria-label="Vista de escritorio" aria-pressed={dispositivo === 'escritorio'} onClick={() => setDispositivo('escritorio')} className={`rounded p-1.5 ${dispositivo === 'escritorio' ? 'bg-primary/10 text-primary' : 'text-gray-500 hover:bg-gray-100'}`}><Monitor className="h-4 w-4" /></button>
          <button type="button" aria-label="Vista de móvil" aria-pressed={dispositivo === 'movil'} onClick={() => setDispositivo('movil')} className={`rounded p-1.5 ${dispositivo === 'movil' ? 'bg-primary/10 text-primary' : 'text-gray-500 hover:bg-gray-100'}`}><Smartphone className="h-4 w-4" /></button>
          <a href={`${origen}${pagina.ruta}`} target="_blank" rel="noreferrer" aria-label="Abrir el sitio en otra pestaña" className="rounded p-1.5 text-gray-500 hover:bg-gray-100"><ExternalLink className="h-4 w-4" /></a>
          <button type="button" aria-label="Cambiar la dirección del sitio" aria-expanded={editando} onClick={() => { setUrlNueva(sitio); setEditando(!editando); }} className="rounded p-1.5 text-gray-500 hover:bg-gray-100"><Settings2 className="h-4 w-4" /></button>
        </div>
      </div>
      {nota && <p className="px-3 pt-2 text-xs text-gray-600">{nota}</p>}
      {editando && (
        <div className="flex items-end gap-2 px-3 pt-3">
          <label className="block flex-1"><span className="mb-1.5 block text-[13px] font-semibold text-graphite">Dirección del sitio público</span>
            <input value={urlNueva} onChange={(e) => setUrlNueva(e.target.value)} className={claseInput} placeholder="http://localhost:5173" /></label>
          <Boton onClick={guardarUrl}>Usar</Boton>
        </div>
      )}
      <div ref={caja} className="m-3 overflow-hidden rounded-lg bg-gray-100 p-3">
        {estado === 'error' && (
          <div className="mb-3"><ErrorCaja mensaje={`No se pudo conectar con el sitio en ${sitio}. Inícialo (en informatica-web: npm run dev) o cambia la dirección con el engranaje.`} /></div>
        )}
        <div style={{ width: anchoMarco * escala, height: altoVisible, margin: '0 auto' }} className="overflow-hidden rounded-md bg-white shadow">
          <iframe key={src} ref={marco} src={src} title="Vista previa del sitio" sandbox="allow-scripts allow-same-origin allow-popups allow-forms"
            style={{ width: anchoMarco, height: altoVisible / escala, transform: `scale(${escala})`, transformOrigin: 'top left', border: 0 }} />
        </div>
      </div>
    </section>
  );
}
