import { useRef, useState } from 'react';
import { Move, RotateCcw } from 'lucide-react';
import { Boton } from './ui';

const PALABRAS: Record<string, number> = { left: 0, top: 0, center: 50, right: 100, bottom: 100 };
const aNumero = (t: string | undefined, defecto: number) => {
  if (!t) return defecto;
  if (t in PALABRAS) return PALABRAS[t];
  const n = parseFloat(t);
  return Number.isFinite(n) ? n : defecto;
};
/** «center 25%» · «40% 30%» → [x, y] en porcentaje (el sitio usa CSS object-position). */
export const leerEncuadre = (v: string | undefined): [number, number] => {
  const t = (v ?? '').trim().split(/\s+/);
  return [aNumero(t[0], 50), aNumero(t[1], 25)];
};
const limitar = (n: number) => Math.min(100, Math.max(0, n));

interface Props { foto: string; valor?: string; onChange: (v: string | undefined) => void }

/**
 * Marco con las mismas medidas que la foto de la tarjeta del sitio (≈ 224 × 208 px, medido en el sitio):
 * se arrastra la foto con el mouse o el dedo (o con las flechas) hasta que encaje.
 * Guarda el resultado como CSS object-position, que es lo que usa el sitio.
 */
export default function EncuadreFoto({ foto, valor, onChange }: Props) {
  const [x, y] = leerEncuadre(valor);
  const marco = useRef<HTMLDivElement>(null);
  const img = useRef<HTMLImageElement>(null);
  const arrastre = useRef<{ px: number; py: number; x: number; y: number } | null>(null);
  const [moviendo, setMoviendo] = useState(false);
  const [sinMargen, setSinMargen] = useState(false);
  const guardar = (nx: number, ny: number) => onChange(`${Math.round(limitar(nx))}% ${Math.round(limitar(ny))}%`);

  // Cuánto se desborda la foto (en px) en cada eje al cubrir el marco.
  const desborde = () => {
    const m = marco.current, i = img.current;
    if (!m || !i || !i.naturalWidth) return { dx: 0, dy: 0 };
    const k = Math.max(m.clientWidth / i.naturalWidth, m.clientHeight / i.naturalHeight);
    return { dx: Math.max(0, i.naturalWidth * k - m.clientWidth), dy: Math.max(0, i.naturalHeight * k - m.clientHeight) };
  };

  const alBajar = (e: React.PointerEvent) => {
    e.currentTarget.setPointerCapture(e.pointerId);
    arrastre.current = { px: e.clientX, py: e.clientY, x, y };
    setMoviendo(true);
  };
  const alMover = (e: React.PointerEvent) => {
    const a = arrastre.current;
    if (!a) return;
    const { dx, dy } = desborde();
    // Arrastrar la foto hacia la derecha deja ver su parte izquierda: el porcentaje baja.
    guardar(dx ? a.x - ((e.clientX - a.px) / dx) * 100 : a.x, dy ? a.y - ((e.clientY - a.py) / dy) * 100 : a.y);
  };
  const alSoltar = () => { arrastre.current = null; setMoviendo(false); };
  const alTeclear = (e: React.KeyboardEvent) => {
    const paso = e.shiftKey ? 10 : 2;
    const mov: Record<string, [number, number]> = { ArrowLeft: [paso, 0], ArrowRight: [-paso, 0], ArrowUp: [0, paso], ArrowDown: [0, -paso] };
    const m = mov[e.key];
    if (!m) return;
    e.preventDefault();
    guardar(x + m[0], y + m[1]);
  };

  return (
    <div>
      <div ref={marco} role="slider" tabIndex={0} aria-label="Encuadre de la foto: arrastra o usa las flechas"
        aria-valuetext={`Horizontal ${Math.round(x)}%, vertical ${Math.round(y)}%`} aria-valuenow={Math.round(y)}
        onPointerDown={alBajar} onPointerMove={alMover} onPointerUp={alSoltar} onPointerCancel={alSoltar} onKeyDown={alTeclear}
        className={`relative h-52 w-[14rem] max-w-full touch-none select-none overflow-hidden rounded-2xl border-2 border-primary bg-primary focus:outline-none focus-visible:ring-2 focus-visible:ring-gold ${moviendo ? 'cursor-grabbing' : 'cursor-grab'}`}>
        <img ref={img} src={foto} alt="" draggable={false} onLoad={() => { const { dx, dy } = desborde(); setSinMargen(dx < 1 && dy < 1); }} className="h-full w-full object-cover" style={{ objectPosition: `${x}% ${y}%` }} />
        <div className="pointer-events-none absolute inset-0 rounded-2xl ring-1 ring-inset ring-white/40" />
        {!moviendo && !sinMargen && (
          <span className="pointer-events-none absolute bottom-2 left-1/2 inline-flex -translate-x-1/2 items-center gap-1 rounded-full bg-ink/70 px-3 py-1 text-xs font-semibold text-white">
            <Move className="h-3.5 w-3.5" /> Arrastra para encuadrar
          </span>
        )}
      </div>
      {sinMargen && <p className="mt-2 text-sm text-gray-600">Esta foto ya encaja completa en el recuadro: no hay nada que mover. Con una foto más alta (vertical) podrás subir o bajar el encuadre.</p>}
      <div className="mt-2 flex flex-wrap items-center gap-3">
        <Boton variante="secundario" onClick={() => onChange(undefined)}><RotateCcw className="h-4 w-4" /> Restablecer</Boton>
        <span className="text-xs text-gray-500">Mismas medidas que la foto de la tarjeta del sitio. También puedes usar las flechas del teclado.</span>
      </div>
    </div>
  );
}
