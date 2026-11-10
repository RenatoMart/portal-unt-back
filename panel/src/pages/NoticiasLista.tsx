import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { Newspaper, Plus } from 'lucide-react';
import { api, type Noticia } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { useSala } from '../lib/useSala';
import { Boton, Encabezado, ErrorCaja, EsqueletoTabla, EstadoVacio, Insignia, useCarga } from '../components/ui';

interface Pagina { data: Noticia[]; meta: { pagina: number; porPagina: number; total: number } }
const fecha = (iso: string) => new Date(iso + 'T00:00:00').toLocaleDateString('es-PE', { day: 'numeric', month: 'short', year: 'numeric' });

export default function NoticiasLista() {
  const { escuelaId } = useSesion();
  const ir = useNavigate();
  const [pagina, setPagina] = useState(1);
  const ruta = escuelaId ? `/escuelas/${escuelaId}/noticias?pagina=${pagina}&por_pagina=20` : undefined;
  const { datos, cargando, error, recargar } = useCarga(() => (ruta ? api.get<Pagina>(ruta) : Promise.resolve(null)), [ruta], ruta);
  const total = datos?.meta.total ?? 0;
  const paginas = Math.max(1, Math.ceil(total / 20));
  useSala(escuelaId ? `escuela:${escuelaId}` : null, (m) => { if (m.tipo === 'lista' && m.recurso === 'noticias') recargar(); });

  return (
    <>
      <Encabezado titulo="Noticias" descripcion="Las noticias publicadas aparecen en el inicio y en la página de noticias del sitio."
        acciones={<Link to="/noticias/nuevo"><Boton><Plus className="h-4 w-4" /> Nueva noticia</Boton></Link>} />
      {error && <div className="mb-4"><ErrorCaja mensaje={error} onReintentar={recargar} /></div>}
      {cargando && !datos ? <EsqueletoTabla /> : total === 0 ? (
        <EstadoVacio icono={Newspaper} titulo="Todavía no hay noticias" texto="Escribe la primera: puedes guardarla como borrador y publicarla cuando esté lista." accion={<Link to="/noticias/nuevo"><Boton><Plus className="h-4 w-4" /> Crear noticia</Boton></Link>} />
      ) : (
        <div className="overflow-x-auto rounded-2xl border border-gray-200 bg-white">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-gray-200 bg-gray-50 text-xs font-semibold text-gray-600">
              <tr><th scope="col" className="hidden px-4 py-3 sm:table-cell">Fecha</th><th scope="col" className="px-4 py-3">Título</th><th scope="col" className="hidden px-4 py-3 md:table-cell">Categoría</th><th scope="col" className="hidden px-4 py-3 sm:table-cell">Estado</th></tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {(datos?.data ?? []).map((n) => (
                <tr key={n.id} onClick={() => ir(`/noticias/${n.id}`)} className="cursor-pointer transition-colors hover:bg-gray-50">
                  <td className="hidden whitespace-nowrap px-4 py-3 text-gray-600 sm:table-cell">{fecha(n.fecha)}</td>
                  <td className="px-4 py-3"><Link to={`/noticias/${n.id}`} className="font-semibold text-primary hover:underline">{n.titulo}</Link><div className="mt-1.5 flex items-center gap-2 text-xs text-gray-500 sm:hidden">{fecha(n.fecha)} {n.publicada ? <Insignia tono="verde">Publicada</Insignia> : <Insignia>Borrador</Insignia>}</div></td>
                  <td className="hidden px-4 py-3 text-gray-600 md:table-cell">{n.categoria || '—'}</td>
                  <td className="hidden px-4 py-3 sm:table-cell">{n.publicada ? <Insignia tono="verde">Publicada</Insignia> : <Insignia>Borrador</Insignia>}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {paginas > 1 && (
        <div className="mt-5 flex items-center justify-center gap-3 text-sm">
          <Boton variante="secundario" tamano="sm" disabled={pagina <= 1} onClick={() => setPagina(pagina - 1)}>Anterior</Boton>
          <span className="text-gray-600">Página {pagina} de {paginas}</span>
          <Boton variante="secundario" tamano="sm" disabled={pagina >= paginas} onClick={() => setPagina(pagina + 1)}>Siguiente</Boton>
        </div>
      )}
    </>
  );
}
