import { useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { ChevronRight, Lock, Pencil } from 'lucide-react';
import { api, type Definicion, type ResumenContenido, type TipoAmbito } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { MAPA } from '../lib/mapa';
import BarraSecciones from '../components/BarraSecciones';
import { Encabezado, ErrorCaja, EsqueletoBloques, Insignia, useCarga } from '../components/ui';

const fechaCorta = (iso: string) => new Date(iso).toLocaleDateString('es-PE', { day: 'numeric', month: 'short' }).replace(/[.-]/g, ' ').replace(/\s+/g, ' ').trim();
const nombres: Record<TipoAmbito, string> = { escuela: 'Escuela', facultad: 'Facultad', universidad: 'Universidad' };
const ayuda: Record<TipoAmbito, string> = {
  escuela: 'Lo que escribas aquí es propio de esta escuela y tiene prioridad.',
  facultad: 'Se comparte con todas las escuelas de la facultad (p. ej. el decano).',
  universidad: 'Se comparte con todas las escuelas de la universidad (p. ej. misión de la UNT).',
};

export default function ContenidoLista() {
  const { ambitos, escuelaNombre } = useSesion();
  const [sp, setSp] = useSearchParams();
  const editables = ambitos.filter((a) => a.editable);
  const [tipo, setTipo] = useState<TipoAmbito>((sp.get('ambito') as TipoAmbito) || 'escuela');
  const ambito = ambitos.find((a) => a.tipo === tipo && a.editable) ?? editables[0];
  const seccion = MAPA.find((s) => s.id === sp.get('s')) ?? MAPA[0];

  const defs = useCarga(() => api.get<Definicion[]>('/contenido/esquemas'), [], '/contenido/esquemas');
  const rutaPropios = ambito ? `/ambitos/${ambito.tipo}/${ambito.id}/contenido` : undefined;
  const propios = useCarga(() => (rutaPropios ? api.get<ResumenContenido[]>(rutaPropios) : Promise.resolve([])), [rutaPropios], rutaPropios);
  const conDatos = new Map((propios.datos ?? []).map((r) => [r.clave, r]));
  const titulos = new Map((defs.datos ?? []).map((d) => [d.clave, d.titulo]));
  const ambitoActual = ambito?.tipo ?? 'escuela';

  return (
    <>
      <Encabezado titulo="Contenido del sitio" descripcion={`Elige la sección como en el menú del sitio y luego la página que quieres cambiar. Estás en: ${escuelaNombre}.`} />
      <BarraSecciones activa={seccion.id} onElegir={(id) => setSp({ s: id, ambito: ambitoActual })} />

      {(editables.length > 1) && (
        <div className="mb-4">
          <div className="flex gap-1 rounded-lg bg-gray-100 p-1 sm:w-fit" role="tablist" aria-label="Ámbito de edición">
            {editables.map((a) => (
              <button key={a.tipo} role="tab" aria-selected={a.tipo === ambito?.tipo} type="button" onClick={() => setTipo(a.tipo)}
                className={`rounded-md px-3.5 py-1.5 text-sm font-semibold ${a.tipo === ambito?.tipo ? 'bg-white text-primary shadow-sm' : 'text-gray-600'}`}>{nombres[a.tipo]}</button>
            ))}
          </div>
          {ambito && <p className="mt-2 text-sm text-gray-600"><strong>{ambito.nombre}.</strong> {ayuda[ambito.tipo]}</p>}
        </div>
      )}

      {(defs.error || propios.error) && <ErrorCaja mensaje={defs.error || propios.error} />}
      <h2 className="text-xl font-bold text-primary">{seccion.nombre}</h2>
      <p className="mb-5 text-sm text-gray-600">{seccion.resumen}</p>

      {defs.cargando && !defs.datos ? <EsqueletoBloques n={4} /> : (
        <div className="space-y-5">
          {seccion.grupos.map((g) => (
            <section key={g.etiqueta} aria-label={g.etiqueta} className="overflow-hidden rounded-2xl border border-gray-200 bg-white">
              <h3 className="flex items-center justify-between gap-2 border-b border-gray-100 bg-gray-50 px-5 py-3 text-xs font-bold uppercase tracking-wider text-graphite">
                <span className="flex items-center gap-2"><span className="h-2 w-2 rounded-full bg-gold" aria-hidden="true" />{g.etiqueta}</span>
                <span className="font-semibold normal-case tracking-normal text-gray-500">{g.paginas.length} {g.paginas.length === 1 ? 'página' : 'páginas'}</span>
              </h3>
              <ul className="grid divide-y divide-gray-100 sm:grid-cols-2 sm:divide-y-0">
                {g.paginas.map((p, i) => {
                  const ultimaFila = i >= g.paginas.length - (g.paginas.length % 2 === 0 ? 2 : 1);
                  const sola = i === g.paginas.length - 1 && g.paginas.length % 2 === 1;
                  const borde = `sm:border-gray-100 ${sola ? 'sm:col-span-2' : i % 2 === 0 ? 'sm:border-r' : ''} ${ultimaFila ? '' : 'sm:border-b'}`;
                  if (p.noEditable) {
                    return (
                      <li key={p.nombre + p.ruta} className={`flex items-start gap-3 bg-gray-50/60 px-5 py-4 ${borde}`}>
                        <span aria-hidden="true" className="mt-0.5 grid h-9 w-9 shrink-0 place-items-center rounded-xl bg-gray-200 text-gray-500"><Lock className="h-4 w-4" /></span>
                        <div className="min-w-0">
                          <div className="flex flex-wrap items-center gap-2"><h4 className="font-bold text-graphite">{p.nombre}</h4><Insignia>Sin editor</Insignia></div>
                          <p className="mt-0.5 text-sm text-gray-600">{p.noEditable}</p>
                        </div>
                      </li>
                    );
                  }
                  const r = p.clave ? conDatos.get(p.clave) : undefined;
                  const a = p.clave
                    ? `/contenido/${p.clave}?ambito=${ambitoActual}&s=${seccion.id}&p=${encodeURIComponent(p.ruta)}`
                    : p.pantalla!.a;
                  const editor = p.clave ? titulos.get(p.clave) ?? p.clave : '';
                  const detalle = p.nota || (p.clave ? (editor && editor !== p.nombre ? `Se cambia en «${editor}»` : 'Cambia los textos e imágenes de esta página') : p.pantalla!.texto);
                  return (
                    <li key={p.nombre + p.ruta} className={borde}>
                      <Link to={a} className="group flex h-full items-center gap-3 px-5 py-4 transition-colors hover:bg-primary/5 focus:outline-none focus-visible:bg-primary/5 focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-gold">
                        <span aria-hidden="true" className="grid h-9 w-9 shrink-0 place-items-center rounded-xl bg-primary/10 text-primary transition-colors group-hover:bg-primary group-hover:text-white"><Pencil className="h-4 w-4" /></span>
                        <span className="min-w-0 flex-1">
                          <span className="block font-bold leading-snug text-primary">{p.nombre}</span>
                          <span className="block text-sm leading-snug text-gray-600">{detalle}</span>
                        </span>
                        <span className="flex shrink-0 items-center gap-2">
                          {p.clave && (r
                            ? <span className="hidden items-center gap-1.5 rounded-full bg-gray-100 px-2.5 py-1 text-xs font-semibold text-graphite sm:inline-flex" title={`Versión ${r.version}`}><span className="h-1.5 w-1.5 rounded-full bg-success" aria-hidden="true" />Editado {fechaCorta(r.actualizadoEn)}</span>
                            : <span className="hidden rounded-full bg-gold/15 px-2.5 py-1 text-xs font-semibold text-gold-deep sm:inline-block">Por llenar</span>)}
                          <ChevronRight className="h-4 w-4 text-gray-400 transition-transform group-hover:translate-x-0.5 group-hover:text-primary" aria-hidden="true" />
                        </span>
                      </Link>
                    </li>
                  );
                })}
              </ul>
            </section>
          ))}
        </div>
      )}
    </>
  );
}
