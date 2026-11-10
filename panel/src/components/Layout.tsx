import { useState, type ReactNode } from 'react';
import { Link, NavLink, useLocation } from 'react-router-dom';
import { ArrowLeft, BookOpen, Building2, ExternalLink, FolderOpen, Home, LayoutPanelTop, LogOut, Menu, MessageSquare, Newspaper, Users, X, type LucideIcon } from 'lucide-react';
import { api, type Consulta } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { precargar, rutasDe } from '../lib/precarga';
import { useCarga } from './ui';

interface Enlace { a: string; t: string; i: LucideIcon; fin?: boolean }
const grupos: { titulo?: string; items: Enlace[] }[] = [
  { items: [{ a: '/', t: 'Inicio', i: Home, fin: true }] },
  { titulo: 'Sitio web', items: [{ a: '/contenido', t: 'Contenido del sitio', i: LayoutPanelTop }, { a: '/archivos', t: 'Archivos', i: FolderOpen }] },
  { titulo: 'Escuela', items: [{ a: '/docentes', t: 'Docentes', i: Users }, { a: '/plan', t: 'Plan de estudios', i: BookOpen }] },
  { titulo: 'Comunicación', items: [{ a: '/noticias', t: 'Noticias', i: Newspaper }, { a: '/consultas', t: 'Consultas', i: MessageSquare }] },
];
const rol = { superadmin: 'Superadministrador', admin: 'Administrador', editor: 'Editor' } as const;
const escudo = `${import.meta.env.BASE_URL}escudo.png`;
const urlSitio = () => localStorage.getItem('portal_site_url') || (import.meta.env.VITE_SITE_URL as string | undefined) || 'http://localhost:5173';

export default function Layout({ children }: { children: ReactNode }) {
  const { usuario, salir, arbol, escuelaId, escuelaNombre, elegirEscuela } = useSesion();
  const superadmin = !!usuario?.roles?.some((r) => r.rol === 'superadmin');
  const [abierto, setAbierto] = useState(false);
  const { pathname } = useLocation();
  const ancho = /^\/(contenido|docentes|noticias|plan)\/[^/]+/.test(pathname) ? 'max-w-[1800px]' : 'max-w-6xl';
  const escuelas = arbol.flatMap((u) => u.facultades.flatMap((f) => f.escuelas.map((e) => ({ ...e, grupo: `${u.siglas || u.nombre} · ${f.nombre}` }))));
  // Consultas sin atender: se muestra como aviso junto al menú (la lista ya viene del servidor en caché).
  const consultas = useCarga(() => (escuelaId ? api.get<Consulta[]>(`/escuelas/${escuelaId}/consultas`) : Promise.resolve([])), [escuelaId], escuelaId ? `/escuelas/${escuelaId}/consultas` : undefined);
  const pendientes = (consultas.datos ?? []).filter((c) => c.estado === 'recibida').length;
  const nombreRol = usuario?.roles?.[0] ? rol[usuario.roles[0].rol as keyof typeof rol] ?? usuario.roles[0].rol : '';
  const iniciales = (usuario?.nombre ?? '').split(/\s+/).filter(Boolean).slice(0, 2).map((x) => x[0]?.toUpperCase()).join('');

  const menu = (
    <nav aria-label="Principal" className="flex flex-1 flex-col overflow-y-auto px-3 pb-3">
      {grupos.map((g, gi) => (
        <div key={gi}>
          {g.titulo && <div className="px-3 pb-1.5 pt-5 text-[11px] font-semibold uppercase tracking-wider text-white/55">{g.titulo}</div>}
          <div className="flex flex-col gap-0.5">
            {g.items.map(({ a, t, i: Icono, fin }) => (
              <NavLink key={a} to={a === '/' && superadmin ? '/escuela' : a} end={fin} onClick={() => setAbierto(false)}
                onMouseEnter={() => rutasDe(a, escuelaId).forEach(precargar)} onFocus={() => rutasDe(a, escuelaId).forEach(precargar)}
                className={({ isActive }) => `group flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-semibold transition-colors duration-150 ${isActive ? 'bg-white/15 text-white' : 'text-white/75 hover:bg-white/10 hover:text-white'}`}>
                {({ isActive }) => (
                  <>
                    <Icono className={`h-[18px] w-[18px] shrink-0 transition-colors ${isActive ? 'text-gold' : 'text-white/60 group-hover:text-white'}`} aria-hidden="true" />
                    <span className="flex-1">{t}</span>
                    {a === '/consultas' && pendientes > 0 && <span className="rounded-full bg-gold px-2 py-0.5 text-[11px] font-bold leading-none text-ink" aria-label={`${pendientes} sin atender`}>{pendientes}</span>}
                  </>
                )}
              </NavLink>
            ))}
          </div>
        </div>
      ))}
    </nav>
  );

  const marca = (
    <div className="mb-2 flex items-center gap-3 border-b border-white/10 px-6 pb-5 pt-6">
      <img src={escudo} alt="" className="h-11 w-auto" />
      <div className="leading-tight">
        <div className="font-display text-lg font-bold text-white">Portal UNT</div>
        <div className="text-xs text-white/65">Panel de contenido</div>
      </div>
    </div>
  );

  const usuarioCaja = (
    <div className="m-3 flex items-center gap-3 rounded-xl bg-white/10 p-3">
      <span aria-hidden="true" className="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-gold text-sm font-bold text-ink">{iniciales}</span>
      <div className="min-w-0 flex-1 leading-tight">
        <div className="truncate text-sm font-semibold text-white">{usuario?.nombre}</div>
        <div className="truncate text-xs text-white/65">{nombreRol}</div>
      </div>
      <button type="button" onClick={salir} aria-label="Cerrar sesión" title="Cerrar sesión" className="grid h-8 w-8 shrink-0 place-items-center rounded-lg text-white/70 transition-colors hover:bg-white/15 hover:text-white"><LogOut className="h-4 w-4" /></button>
    </div>
  );

  return (
    <div className="min-h-screen lg:flex">
      <a href="#contenido-principal" className="sr-only z-[70] rounded-lg bg-white px-4 py-2 font-semibold text-primary focus:not-sr-only focus:fixed focus:left-4 focus:top-4">Saltar al contenido</a>
      <aside className="sticky top-0 hidden h-screen w-72 shrink-0 flex-col bg-primary lg:flex">
        {marca}
        {menu}
        {usuarioCaja}
      </aside>

      {abierto && (
        <div className="fixed inset-0 z-40 lg:hidden" onClick={() => setAbierto(false)}>
          <div className="absolute inset-0 bg-ink/45" />
          <aside className="anim-entrada relative flex h-full w-72 flex-col bg-primary" onClick={(e) => e.stopPropagation()}>
            <button type="button" aria-label="Cerrar menú" onClick={() => setAbierto(false)} className="absolute right-3 top-4 grid h-9 w-9 place-items-center rounded-lg text-white/80 hover:bg-white/10"><X className="h-5 w-5" /></button>
            {marca}
            {menu}
            {usuarioCaja}
          </aside>
        </div>
      )}

      <div className="flex min-w-0 flex-1 flex-col">
        {superadmin && (
          <div role="status" className="flex flex-wrap items-center gap-x-4 gap-y-1 bg-ink px-4 py-2 text-sm text-white sm:px-6">
            <span className="inline-flex items-center gap-2"><span className="rounded bg-gold px-1.5 py-0.5 text-[11px] font-bold uppercase tracking-wide text-ink">Superadmin</span> Estás supervisando <strong className="font-semibold">{escuelaNombre}</strong></span>
            <Link to="/consola" className="ml-auto inline-flex items-center gap-1.5 font-semibold text-gold hover:underline"><ArrowLeft className="h-4 w-4" aria-hidden="true" /> Volver a la consola</Link>
          </div>
        )}
        <header className="sticky top-0 z-30 flex items-center gap-3 border-b border-gray-200 bg-white px-4 py-3 sm:px-6">
          <button type="button" aria-label="Abrir menú" onClick={() => setAbierto(true)} className="grid h-9 w-9 place-items-center rounded-lg text-gray-600 hover:bg-gray-100 lg:hidden"><Menu className="h-5 w-5" /></button>
          {escuelas.length > 1 ? (
            <label className="flex min-w-0 items-center gap-2 text-sm">
              <Building2 className="h-4 w-4 shrink-0 text-primary" aria-hidden="true" />
              <select value={escuelaId ?? ''} onChange={(e) => elegirEscuela(Number(e.target.value))} aria-label="Escuela activa"
                className="min-w-0 max-w-[18rem] truncate rounded-lg border border-gray-300 bg-white px-2.5 py-1.5 text-sm font-semibold text-primary focus:border-primary focus:outline-none">
                {escuelas.map((e) => <option key={e.id} value={e.id} title={e.grupo}>{e.nombre}</option>)}
              </select>
            </label>
          ) : (
            <div className="flex min-w-0 items-center gap-2 text-sm font-semibold text-primary" title={escuelas[0]?.grupo}>
              <Building2 className="h-4 w-4 shrink-0" aria-hidden="true" /><span className="truncate">{escuelas[0]?.nombre}</span>
            </div>
          )}
          <a href={urlSitio()} target="_blank" rel="noreferrer" className="ml-auto inline-flex items-center gap-2 rounded-xl px-3 py-2 text-[13px] font-semibold text-primary ring-1 ring-inset ring-gray-300 transition-colors hover:bg-gray-50">
            <ExternalLink className="h-4 w-4" aria-hidden="true" /> <span className="hidden sm:inline">Ver el sitio</span>
          </a>
        </header>
        <main id="contenido-principal" className={`mx-auto w-full ${ancho} flex-1 px-4 py-7 sm:px-8 sm:py-9`}>
          <div key={pathname} className="anim-entrada">{children}</div>
        </main>
      </div>
    </div>
  );
}
