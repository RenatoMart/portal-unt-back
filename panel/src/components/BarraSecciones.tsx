import { MAPA } from '../lib/mapa';

/** Barra con las mismas secciones que el menú del sitio público: elegir aquí = elegir dónde editar. */
export default function BarraSecciones({ activa, onElegir }: { activa?: string; onElegir: (id: string) => void }) {
  return (
    <nav aria-label="Secciones del sitio" className="mb-5 overflow-x-auto rounded-xl bg-primary px-2 shadow-sm">
      <ul className="flex w-full min-w-max gap-1">
        {MAPA.map((s) => {
          const on = s.id === activa;
          return (
            <li key={s.id} className={s.id === 'admision' ? 'ml-auto flex items-center border-l border-white/30 pl-2' : undefined}
              title={s.id === 'admision' ? 'Panel lateral aparte, no está en el menú del sitio' : undefined}>
              <button type="button" onClick={() => onElegir(s.id)} aria-current={on ? 'page' : undefined}
                className={`border-b-[3px] px-4 py-3 text-sm font-bold transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-gold ${on ? 'border-gold text-white' : 'border-transparent text-white/70 hover:text-white'}`}>
                {s.nombre}
              </button>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
