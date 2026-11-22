import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { AlertCircle, ArrowLeft, CheckCircle2, ChevronDown, Save, Trash2, X } from 'lucide-react';
import { api, comoConflicto, type Noticia } from '../lib/api';
import { useSesion } from '../lib/sesion';
import VistaPrevia from '../components/VistaPrevia';
import SubirImagen from '../components/SubirImagen';
import EditorTexto from '../components/EditorTexto';
import { AvisoCambioAjeno, Colaboradores, ModalConflicto, combinar } from '../components/Colaboracion';
import { useSala } from '../lib/useSala';
import { BotonPrevia, ConPrevia, esAncho } from '../components/ConPrevia';
import { Boton, Campo, EsqueletoBloques, Encabezado, ErrorCaja, Tarjeta, claseInput, useAviso, useConfirmar } from '../components/ui';

type Color = 'primary' | 'gold' | 'ink';
const CLASES: Record<string, string> = { primary: 'bg-primary text-white', gold: 'bg-gold text-ink', ink: 'bg-ink text-white' };
const COLORES: { id: Color; nombre: string; clase: string }[] = [
  { id: 'primary', nombre: 'Azul', clase: 'bg-primary' }, { id: 'gold', nombre: 'Dorado', clase: 'bg-gold' }, { id: 'ink', nombre: 'Oscuro', clase: 'bg-ink' },
];
const CATEGORIAS: { nombre: string; color: Color }[] = [
  { nombre: 'Académico', color: 'primary' }, { nombre: 'Investigación', color: 'gold' }, { nombre: 'Eventos', color: 'primary' },
  { nombre: 'Convocatorias', color: 'gold' }, { nombre: 'Comunicados', color: 'ink' }, { nombre: 'Logros', color: 'gold' },
];
const MESES = ['Ene', 'Feb', 'Mar', 'Abr', 'May', 'Jun', 'Jul', 'Ago', 'Sep', 'Oct', 'Nov', 'Dic'];
const hoy = () => new Date().toISOString().slice(0, 10);
const LIMITE_RESUMEN = 200;

/** Misma forma que arma el backend para el sitio (internal/noticias.Publico). */
const aPublico = (n: Partial<Noticia>, id: number) => {
  const f = n.fecha ?? '';
  const [a, m, dia] = f.split('-').map(Number);
  return {
    id, categoria: n.categoria ?? '', categoriaColor: CLASES[n.color ?? 'primary'] ?? CLASES.primary, color: n.color ?? 'primary',
    titulo: n.titulo ?? '', resumen: n.resumen ?? '', contenido: n.contenido ?? '', fecha: f,
    fechaFormateada: a && m && dia ? `${String(dia).padStart(2, '0')} ${MESES[m - 1]} ${a}` : f,
    link: n.enlace || `/noticias/${id}`, imagen: n.imagen || null,
  };
};

export default function NoticiaEditor() {
  const { id = 'nuevo' } = useParams();
  const nuevo = id === 'nuevo';
  const { escuelaId } = useSesion();
  const navegar = useNavigate();
  const confirmar = useConfirmar();
  const aviso = useAviso();
  const [n, setN] = useState<Record<string, unknown>>({ color: 'primary', fecha: hoy(), publicada: false });
  const [cargando, setCargando] = useState(!nuevo);
  const [error, setError] = useState('');
  const [guardando, setGuardando] = useState(false);
  const [fallo, setFallo] = useState(false);
  const [intento, setIntento] = useState(0);
  const [verFaltan, setVerFaltan] = useState(false);
  const [inicial, setInicial] = useState<string | null>(null);
  const [ajeno, setAjeno] = useState<{ por: string; version: number } | null>(null);
  const [conflicto, setConflicto] = useState<{ por: string; actual: Record<string, unknown> } | null>(null);
  const [previa, setPrevia] = useState(esAncho);
  const [otraCategoria, setOtraCategoria] = useState(false);
  const [masOpciones, setMasOpciones] = useState(false);
  const [todas, setTodas] = useState<Noticia[]>([]);
  // Borrador local de la noticia nueva: si se cierra la pestaña sin guardar, se puede recuperar.
  const claveLocal = `noticia-borrador:${escuelaId}`;
  const [recuperable, setRecuperable] = useState<Record<string, unknown> | null>(null);
  useEffect(() => {
    if (!nuevo) return;
    try { const g = localStorage.getItem(claveLocal); if (g) { const o = JSON.parse(g) as Record<string, unknown>; if (o.titulo || o.contenido) setRecuperable(o); } } catch { /* sin almacenamiento */ }
  }, [nuevo, claveLocal]);
  useEffect(() => {
    if (!nuevo || recuperable) return;
    const t = setTimeout(() => {
      try {
        if (n.titulo || n.contenido || n.resumen) localStorage.setItem(claveLocal, JSON.stringify(n));
      } catch { /* sin almacenamiento */ }
    }, 800);
    return () => clearTimeout(t);
  }, [n, nuevo, recuperable, claveLocal]);

  const texto = (k: string) => String(n[k] ?? '');
  const poner = (k: string, v: unknown) => setN((x) => ({ ...x, [k]: v }));

  useEffect(() => {
    if (!escuelaId) return;
    api.get<{ data: Noticia[] }>(`/escuelas/${escuelaId}/noticias?por_pagina=100`).then((r) => setTodas(r.data)).catch(() => {});
  }, [escuelaId]);

  useEffect(() => {
    if (nuevo) return;
    api.get<Noticia>(`/noticias/${id}`).then((x) => { setN({ ...x }); setOtraCategoria(!!x.categoria && !CATEGORIAS.some((c) => c.nombre === x.categoria)); setMasOpciones(!!x.enlace); })
      .catch((e: Error) => { setError(e.message); setFallo(true); }).finally(() => setCargando(false));
  }, [id, nuevo, intento]);

  // El sitio recibe las noticias publicadas + esta tal como queda ahora (aunque sea borrador, para ver cómo se vería).
  const idPrevia = Number(id) || 0;
  const borradores = useMemo(() => {
    const h = hoy();
    const otras = todas.filter((x) => String(x.id) !== id && x.publicada && x.fecha <= h).map((x) => aPublico(x, x.id));
    const actual = n as unknown as Noticia;
    // Aunque esté vacía, la noticia nueva aparece en la vista previa con textos de ejemplo para ver el diseño de inmediato.
    const vista = aPublico({ ...actual, titulo: actual.titulo || 'Titular de la noticia', resumen: actual.resumen || 'Aquí va el resumen: dos frases que invitan a leer la noticia.',
      contenido: actual.contenido || 'Aquí irá el texto de la noticia.' }, idPrevia);
    const lista = [...otras, vista];
    lista.sort((a, b) => (a.fecha < b.fecha ? 1 : a.fecha > b.fecha ? -1 : b.id - a.id));
    return [{ clave: 'noticias', datos: lista.slice(0, 12) }];
  }, [todas, n, id, idPrevia]);

  // Qué falta para que la noticia quede completa (no bloquea: solo orienta).
  const faltan = useMemo(() => {
    const f: { t: string; id: string }[] = [];
    if (texto('titulo').trim().length < 8) f.push({ t: 'Titular', id: 'n-titular' });
    if (!texto('resumen').trim()) f.push({ t: 'Resumen', id: 'n-titular' });
    if (!texto('imagen')) f.push({ t: 'Imagen de portada', id: 'n-portada' });
    if (texto('contenido').trim().length < 80) f.push({ t: 'Texto de la noticia', id: 'n-texto' });
    if (!texto('categoria').trim()) f.push({ t: 'Categoría', id: 'n-clasif' });
    return f;
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [n]);

  useEffect(() => { if (!cargando && inicial === null) setInicial(JSON.stringify(n)); }, [cargando, inicial, n]);
  const sucio = inicial !== null && JSON.stringify(n) !== inicial;
  useEffect(() => {
    if (!sucio) return;
    const f = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener('beforeunload', f);
    return () => window.removeEventListener('beforeunload', f);
  }, [sucio]);

  const cancelar = async () => {
    if (sucio && !(await confirmar({ titulo: '¿Salir sin guardar?', texto: 'Los cambios que hiciste en esta noticia se perderán.', confirmar: 'Salir sin guardar', peligro: true }))) return;
    navegar('/noticias');
  };

  const guardar = async (cuerpo: Record<string, unknown> = n) => {
    setGuardando(true);
    setError('');
    try {
      if (nuevo) await api.post(`/escuelas/${escuelaId}/noticias`, cuerpo);
      else await api.put(`/noticias/${id}`, cuerpo);
      try { localStorage.removeItem(claveLocal); } catch { /* sin almacenamiento */ }
      aviso('ok', cuerpo.publicada ? 'Noticia publicada en el sitio' : 'Borrador guardado');
      setInicial(JSON.stringify(cuerpo));
      navegar('/noticias');
    } catch (e) {
      const c = comoConflicto<Record<string, unknown>>(e);
      if (c) setConflicto({ por: c.por, actual: c.actual });
      else setError((e as Error).message);
    } finally {
      setGuardando(false);
    }
  };
  const eliminar = async () => {
    if (!(await confirmar({ titulo: '¿Eliminar esta noticia?', texto: 'Se borra por completo y deja de verse en el sitio. No se puede deshacer.', confirmar: 'Eliminar noticia', peligro: true }))) return;
    try {
      await api.del(`/noticias/${id}`);
      setInicial(JSON.stringify(n));
      aviso('ok', 'Noticia eliminada');
      navegar('/noticias');
    } catch (e) {
      setError((e as Error).message);
    }
  };

  const recargar = () => { setCargando(true); setInicial(null); setAjeno(null); setIntento((i) => i + 1); };
  const { otros } = useSala(nuevo ? null : `noticia:${id}`, (m) => {
    if (m.tipo !== 'cambio') return;
    if (m.accion === 'eliminado') { aviso('error', `${m.por.nombre} eliminó esta noticia.`); navegar('/noticias'); return; }
    if (!sucio) { recargar(); aviso('ok', `${m.por.nombre} guardó cambios. Esta pantalla se actualizó.`); }
    else setAjeno({ por: m.por.nombre, version: m.version });
  });
  const resolverConflicto = (como: 'actual' | 'combinar' | 'sobrescribir') => {
    if (!conflicto) return;
    const { actual } = conflicto;
    setConflicto(null);
    setAjeno(null);
    if (como === 'actual') { setN(actual); setInicial(JSON.stringify(actual)); }
    else if (como === 'combinar') {
      const unido = { ...(combinar(JSON.parse(inicial ?? '{}'), n, actual) as Record<string, unknown>), version: actual.version };
      setN(unido); setInicial(JSON.stringify(actual));
    } else void guardar({ ...n, version: actual.version });
  };

  if (cargando) return <EsqueletoBloques n={3} />;
  if (fallo) {
    return (
      <>
        <Link to="/noticias" className="mb-3 inline-flex items-center gap-1 text-sm font-semibold text-primary hover:underline"><ArrowLeft className="h-4 w-4" /> Volver</Link>
        <ErrorCaja mensaje={`No se pudo cargar la noticia: ${error}`} />
        <Boton className="mt-4" onClick={() => { setFallo(false); setError(''); setCargando(true); setIntento(intento + 1); }}>Reintentar</Boton>
      </>
    );
  }

  const publicada = n.publicada === true;
  const resumenLargo = texto('resumen').length > LIMITE_RESUMEN;
  const categoriaActual = texto('categoria');
  const chip = (activo: boolean) => `rounded-full border px-3.5 py-1.5 text-sm font-semibold transition-colors ${activo ? 'border-primary bg-primary text-white' : 'border-gray-300 bg-white text-graphite hover:border-primary/40 hover:bg-gray-50'}`;

  return (
    <>
      <Link to="/noticias" className="mb-3 inline-flex items-center gap-1 text-sm font-semibold text-primary hover:underline"><ArrowLeft className="h-4 w-4" /> Noticias</Link>
      <Encabezado titulo={nuevo ? 'Nueva noticia' : texto('titulo') || 'Noticia'} descripcion={nuevo ? 'Completa lo básico y mira a la derecha cómo se ve en el sitio mientras escribes.' : undefined} acciones={<BotonPrevia abierta={previa} onClick={() => setPrevia(!previa)} />} />
      {recuperable && (
        <div className="mb-4 flex flex-wrap items-center gap-3 rounded-xl border border-gold/40 bg-gold/10 px-4 py-3 text-sm text-graphite" role="status">
          <span className="min-w-0 flex-1">Tienes una noticia sin terminar{recuperable.titulo ? `: «${String(recuperable.titulo).slice(0, 60)}»` : ''}.</span>
          <Boton variante="secundario" onClick={() => { setN({ color: 'primary', fecha: hoy(), publicada: false, ...recuperable }); setOtraCategoria(!!recuperable.categoria && !CATEGORIAS.some((c) => c.nombre === recuperable.categoria)); setRecuperable(null); }}>Recuperarla</Boton>
          <Boton variante="fantasma" onClick={() => { try { localStorage.removeItem(claveLocal); } catch { /* sin almacenamiento */ } setRecuperable(null); }}>Empezar de cero</Boton>
        </div>
      )}
      {(otros.length > 0 || ajeno) && (
        <div className="mb-4 space-y-2">
          <Colaboradores otros={otros} />
          {ajeno && <AvisoCambioAjeno por={ajeno.por} version={ajeno.version} />}
        </div>
      )}

      <ConPrevia abierta={previa} panel={<VistaPrevia
        paginas={[{ etiqueta: 'Página de la noticia', ruta: `/noticias/${idPrevia}` }, { etiqueta: 'Listado de noticias', ruta: '/noticias' }, { etiqueta: 'Inicio (últimas noticias)', ruta: '/' }]}
        borradores={borradores}
        nota={publicada ? 'Así se ve en el sitio.' : 'Es un borrador: aquí se muestra para que veas cómo quedaría, pero el público no la ve hasta que la publiques.'} />}>
        <div className="space-y-5">
          <Tarjeta id="n-portada">
            <h2 className="mb-1 text-base font-bold text-ink">Imagen de portada</h2>
            <p className="mb-4 text-sm text-gray-600">Se muestra arriba de la noticia y en las tarjetas del inicio y del listado.</p>
            <SubirImagen valor={texto('imagen')} onChange={(u) => poner('imagen', u ?? null)} />
          </Tarjeta>

          <Tarjeta id="n-titular">
            <h2 className="mb-4 text-base font-bold text-ink">Titular y resumen</h2>
            <div className="space-y-5">
              <Campo etiqueta="Titular">
                <input value={texto('titulo')} onChange={(e) => poner('titulo', e.target.value)} placeholder="¿Qué pasó? Una frase clara y directa" maxLength={160}
                  className={`${claseInput} !py-3 font-display !text-lg font-bold text-primary`} />
              </Campo>
              <Campo etiqueta="Resumen" ayuda="Dos frases que invitan a leer. Aparece bajo el titular y en las tarjetas.">
                <textarea rows={3} value={texto('resumen')} onChange={(e) => poner('resumen', e.target.value)} className={claseInput} />
                <span className={`mt-1 block text-right text-xs ${resumenLargo ? 'font-semibold text-danger' : 'text-gray-500'}`}>{texto('resumen').length} / {LIMITE_RESUMEN} recomendados</span>
              </Campo>
            </div>
          </Tarjeta>

          <Tarjeta id="n-clasif">
            <h2 className="mb-4 text-base font-bold text-ink">Clasificación</h2>
            <div className="space-y-5">
              <div>
                <span className="mb-2 block text-[13px] font-semibold text-graphite">Categoría</span>
                <div className="flex flex-wrap gap-2" role="group" aria-label="Categoría">
                  {CATEGORIAS.map((c) => (
                    <button key={c.nombre} type="button" aria-pressed={categoriaActual === c.nombre && !otraCategoria} className={chip(categoriaActual === c.nombre && !otraCategoria)}
                      onClick={() => { setOtraCategoria(false); setN((x) => ({ ...x, categoria: c.nombre, color: c.color })); }}>{c.nombre}</button>
                  ))}
                  <button type="button" aria-pressed={otraCategoria} className={chip(otraCategoria)} onClick={() => { setOtraCategoria(true); poner('categoria', CATEGORIAS.some((c) => c.nombre === categoriaActual) ? '' : categoriaActual); }}>Otra…</button>
                </div>
                {otraCategoria && <input value={categoriaActual} onChange={(e) => poner('categoria', e.target.value)} placeholder="Escribe la categoría" maxLength={30} className={`${claseInput} mt-3 max-w-xs`} aria-label="Nombre de la categoría" />}
              </div>
              <div className="flex flex-wrap items-end gap-x-8 gap-y-4">
                <Campo etiqueta="Fecha de la noticia" className="w-48">
                  <input type="date" value={texto('fecha')} onChange={(e) => poner('fecha', e.target.value)} className={claseInput} />
                </Campo>
                <div>
                  <span className="mb-2 block text-[13px] font-semibold text-graphite">Color de la etiqueta</span>
                  <div className="flex items-center gap-3" role="radiogroup" aria-label="Color de la etiqueta">
                    {COLORES.map((c) => (
                      <button key={c.id} type="button" role="radio" aria-checked={n.color === c.id} aria-label={c.nombre} title={c.nombre} onClick={() => poner('color', c.id)}
                        className={`h-8 w-8 rounded-full ${c.clase} ring-offset-2 transition-shadow ${n.color === c.id ? 'ring-2 ring-primary' : 'ring-1 ring-gray-300 hover:ring-gray-400'}`} />
                    ))}
                    {texto('categoria') && <span className={`ml-1 rounded-full px-3 py-1 text-xs font-bold ${CLASES[String(n.color)] ?? CLASES.primary}`}>{texto('categoria')}</span>}
                  </div>
                </div>
              </div>
            </div>
          </Tarjeta>

          <Tarjeta id="n-texto">
            <h2 className="mb-1 text-base font-bold text-ink">Texto de la noticia</h2>
            <p className="mb-4 text-sm text-gray-600">Escribe como en un documento. Con los botones agregas títulos, listas, citas, enlaces e imágenes.</p>
            <EditorTexto valor={texto('contenido')} onChange={(v) => poner('contenido', v)} />
          </Tarjeta>

          <Tarjeta className="!p-0">
            <button type="button" aria-expanded={masOpciones} onClick={() => setMasOpciones(!masOpciones)} className="flex w-full items-center justify-between rounded-2xl px-5 py-4 text-left transition-colors hover:bg-gray-50">
              <span><span className="block text-base font-bold text-ink">Más opciones</span><span className="block text-sm text-gray-600">Enlace externo (solo si la noticia vive en otro sitio)</span></span>
              <ChevronDown className={`h-5 w-5 text-gray-400 transition-transform ${masOpciones ? 'rotate-180' : ''}`} aria-hidden="true" />
            </button>
            {masOpciones && (
              <div className="border-t border-gray-100 px-5 py-5">
                <Campo etiqueta="Enlace externo" ayuda="Si lo llenas, las tarjetas llevan a esa dirección en vez de a la página de la noticia.">
                  <input value={texto('enlace')} onChange={(e) => poner('enlace', e.target.value)} placeholder="https://" className={claseInput} />
                </Campo>
              </div>
            )}
          </Tarjeta>
        </div>

        {error && <div className="mt-4"><ErrorCaja mensaje={error} /></div>}

        <div className="sticky bottom-0 z-10 -mx-4 mt-5 flex flex-wrap items-center gap-x-5 gap-y-3 border-t border-gray-200 bg-white px-4 py-3 sm:-mx-8 sm:px-8 xl:mx-0 xl:rounded-b-2xl xl:px-4">
          <div role="radiogroup" aria-label="Estado de la noticia" className="flex rounded-xl bg-gray-100 p-1">
            {[{ v: false, t: 'Borrador' }, { v: true, t: 'Publicada' }].map((o) => (
              <button key={o.t} type="button" role="radio" aria-checked={publicada === o.v} onClick={() => poner('publicada', o.v)}
                className={`rounded-lg px-4 py-1.5 text-sm font-semibold transition-colors ${publicada === o.v ? 'bg-white text-primary shadow-sm' : 'text-gray-600 hover:text-ink'}`}>{o.t}</button>
            ))}
          </div>
          <div className="relative min-w-0 flex-1 text-sm" aria-live="polite" onKeyDown={(e) => { if (e.key === 'Escape') setVerFaltan(false); }}>
            {faltan.length === 0
              ? <span className="inline-flex items-center gap-1.5 text-graphite"><CheckCircle2 className="h-4 w-4 shrink-0 text-success" aria-hidden="true" /> Todo listo{publicada ? ': se verá en el sitio al guardar' : ''}</span>
              : (
                <>
                  <button type="button" onClick={() => setVerFaltan(!verFaltan)} aria-expanded={verFaltan} className="inline-flex items-center gap-1.5 rounded-lg px-1 py-1 font-semibold text-graphite hover:bg-gray-50">
                    <AlertCircle className="h-4 w-4 shrink-0 text-gold-deep" aria-hidden="true" /> {faltan.length === 1 ? 'Falta 1 dato' : `Faltan ${faltan.length} datos`}
                    <ChevronDown className={`h-4 w-4 transition-transform ${verFaltan ? 'rotate-180' : ''}`} aria-hidden="true" />
                  </button>
                  {verFaltan && (
                    <ul className="absolute bottom-full left-0 z-20 mb-2 w-64 space-y-0.5 rounded-xl border border-gray-200 bg-white p-2 shadow-lg">
                      {faltan.map((x) => (
                        <li key={x.t}>
                          <button type="button" onClick={() => { setVerFaltan(false); document.getElementById(x.id)?.scrollIntoView({ behavior: 'smooth', block: 'center' }); }}
                            className="flex min-h-11 w-full items-center rounded-lg px-3 text-left font-semibold text-primary hover:bg-gray-50">{x.t}</button>
                        </li>
                      ))}
                    </ul>
                  )}
                </>
              )}
          </div>
          <div className="flex items-center gap-2">
            {!nuevo && <Boton variante="fantasma" onClick={eliminar}><Trash2 className="h-4 w-4" /> Eliminar</Boton>}
            <Boton variante="secundario" onClick={cancelar}><X className="h-4 w-4" /> No guardar</Boton>
            <Boton onClick={() => guardar()} cargando={guardando} disabled={!texto('titulo').trim()}><Save className="h-4 w-4" /> {publicada ? 'Publicar' : 'Guardar borrador'}</Boton>
          </div>
        </div>
      </ConPrevia>

      {conflicto && (
        <ModalConflicto por={conflicto.por} base={JSON.parse(inicial ?? '{}')} mio={n} actual={conflicto.actual}
          etiquetas={{ titulo: 'Titular', resumen: 'Resumen', contenido: 'Texto', categoria: 'Categoría', color: 'Color', imagen: 'Imagen', enlace: 'Enlace', fecha: 'Fecha', publicada: 'Estado' }}
          onUsarActual={() => resolverConflicto('actual')} onCombinar={() => resolverConflicto('combinar')} onSobrescribir={() => resolverConflicto('sobrescribir')} onCerrar={() => setConflicto(null)} />
      )}
    </>
  );
}
