import { AlertTriangle } from 'lucide-react';
import type { Presente } from '../lib/tiempoReal';
import { Boton, Modal } from './ui';

const iniciales = (n: string) => n.split(/\s+/).filter(Boolean).slice(0, 2).map((x) => x[0]?.toUpperCase()).join('');

/** «Ana y Luis también están en esta pantalla»: quienes tienen abierto el mismo recurso. */
export function Colaboradores({ otros }: { otros: Presente[] }) {
  if (otros.length === 0) return null;
  const nombres = otros.map((p) => p.nombre);
  const texto = nombres.length === 1 ? nombres[0] : `${nombres.slice(0, -1).join(', ')} y ${nombres[nombres.length - 1]}`;
  return (
    <div role="status" className="flex items-center gap-2 rounded-lg border border-gold/50 bg-gold/15 px-3 py-2 text-sm text-ink">
      <span className="flex -space-x-2" aria-hidden="true">
        {otros.slice(0, 4).map((p) => (
          <span key={p.id} title={p.nombre} className="grid h-6 w-6 place-items-center rounded-full border-2 border-white bg-primary text-[10px] font-bold text-white">{iniciales(p.nombre)}</span>
        ))}
      </span>
      <span><strong>{texto}</strong> {otros.length === 1 ? 'también está' : 'también están'} en esta pantalla. Si los dos guardan, el segundo verá un aviso antes de pisar los cambios.</span>
    </div>
  );
}

/** Aviso cuando otra persona guardó mientras yo editaba (con cambios sin guardar). */
export function AvisoCambioAjeno({ por, version, onVer }: { por: string; version?: number; onVer?: () => void }) {
  return (
    <div role="alert" className="flex flex-wrap items-center gap-2 rounded-lg border border-gold bg-gold/20 px-3 py-2 text-sm text-ink">
      <AlertTriangle className="h-4 w-4 shrink-0 text-gold-deep" aria-hidden="true" />
      <span><strong>{por}</strong> guardó {version ? `la versión ${version}` : 'cambios'} mientras editabas. Al guardar te preguntaremos cómo combinarlos.</span>
      {onVer && <button type="button" onClick={onVer} className="font-semibold text-primary hover:underline">Ver ahora</button>}
    </div>
  );
}

type Obj = Record<string, unknown>;
const esObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v);
const igual = (a: unknown, b: unknown) => JSON.stringify(a ?? null) === JSON.stringify(b ?? null);

/** Campos (de primer nivel) que difieren entre dos documentos. */
export function camposDistintos(a: unknown, b: unknown): string[] {
  const x = esObj(a) ? a : {}, y = esObj(b) ? b : {};
  return [...new Set([...Object.keys(x), ...Object.keys(y)])].filter((k) => !['version', 'actualizadoEn'].includes(k) && !igual(x[k], y[k]));
}

/** Si nadie tocó los mismos campos, se pueden conservar ambos cambios: lo vigente + mis campos cambiados. */
export function combinar(base: unknown, mio: unknown, actual: unknown): unknown {
  const r: Obj = { ...(esObj(actual) ? actual : {}) };
  for (const k of camposDistintos(base, mio)) r[k] = (esObj(mio) ? mio : {})[k];
  return r;
}

interface PropsConflicto {
  por: string;
  /** Lo que yo cargué al abrir, lo que tengo ahora, y lo vigente en el servidor. */
  base: unknown; mio: unknown; actual: unknown;
  etiquetas?: Record<string, string>;
  /** Los documentos de contenido guardan historial; docentes y noticias no. */
  conHistorial?: boolean;
  onUsarActual: () => void;
  onCombinar: () => void;
  onSobrescribir: () => void;
  onCerrar: () => void;
}

/** Ventana que explica el conflicto y deja decidir sin perder nada. */
export function ModalConflicto({ por, base, mio, actual, etiquetas = {}, conHistorial = false, onUsarActual, onCombinar, onSobrescribir, onCerrar }: PropsConflicto) {
  const mios = camposDistintos(base, mio);
  const suyos = camposDistintos(base, actual);
  const choque = mios.filter((k) => suyos.includes(k));
  const nom = (k: string) => etiquetas[k] ?? k;
  const lista = (c: string[]) => (c.length ? c.map(nom).join(', ') : 'ninguno');
  return (
    <Modal titulo="Alguien más guardó antes que tú" onCerrar={onCerrar} ancho="max-w-xl">
      <p className="text-sm text-gray-700"><strong>{por || 'Otra persona'}</strong> guardó cambios mientras tú editabas. Para no pisar su trabajo, elige qué hacer:</p>
      <dl className="mt-3 space-y-1 rounded-lg bg-gray-50 p-3 text-sm">
        <div><dt className="inline font-semibold text-primary">Ella/él cambió: </dt><dd className="inline">{lista(suyos)}</dd></div>
        <div><dt className="inline font-semibold text-primary">Tú cambiaste: </dt><dd className="inline">{lista(mios)}</dd></div>
        <div><dt className="inline font-semibold text-danger">En choque (los dos tocaron): </dt><dd className="inline">{lista(choque)}</dd></div>
      </dl>
      <div className="mt-4 grid gap-2">
        {choque.length === 0 && (
          <Boton onClick={onCombinar}>Combinar: conservar los cambios de los dos (recomendado)</Boton>
        )}
        <Boton variante="secundario" onClick={onUsarActual}>Quedarme con lo de {por || 'la otra persona'} y descartar lo mío</Boton>
        <Boton variante="peligro" onClick={onSobrescribir}>Guardar lo mío y reemplazar lo de {por || 'la otra persona'}</Boton>
        <Boton variante="fantasma" onClick={onCerrar}>Cancelar y seguir editando</Boton>
      </div>
      <p className="mt-3 text-xs text-gray-500">{conHistorial ? 'Nada se pierde: toda versión queda en el historial y se puede restaurar.' : 'Lo que descartes no se podrá recuperar: elige con cuidado.'}</p>
    </Modal>
  );
}

