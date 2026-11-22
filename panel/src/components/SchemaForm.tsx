import { createContext, useContext, useState } from 'react';
import { Link } from 'react-router-dom';
import { ChevronDown, ChevronRight, ChevronUp, Plus, Trash2 } from 'lucide-react';
import { etiquetaDocente, type Docente, type JsonSchema } from '../lib/api';
import { CampoArchivo } from './MediaPicker';
import { Boton, claseIcono, claseInput } from './ui';

type Obj = Record<string, unknown>;
const esObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v);

/** Escribe una clave en un objeto; `undefined` borra la clave (evita enviar "" a campos numéricos o enum). */
function conClave(o: unknown, k: string, v: unknown): Obj {
  const base: Obj = { ...(esObj(o) ? o : {}) };
  if (v === undefined) delete base[k];
  else base[k] = v;
  return base;
}

function valorInicial(s: JsonSchema): unknown {
  switch (s.type) {
    case 'object': return {};
    case 'array': return [];
    case 'boolean': return false;
    case 'integer': return undefined;
    default: return '';
  }
}

/** Texto corto para identificar un elemento de una lista (primer texto no vacío). */
function resumen(v: unknown, i: number): string {
  if (esObj(v)) {
    for (const x of Object.values(v)) if (typeof x === 'string' && x.trim()) return x.length > 70 ? x.slice(0, 70) + '…' : x;
    for (const x of Object.values(v)) if (typeof x === 'number') return String(x);
  }
  return `Elemento ${i + 1}`;
}

/** Listas del sistema que los campos «x-fuente» ofrecen en lugar de texto libre. Sin lista, el campo es de texto. */
export const FuentesContext = createContext<{ docentes?: Docente[] }>({});

interface Props { schema: JsonSchema; valor: unknown; onChange: (v: unknown) => void; etiqueta?: string; nivel?: number }

export function SchemaForm({ schema, valor, onChange, etiqueta, nivel = 0 }: Props) {
  const titulo = etiqueta ?? schema.title ?? '';

  if (schema.type === 'object' && schema.properties) {
    const props = Object.entries(schema.properties);
    const cuerpo = (
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        {props.map(([k, s]) => {
          // Los textos ocupan todo el ancho (no se cortan); solo los datos cortos comparten fila.
          const corto = s.type === 'integer' || s.type === 'boolean' || !!s.enum || s.format === 'date' || s['x-ui'] === 'corto';
          const ancho = corto ? '' : 'sm:col-span-2';
          return (
            <div key={k} className={`min-w-0 ${ancho}`}>
              <SchemaForm schema={s} valor={esObj(valor) ? valor[k] : undefined} onChange={(v) => onChange(conClave(valor, k, v))} nivel={nivel + 1} />
            </div>
          );
        })}
      </div>
    );
    if (nivel === 0) return cuerpo;
    return (
      <fieldset className="min-w-0 rounded-lg border border-gray-200 p-4">
        <legend className="px-2 text-sm font-bold text-primary">{titulo}</legend>
        {cuerpo}
      </fieldset>
    );
  }

  if (schema.type === 'object') return <MapaBooleano titulo={titulo} valor={esObj(valor) ? valor : {}} onChange={onChange} />;
  if (schema.type === 'array' && schema.items) return <Lista schema={schema} valor={Array.isArray(valor) ? valor : []} onChange={onChange} titulo={titulo} />;

  const etiquetaEl = <span className="mb-1.5 block text-[13px] font-semibold text-graphite">{titulo}</span>;

  if (schema['x-fuente'] === 'docentes') return <SelectorDocente etiquetaEl={etiquetaEl} valor={typeof valor === 'string' ? valor : ''} onChange={onChange} />;

  if (schema['x-ui'] === 'media') {
    return <div>{etiquetaEl}<CampoArchivo aceptar={/pdf/i.test(titulo) ? 'documento' : 'imagen'} etiqueta={titulo} valor={typeof valor === 'string' ? valor : ''} onChange={onChange} /></div>;
  }
  if (schema.type === 'boolean') {
    return (
      <label className="flex items-center gap-2 pt-5 text-sm font-medium text-ink">
        <input type="checkbox" checked={valor === true} onChange={(e) => onChange(e.target.checked)} className="h-4 w-4 rounded border-gray-300 accent-primary" /> {titulo}
      </label>
    );
  }
  if (schema.enum) {
    return (
      <label className="block">{etiquetaEl}
        <select value={typeof valor === 'string' ? valor : ''} onChange={(e) => onChange(e.target.value || undefined)} className={claseInput}>
          <option value="">—</option>
          {schema.enum.map((o) => <option key={o} value={o}>{o}</option>)}
        </select>
      </label>
    );
  }
  if (schema.type === 'integer') {
    return (
      <label className="block">{etiquetaEl}
        <input type="number" value={typeof valor === 'number' ? valor : ''} onChange={(e) => onChange(e.target.value === '' ? undefined : Math.trunc(Number(e.target.value)))} className={claseInput} />
      </label>
    );
  }
  const texto = typeof valor === 'string' ? valor : '';
  return (
    <label className="block">{etiquetaEl}
      {schema['x-ui'] === 'textarea'
        ? <textarea rows={4} value={texto} onChange={(e) => onChange(e.target.value)} className={claseInput} />
        : <input type={schema.format === 'date' ? 'date' : 'text'} value={texto} onChange={(e) => onChange(e.target.value)} className={claseInput} />}
    </label>
  );
}

/** «Especialidades» → «Especialidad»: rotula cada elemento de una lista en singular. */
const singular = (t: string) => {
  const base = t.replace(/\s*\(.*\)\s*$/, '').trim();
  if (/[dlnrz]es$/i.test(base)) return base.slice(0, -2);
  if (/[^s]s$/i.test(base)) return base.slice(0, -1);
  return base;
};

function Lista({ schema, valor, onChange, titulo }: { schema: JsonSchema; valor: unknown[]; onChange: (v: unknown) => void; titulo: string }) {
  const items = schema.items!;
  const simple = items.type !== 'object';
  const [abiertos, setAbiertos] = useState<Record<number, boolean>>({});
  const mover = (i: number, d: -1 | 1) => {
    const j = i + d;
    if (j < 0 || j >= valor.length) return;
    const c = [...valor];
    [c[i], c[j]] = [c[j], c[i]];
    onChange(c);
  };
  const quitar = (i: number) => onChange(valor.filter((_, k) => k !== i));
  const agregar = () => {
    onChange([...valor, valorInicial(items)]);
    if (!simple) setAbiertos((a) => ({ ...a, [valor.length]: true }));
  };

  return (
    <fieldset className="min-w-0 rounded-lg border border-gray-200 p-4">
      <legend className="px-2 text-sm font-bold text-primary">{titulo} <span className="font-normal text-gray-500">({valor.length})</span></legend>
      {valor.length === 0 && <p className="mb-3 text-sm text-gray-500">Sin elementos.</p>}
      <ul className="space-y-2">
        {valor.map((v, i) => (
          <li key={i} className="min-w-0 rounded-lg border border-gray-200 bg-gray-50/60">
            <div className="flex items-center gap-1 px-2 py-1.5">
              {simple ? (
                <div className="flex-1">
                  <SchemaForm schema={{ ...items, title: `${singular(titulo)} ${i + 1}` }} valor={v} onChange={(n) => { const c = [...valor]; c[i] = n ?? ''; onChange(c); }} nivel={9} />
                </div>
              ) : (
                <button type="button" onClick={() => setAbiertos((a) => ({ ...a, [i]: !a[i] }))} aria-expanded={!!abiertos[i]}
                  className="flex min-w-0 flex-1 items-center gap-2 rounded px-1 py-1 text-left text-sm font-semibold text-ink hover:bg-gray-100">
                  {abiertos[i] ? <ChevronDown className="h-4 w-4 shrink-0" /> : <ChevronRight className="h-4 w-4 shrink-0" />}
                  <span className="text-gray-400">{i + 1}.</span> <span className="min-w-0 truncate">{resumen(v, i)}</span>
                </button>
              )}
              <button type="button" aria-label="Subir" onClick={() => mover(i, -1)} disabled={i === 0} className={claseIcono}><ChevronUp className="h-4 w-4" /></button>
              <button type="button" aria-label="Bajar" onClick={() => mover(i, 1)} disabled={i === valor.length - 1} className={claseIcono}><ChevronDown className="h-4 w-4" /></button>
              <button type="button" aria-label="Quitar" onClick={() => quitar(i)} className={`${claseIcono} hover:!bg-danger/10 hover:!text-danger`}><Trash2 className="h-4 w-4" /></button>
            </div>
            {!simple && abiertos[i] && (
              <div className="border-t border-gray-200 bg-white p-3">
                <SchemaForm schema={items} valor={v} onChange={(n) => { const c = [...valor]; c[i] = n; onChange(c); }} nivel={0} />
              </div>
            )}
          </li>
        ))}
      </ul>
      <Boton variante="secundario" className="mt-3" onClick={agregar}><Plus className="h-4 w-4" /> Agregar</Boton>
    </fieldset>
  );
}

/** Mapa clave → visible (sección «Páginas visibles»). */
function MapaBooleano({ titulo, valor, onChange }: { titulo: string; valor: Obj; onChange: (v: unknown) => void }) {
  const [nueva, setNueva] = useState('');
  return (
    <fieldset className="min-w-0 rounded-lg border border-gray-200 p-4">
      <legend className="px-2 text-sm font-bold text-primary">{titulo}</legend>
      <ul className="space-y-1">
        {Object.entries(valor).map(([k, v]) => (
          <li key={k} className="flex items-center justify-between gap-2 rounded px-2 py-1.5 hover:bg-gray-50">
            <label className="flex items-center gap-2 text-sm"><input type="checkbox" checked={v === true} onChange={(e) => onChange({ ...valor, [k]: e.target.checked })} className="h-4 w-4 accent-primary" /> <code className="text-xs">{k}</code></label>
            <button type="button" aria-label={`Quitar ${k}`} onClick={() => { const c = { ...valor }; delete c[k]; onChange(c); }} className={`${claseIcono} hover:!bg-danger/10 hover:!text-danger`}><Trash2 className="h-4 w-4" /></button>
          </li>
        ))}
      </ul>
      <div className="mt-3 flex gap-2">
        <input value={nueva} onChange={(e) => setNueva(e.target.value)} placeholder="ruta/de/la-pagina" className={claseInput} />
        <Boton variante="secundario" disabled={!nueva.trim()} onClick={() => { onChange({ ...valor, [nueva.trim()]: true }); setNueva(''); }}>Agregar</Boton>
      </div>
    </fieldset>
  );
}

/** Elige a una persona de la plana docente de la escuela: no se escribe el nombre a mano. */
function SelectorDocente({ etiquetaEl, valor, onChange }: { etiquetaEl: React.ReactNode; valor: string; onChange: (v: unknown) => void }) {
  const { docentes } = useContext(FuentesContext);
  if (!docentes) {
    return <label className="block">{etiquetaEl}<input type="text" value={valor} onChange={(e) => onChange(e.target.value)} className={claseInput} /></label>;
  }
  const opciones = docentes.map(etiquetaDocente);
  const fueraDeLista = valor !== '' && !opciones.includes(valor);
  return (
    <div>
      <label className="block">{etiquetaEl}
        <select value={valor} onChange={(e) => onChange(e.target.value)} className={claseInput}>
          <option value="">Elegir docente…</option>
          {fueraDeLista && <option value={valor}>{valor} (no está en la lista de docentes)</option>}
          {opciones.map((o) => <option key={o} value={o}>{o}</option>)}
        </select>
      </label>
      <p className={`mt-1.5 text-xs ${fueraDeLista ? 'font-semibold text-danger' : 'text-gray-500'}`}>
        {fueraDeLista ? 'Elige a un docente de la lista para poder guardar. ' : 'Solo aparecen los docentes de esta escuela. '}
        <Link to="/docentes" className="font-semibold text-primary underline underline-offset-2">Agregar o corregir docentes</Link>
      </p>
    </div>
  );
}
