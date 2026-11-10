import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { Plus, Search, Users } from 'lucide-react';
import { api, type Docente } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { useSala } from '../lib/useSala';
import { Avatar, Boton, Encabezado, ErrorCaja, EsqueletoTabla, EstadoVacio, Insignia, claseInput, useCarga } from '../components/ui';

export default function DocentesLista() {
  const { escuelaId } = useSesion();
  const ir = useNavigate();
  const [q, setQ] = useState('');
  const ruta = escuelaId ? `/escuelas/${escuelaId}/docentes` : undefined;
  const { datos, cargando, error, recargar } = useCarga(() => (ruta ? api.get<Docente[]>(ruta) : Promise.resolve([])), [ruta], ruta);
  // Si otra persona agrega, edita u oculta un docente, la lista se actualiza sola.
  useSala(escuelaId ? `escuela:${escuelaId}` : null, (m) => { if (m.tipo === 'lista' && m.recurso === 'docentes') recargar(); });
  const todos = datos ?? [];
  const lista = todos.filter((d) => `${d.nombre} ${d.cursoPrincipal} ${d.grado}`.toLowerCase().includes(q.toLowerCase()));

  return (
    <>
      <Encabezado titulo="Docentes" descripcion="La plana docente que se muestra en el sitio. El orden de la lista es el orden en la página."
        acciones={<Link to="/docentes/nuevo"><Boton><Plus className="h-4 w-4" /> Nuevo docente</Boton></Link>} />
      {error && <div className="mb-4"><ErrorCaja mensaje={error} onReintentar={recargar} /></div>}

      {cargando && !datos ? <EsqueletoTabla /> : todos.length === 0 ? (
        <EstadoVacio icono={Users} titulo="Aún no hay docentes" texto="Agrega al primer docente: nombre, grado, curso y, si quieres, su foto con el encuadre exacto." accion={<Link to="/docentes/nuevo"><Boton><Plus className="h-4 w-4" /> Agregar docente</Boton></Link>} />
      ) : (
        <>
          <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
            <div className="relative w-full max-w-sm">
              <Search className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" aria-hidden="true" />
              <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Buscar por nombre o curso…" aria-label="Buscar docente" className={`${claseInput} pl-10`} />
            </div>
            <p className="text-sm text-gray-600" aria-live="polite">{lista.length === todos.length ? `${todos.length} docentes` : `${lista.length} de ${todos.length}`}</p>
          </div>
          <div className="overflow-x-auto rounded-2xl border border-gray-200 bg-white">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-gray-200 bg-gray-50 text-xs font-semibold text-gray-600">
                <tr><th scope="col" className="hidden w-14 px-4 py-3 sm:table-cell">#</th><th scope="col" className="px-4 py-3">Docente</th><th scope="col" className="hidden px-4 py-3 md:table-cell">Curso o cargo</th><th scope="col" className="hidden px-4 py-3 sm:table-cell">Estado</th></tr>
              </thead>
              <tbody className="divide-y divide-gray-100">
                {lista.map((d) => (
                  <tr key={d.id} onClick={() => ir(`/docentes/${d.id}`)} className="cursor-pointer transition-colors hover:bg-gray-50">
                    <td className="hidden px-4 py-3 text-gray-500 sm:table-cell">{d.orden + 1}</td>
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-3">
                        <Avatar nombre={d.nombre} />
                        <div className="min-w-0">
                          <Link to={`/docentes/${d.id}`} className="block truncate font-semibold text-primary hover:underline">{d.nombre}</Link>
                          <div className="text-xs text-gray-500">{[d.grado, d.condicion].filter(Boolean).join(' · ') || '—'}</div>
                          <div className="mt-1.5 sm:hidden">{d.publicado ? <Insignia tono="verde">Visible</Insignia> : <Insignia>Oculto</Insignia>}</div>
                        </div>
                      </div>
                    </td>
                    <td className="hidden max-w-xs truncate px-4 py-3 text-gray-700 md:table-cell">{d.cursoPrincipal || '—'}</td>
                    <td className="hidden space-x-1.5 whitespace-nowrap px-4 py-3 sm:table-cell">
                      {d.publicado ? <Insignia tono="verde">Visible</Insignia> : <Insignia>Oculto</Insignia>}
                      {d.investigador && <Insignia tono="dorado">{d.categoriaInvestigacion || 'Investigador'}</Insignia>}
                    </td>
                  </tr>
                ))}
                {lista.length === 0 && <tr><td colSpan={4} className="px-4 py-12 text-center text-gray-500">Ningún docente coincide con «{q}».</td></tr>}
              </tbody>
            </table>
          </div>
        </>
      )}
    </>
  );
}
