import { NavLink } from 'react-router-dom';
import { Building2, LayoutDashboard, LogOut, ShieldCheck, Users } from 'lucide-react';
import type { ReactNode } from 'react';
import { useSesion } from '../lib/sesion';

const escudo = `${import.meta.env.BASE_URL}escudo.png`;

/** Marco propio de la consola del superadministrador: distinto del panel de una escuela (barra superior oscura, sin menú de escuela). */
export default function ConsolaLayout({ children }: { children: ReactNode }) {
  const { usuario, salir, arbol, elegirEscuela } = useSesion();
  const navegar = (to: string) => `inline-flex items-center gap-2 border-b-2 px-3 py-4 text-sm font-semibold transition-colors ${to}`;
  const escuelas = arbol.flatMap((u) => u.facultades.flatMap((f) => f.escuelas.map((e) => ({ ...e, grupo: f.nombre }))));
  return (
    <div className="min-h-screen bg-gray-50">
      <a href="#contenido-principal" className="sr-only z-[70] rounded-lg bg-white px-4 py-2 font-semibold text-primary focus:not-sr-only focus:fixed focus:left-4 focus:top-4">Saltar al contenido</a>
      <header className="sticky top-0 z-30 bg-ink text-white shadow-sm">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-1 px-4 sm:px-8">
          <div className="flex items-center gap-3 py-3">
            <img src={escudo} alt="" className="h-9 w-auto" />
            <div className="leading-tight">
              <div className="font-display text-base font-bold">Consola UNT</div>
              <div className="inline-flex items-center gap-1 text-[11px] font-semibold uppercase tracking-wider text-gold"><ShieldCheck className="h-3 w-3" aria-hidden="true" /> Superadministrador</div>
            </div>
          </div>
          <nav aria-label="Consola" className="flex flex-1 items-center gap-1">
            {([['/consola', 'Resumen', LayoutDashboard, true], ['/consola/cuentas', 'Cuentas', Users, false]] as const).map(([a, t, Icono, fin]) => (
              <NavLink key={a} to={a} end={fin} className={({ isActive }) => navegar(isActive ? 'border-gold text-white' : 'border-transparent text-white/70 hover:text-white')}>
                <Icono className="h-4 w-4" aria-hidden="true" /> {t}
              </NavLink>
            ))}
          </nav>
          <div className="ml-auto flex items-center gap-3 py-2">
            {escuelas.length > 0 && (
              <label className="hidden items-center gap-2 text-sm sm:flex">
                <Building2 className="h-4 w-4 text-gold" aria-hidden="true" />
                <select aria-label="Entrar a una escuela" value="" onChange={(e) => { if (e.target.value) { elegirEscuela(Number(e.target.value)); location.hash = '#/escuela'; } }}
                  className="rounded-lg border border-white/25 bg-ink px-2.5 py-1.5 text-sm font-semibold text-white focus:border-gold focus:outline-none">
                  <option value="">Entrar a una escuela…</option>
                  {escuelas.map((e) => <option key={e.id} value={e.id}>{e.nombre}</option>)}
                </select>
              </label>
            )}
            <span className="hidden text-sm text-white/70 md:inline">{usuario?.nombre}</span>
            <button type="button" onClick={salir} aria-label="Cerrar sesión" title="Cerrar sesión" className="grid h-9 w-9 place-items-center rounded-lg text-white/75 transition-colors hover:bg-white/15 hover:text-white"><LogOut className="h-4 w-4" /></button>
          </div>
        </div>
      </header>
      <main id="contenido-principal" className="mx-auto w-full max-w-6xl px-4 py-8 sm:px-8 sm:py-10">{children}</main>
    </div>
  );
}
