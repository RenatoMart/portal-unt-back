import { Link } from 'react-router-dom';
import { BookOpen, ChevronRight, ExternalLink, FolderOpen, LayoutPanelTop, MessageSquare, Newspaper, Users, type LucideIcon } from 'lucide-react';
import { api, type Consulta, type Docente, type Plan } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { useSitio } from '../lib/sitio';
import { Encabezado, ErrorCaja, Esqueleto, Insignia, Tarjeta, useCarga } from '../components/ui';

interface Resumen { docentes: Docente[]; noticias: number; planes: Plan[]; consultas: Consulta[] }

const atajos: { a: string; t: string; d: string; i: LucideIcon }[] = [
  { a: '/contenido', t: 'Contenido del sitio', d: 'Portada, nosotros, académico, investigación, admisión y contacto.', i: LayoutPanelTop },
  { a: '/docentes', t: 'Docentes', d: 'Agrega, edita u oculta a la plana docente.', i: Users },
  { a: '/noticias', t: 'Noticias', d: 'Redacta y publica noticias y comunicados.', i: Newspaper },
  { a: '/plan', t: 'Plan de estudios', d: 'Cursos, créditos y prerrequisitos de la malla.', i: BookOpen },
  { a: '/archivos', t: 'Archivos', d: 'Imágenes y PDFs que usa el sitio.', i: FolderOpen },
];

function Dato({ a, etiqueta, valor, nota, destacado }: { a: string; etiqueta: string; valor: string | number; nota?: string; destacado?: boolean }) {
  return (
    <Link to={a} className="flex items-center justify-between gap-3 px-5 py-3.5 transition-colors hover:bg-gray-50">
      <div className="min-w-0">
        <div className="text-sm text-gray-600">{etiqueta}</div>
        {nota && <div className="text-xs text-gray-500">{nota}</div>}
      </div>
      {destacado ? <Insignia tono="dorado">{valor}</Insignia> : <span className="font-display text-xl font-bold text-primary">{valor}</span>}
    </Link>
  );
}

export default function Inicio() {
  const { escuelaId, escuelaNombre, usuario } = useSesion();
  const sitio = useSitio();
  const { datos, cargando, error, recargar } = useCarga<Resumen | null>(async () => {
    if (!escuelaId) return null;
    const [docentes, noticias, planes, consultas] = await Promise.all([
      api.get<Docente[]>(`/escuelas/${escuelaId}/docentes`),
      api.get<{ meta: { total: number } }>(`/escuelas/${escuelaId}/noticias?por_pagina=1`),
      api.get<Plan[]>(`/escuelas/${escuelaId}/planes`),
      api.get<Consulta[]>(`/escuelas/${escuelaId}/consultas`),
    ]);
    return { docentes, noticias: noticias.meta.total, planes, consultas };
  }, [escuelaId], escuelaId ? `inicio:${escuelaId}` : undefined);

  const nombre = (usuario?.nombre ?? '').split(/\s+/)[0] || '';
  const sinAtender = datos ? datos.consultas.filter((c) => c.estado === 'recibida').length : 0;
  const vigente = datos?.planes.find((p) => p.vigente);

  return (
    <>
      <Encabezado titulo={nombre ? `Hola, ${nombre}` : 'Inicio'} descripcion={`${escuelaNombre}. Lo que guardes se publica en el sitio al instante.`} />
      {error && <div className="mb-5"><ErrorCaja mensaje={error} onReintentar={recargar} /></div>}

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
        <section aria-labelledby="que-hacer">
          <h2 id="que-hacer" className="mb-3 text-base font-bold text-ink">¿Qué quieres hacer?</h2>
          <Tarjeta className="divide-y divide-gray-100 !p-0">
            {atajos.map(({ a, t, d, i: Icono }) => (
              <Link key={a} to={a} className="group flex items-center gap-4 px-5 py-4 transition-colors first:rounded-t-2xl last:rounded-b-2xl hover:bg-gray-50">
                <span className="grid h-11 w-11 shrink-0 place-items-center rounded-xl bg-primary/10 text-primary transition-colors group-hover:bg-primary group-hover:text-white"><Icono className="h-5 w-5" aria-hidden="true" /></span>
                <span className="min-w-0 flex-1">
                  <span className="block font-semibold text-ink">{t}</span>
                  <span className="block text-sm text-gray-600">{d}</span>
                </span>
                <ChevronRight className="h-5 w-5 shrink-0 text-gray-400 transition-transform group-hover:translate-x-0.5 group-hover:text-primary" aria-hidden="true" />
              </Link>
            ))}
          </Tarjeta>
        </section>

        <aside aria-labelledby="estado">
          <h2 id="estado" className="mb-3 text-base font-bold text-ink">Estado de tu sitio</h2>
          <Tarjeta className="divide-y divide-gray-100 !p-0">
            {cargando && !datos ? (
              Array.from({ length: 4 }).map((_, i) => <div key={i} className="flex items-center justify-between px-5 py-4"><Esqueleto className="h-3.5 w-28" /><Esqueleto className="h-5 w-8" /></div>)
            ) : datos && (
              <>
                <Dato a="/docentes" etiqueta="Docentes publicados" nota={`${datos.docentes.length} en total`} valor={datos.docentes.filter((d) => d.publicado).length} />
                <Dato a="/noticias" etiqueta="Noticias" valor={datos.noticias} />
                <Dato a="/plan" etiqueta="Plan vigente" valor={vigente ? vigente.anio : '—'} nota={vigente ? `${vigente.numCursos} cursos` : 'Aún no marcas uno'} />
                <Dato a="/consultas" etiqueta="Consultas sin atender" valor={sinAtender === 0 ? 'Al día' : sinAtender} destacado={sinAtender > 0} />
              </>
            )}
          </Tarjeta>
{sitio && (
                    <a href={sitio} target="_blank" rel="noreferrer"
            className="mt-4 inline-flex w-full items-center justify-center gap-2 rounded-xl bg-white px-4 py-2.5 text-sm font-semibold text-primary ring-1 ring-inset ring-gray-300 transition-colors hover:bg-gray-50">
            <ExternalLink className="h-4 w-4" aria-hidden="true" /> Abrir el sitio público
          </a>
          )}
          {sinAtender > 0 && (
            <Link to="/consultas" className="mt-3 flex items-center gap-2 text-sm font-semibold text-primary hover:underline"><MessageSquare className="h-4 w-4" aria-hidden="true" /> Revisar {sinAtender === 1 ? 'la consulta nueva' : `las ${sinAtender} consultas nuevas`}</Link>
          )}
        </aside>
      </div>
    </>
  );
}
