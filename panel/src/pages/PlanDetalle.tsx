import { useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { ArrowLeft, Pencil, Plus, Save } from 'lucide-react';
import { api, type Curso, type JsonSchema, type Plan } from '../lib/api';
import { SchemaForm } from '../components/SchemaForm';
import VistaPrevia from '../components/VistaPrevia';
import { BotonPrevia } from '../components/ConPrevia';
import { Boton, EsqueletoBloques, Encabezado, ErrorCaja, Insignia, Modal, Tarjeta, useAviso, useCarga, useConfirmar } from '../components/ui';

const esquemaPlan: JsonSchema = { type: 'object', properties: {
  nombre: { type: 'string', title: 'Nombre' }, anio: { type: 'integer', title: 'Año' }, version: { type: 'string', title: 'Versión' },
  pdfUrl: { type: 'string', title: 'PDF del plan', 'x-ui': 'media' } } };
const esquemaCurso: JsonSchema = { type: 'object', properties: {
  codigo: { type: 'string', title: 'Código' }, nombre: { type: 'string', title: 'Nombre' },
  area: { type: 'string', title: 'Tipo de estudio', enum: ['general', 'especifico', 'especialidad'] },
  ciclo: { type: 'integer', title: 'Ciclo (1-14)' }, creditos: { type: 'integer', title: 'Créditos' },
  horasTeoria: { type: 'integer', title: 'Horas de teoría' }, horasPractica: { type: 'integer', title: 'Horas de práctica y laboratorio' },
  electivo: { type: 'boolean', title: 'Es electivo' }, descripcion: { type: 'string', title: 'Descripción', 'x-ui': 'textarea' } } };
const tonoArea = { general: 'verde', especifico: 'dorado', especialidad: 'azul' } as const;

export default function PlanDetalle() {
  const { id = '' } = useParams();
  const aviso = useAviso();
  const confirmar = useConfirmar();
  const plan = useCarga(() => api.get<Plan>(`/planes/${id}`), [id]);
  const cursos = useCarga(() => api.get<Curso[]>(`/planes/${id}/cursos`), [id]);
  const [meta, setMeta] = useState<Record<string, unknown> | null>(null);
  const [edicion, setEdicion] = useState<{ datos: Record<string, unknown>; requisitos: number[] } | null>(null);
  const [errCurso, setErrCurso] = useState('');
  const [previa, setPrevia] = useState(false);
  const [recargaPrevia, setRecargaPrevia] = useState(0);
  const refrescarPrevia = () => setRecargaPrevia((x) => x + 1);

  const lista = cursos.datos ?? [];
  const porId = new Map(lista.map((c) => [c.id, c]));
  const ciclos = [...new Set(lista.map((c) => c.ciclo))].sort((a, b) => a - b);
  const metaActual = meta ?? (plan.datos ? { ...plan.datos } : {});

  const guardarMeta = async () => {
    try { await api.put(`/planes/${id}`, metaActual); setMeta(null); aviso('ok', 'Plan guardado'); plan.recargar(); refrescarPrevia(); } catch (e) { aviso('error', (e as Error).message); }
  };
  const abrirCurso = (c?: Curso) => { setErrCurso(''); setEdicion({ datos: c ? { ...c } : { area: 'especialidad', ciclo: 1, creditos: 3, horasTeoria: 2, horasPractica: 2 }, requisitos: c?.requisitos ?? [] }); };
  const guardarCurso = async () => {
    if (!edicion) return;
    try {
      const d = edicion.datos;
      const guardado = d.id ? await api.put<Curso>(`/cursos/${d.id}`, d) : await api.post<Curso>(`/planes/${id}/cursos`, d);
      await api.put(`/cursos/${guardado.id}/prerrequisitos`, { requisitos: edicion.requisitos });
      setEdicion(null);
      aviso('ok', 'Curso guardado');
      cursos.recargar();
      refrescarPrevia();
    } catch (e) { setErrCurso((e as Error).message); }
  };
  const eliminarCurso = async () => {
    const d = edicion?.datos;
    if (!d?.id || !(await confirmar({ titulo: `¿Eliminar el curso ${d.codigo}?`, texto: 'Se quita de la malla y de los prerrequisitos de otros cursos.', confirmar: 'Eliminar curso', peligro: true }))) return;
    try { await api.del(`/cursos/${d.id}`); setEdicion(null); aviso('ok', 'Curso eliminado'); cursos.recargar(); refrescarPrevia(); } catch (e) { setErrCurso((e as Error).message); }
  };
  if (plan.cargando && !plan.datos) return <EsqueletoBloques n={3} />;
  if (!plan.datos) return <ErrorCaja mensaje={plan.error || 'Plan no encontrado'} />;
  const p = plan.datos;

  return (
    <>
      <Link to="/plan" className="mb-3 inline-flex items-center gap-1 text-sm font-semibold text-primary hover:underline"><ArrowLeft className="h-4 w-4" /> Planes</Link>
      <Encabezado titulo={`Plan ${p.anio} · v${p.version}`} descripcion={p.vigente ? 'Plan vigente: es el que se muestra en el sitio.' : 'Este plan no se muestra en el sitio hasta marcarlo como vigente.'} acciones={<BotonPrevia abierta={previa} onClick={() => setPrevia(!previa)} />} />
      {previa && (
        <div className="mb-6">
          <VistaPrevia paginas={[{ etiqueta: 'Malla curricular', ruta: '/academico/malla-curricular' }]} borradores={[]} recargar={recargaPrevia}
            nota={p.vigente ? 'Malla curricular del sitio. Se actualiza al guardar cada curso.' : 'Este plan no es el vigente: el sitio muestra el plan vigente, no este.'} />
        </div>
      )}
      <Tarjeta className="mb-6">
        <SchemaForm schema={esquemaPlan} valor={metaActual} onChange={(v) => setMeta(v as Record<string, unknown>)} />
        <div className="mt-4 flex justify-end"><Boton onClick={guardarMeta} disabled={!meta}><Save className="h-4 w-4" /> Guardar datos del plan</Boton></div>
      </Tarjeta>

      <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
        <h2 className="text-lg font-bold text-primary">Cursos <span className="font-normal text-gray-500">({lista.length} · {lista.reduce((s, c) => s + c.creditos, 0)} créditos)</span></h2>
        <div className="flex gap-2">
          <Boton onClick={() => abrirCurso()}><Plus className="h-4 w-4" /> Nuevo curso</Boton>
        </div>
      </div>
      {cursos.error && <ErrorCaja mensaje={cursos.error} />}
      {cursos.cargando && !cursos.datos ? <EsqueletoBloques n={4} /> : ciclos.length === 0 ? <p className="py-10 text-center text-sm text-gray-500">Este plan aún no tiene cursos.</p> : (
        <div className="space-y-4">
          {ciclos.map((ciclo) => {
            const delCiclo = lista.filter((c) => c.ciclo === ciclo);
            return (
              <div key={ciclo} className="overflow-x-auto rounded-xl border border-gray-200 bg-white">
                <div className="flex justify-between border-b border-gray-200 bg-gray-50 px-4 py-2 text-sm font-bold text-primary"><span>Ciclo {ciclo}</span><span className="font-normal text-gray-500">{delCiclo.reduce((s, c) => s + c.creditos, 0)} créditos</span></div>
                <table className="w-full min-w-[560px] text-left text-sm">
                  <tbody className="divide-y divide-gray-100">
                    {delCiclo.map((c) => (
                      <tr key={c.id} className="hover:bg-gray-50">
                        <td className="whitespace-nowrap px-4 py-2 font-mono text-xs text-gray-500">{c.codigo}</td>
                        <td className="px-4 py-2 font-semibold text-ink">{c.nombre}{c.electivo && <span className="ml-1"><Insignia>electivo</Insignia></span>}</td>
                        <td className="px-4 py-2"><Insignia tono={tonoArea[c.area]}>{c.area}</Insignia></td>
                        <td className="px-4 py-2 text-gray-600">{c.creditos} cr.</td>
                        <td className="px-4 py-2 text-xs text-gray-500">{c.requisitos.length ? 'Req: ' + c.requisitos.map((r) => porId.get(r)?.codigo).join(', ') : ''}</td>
                        <td className="px-4 py-2 text-right"><button type="button" aria-label={`Editar ${c.nombre}`} onClick={() => abrirCurso(c)} className="rounded p-1 text-gray-500 hover:bg-gray-100"><Pencil className="h-4 w-4" /></button></td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            );
          })}
        </div>
      )}

      {edicion && (
        <Modal titulo={edicion.datos.id ? `Editar curso ${edicion.datos.codigo}` : 'Nuevo curso'} onCerrar={() => setEdicion(null)} ancho="max-w-3xl">
          <SchemaForm schema={esquemaCurso} valor={edicion.datos} onChange={(v) => setEdicion({ ...edicion, datos: v as Record<string, unknown> })} />
          <fieldset className="mt-4 rounded-lg border border-gray-200 p-4">
            <legend className="px-2 text-sm font-bold text-primary">Prerrequisitos</legend>
            <div className="grid max-h-48 gap-1 overflow-y-auto sm:grid-cols-2">
              {lista.filter((c) => c.id !== edicion.datos.id).map((c) => (
                <label key={c.id} className="flex items-center gap-2 text-sm">
                  <input type="checkbox" className="accent-primary" checked={edicion.requisitos.includes(c.id)}
                    onChange={(e) => setEdicion({ ...edicion, requisitos: e.target.checked ? [...edicion.requisitos, c.id] : edicion.requisitos.filter((x) => x !== c.id) })} />
                  <span className="truncate"><span className="font-mono text-xs text-gray-400">{c.codigo}</span> {c.nombre}</span>
                </label>
              ))}
            </div>
          </fieldset>
          {errCurso && <div className="mt-3"><ErrorCaja mensaje={errCurso} /></div>}
          <div className="mt-4 flex justify-between gap-2">
            {edicion.datos.id ? <Boton variante="peligro" onClick={eliminarCurso}>Eliminar</Boton> : <span />}
            <div className="flex gap-2"><Boton variante="fantasma" onClick={() => setEdicion(null)}>Cancelar</Boton><Boton onClick={guardarCurso}>Guardar curso</Boton></div>
          </div>
        </Modal>
      )}
    </>
  );
}
