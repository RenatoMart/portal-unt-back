import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { ArrowLeft, Download, Eye, EyeOff, History, Save } from 'lucide-react';
import { api, comoConflicto, type Definicion, type Docente, type DocContenido, type TipoAmbito, type VersionInfo } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { useSitio } from '../lib/sitio';
import { fusionProfunda } from '../lib/fusion';
import { previaDe } from '../lib/previa';
import { ubicar } from '../lib/mapa';
import BarraSecciones from '../components/BarraSecciones';
import SelectorAmbito from '../components/SelectorAmbito';
import { AvisoCambioAjeno, Colaboradores, ModalConflicto, combinar } from '../components/Colaboracion';
import { useSala } from '../lib/useSala';
import { FuentesContext, SchemaForm } from '../components/SchemaForm';
import VistaPrevia from '../components/VistaPrevia';
import { TarjetaBuscador } from '../components/TarjetaBuscador';
import { Boton, EsqueletoBloques, ErrorCaja, Insignia, Modal, Tarjeta, useAviso, useCarga, useConfirmar } from '../components/ui';

const nombres: Record<TipoAmbito, string> = { escuela: 'Escuela', facultad: 'Facultad', universidad: 'Universidad' };
type Capas = Record<TipoAmbito, unknown | null>;
const esAncho = () => window.matchMedia('(min-width: 1280px)').matches;
const hostDe = (sitio: string) => {
  try { return new URL(sitio).host; } catch { return 'sitio de la escuela'; }
};

export default function ContenidoEditor() {
  const { clave = '' } = useParams();
  const [sp, setSp] = useSearchParams();
  const { ambitos, escuelaId, escuelaSlug } = useSesion();
  const sitio = useSitio();
  const aviso = useAviso();
  const confirmar = useConfirmar();
  const nav = useNavigate();
  const tipo = (sp.get('ambito') ?? 'escuela') as TipoAmbito;
  const ambito = ambitos.find((a) => a.tipo === tipo);
  const seccionQ = sp.get('s') ?? undefined;
  const lugar = ubicar(clave, seccionQ);
  const rutaP = sp.get('p') ?? lugar?.paginas[0]?.ruta ?? '/';
  const paginaActual = lugar?.paginas.find((x) => x.ruta === rutaP) ?? lugar?.paginas[0];
  const base = ambito ? `/ambitos/${ambito.tipo}/${ambito.id}/contenido/${clave}` : '';

  const defs = useCarga(() => api.get<Definicion[]>('/contenido/esquemas'), [], '/contenido/esquemas');
  const def = defs.datos?.find((d) => d.clave === clave);
  const doc = useCarga(() => (base ? api.get<DocContenido>(base) : Promise.resolve(null)), [base], base || undefined);

  // Los campos «x-fuente» (director, jefe de departamento) se eligen de la plana docente de la escuela.
  const quiereDocentes = tipo === 'escuela' && !!ambito && clave === 'autoridades';
  const claveDocentes = quiereDocentes ? `/escuelas/${ambito!.id}/docentes` : undefined;
  const plana = useCarga(() => (claveDocentes ? api.get<Docente[]>(claveDocentes) : Promise.resolve(null)), [claveDocentes], claveDocentes);
  const fuentes = useMemo(() => ({ docentes: plana.datos ?? undefined }), [plana.datos]);

  const [borrador, setBorrador] = useState<unknown>({});
  const [original, setOriginal] = useState('{}');
  const [version, setVersion] = useState(0);
  const [errorGuardar, setErrorGuardar] = useState('');
  const [guardando, setGuardando] = useState(false);
  const [historial, setHistorial] = useState<VersionInfo[] | null>(null);
  const [previa, setPrevia] = useState(esAncho);
  const [verTodo, setVerTodo] = useState(false);
  const [ajeno, setAjeno] = useState<{ por: string; version: number } | null>(null);
  const [conflicto, setConflicto] = useState<{ por: string; version: number; actual: unknown } | null>(null);

  // Capas de la sección en los tres niveles: la vista previa muestra lo que verá el visitante
  // (universidad → facultad → escuela, ganando la más específica) con el borrador en su nivel.
  const capas = useCarga(
    () => (escuelaId ? api.get<Capas>(`/escuelas/${escuelaId}/contenido/${clave}/capas`) : Promise.resolve(null)),
    [escuelaId, clave, version],
  );
  const efectivo = useMemo(() => {
    const c = capas.datos;
    if (!c) return null;
    const por: Capas = { ...c, [tipo]: borrador };
    return fusionProfunda(fusionProfunda(por.universidad ?? {}, por.facultad ?? {}), por.escuela ?? {});
  }, [capas.datos, borrador, tipo]);

  useEffect(() => {
    if (!doc.datos) return;
    const v = doc.datos.datos ?? {};
    setBorrador(v);
    setOriginal(JSON.stringify(v));
    setVersion(doc.datos.version);
    setErrorGuardar('');
  }, [doc.datos]);

  const sucio = JSON.stringify(borrador) !== original;

  // Tiempo real: quién más está en esta sección y avisos cuando alguien guarda.
  const { otros } = useSala(ambito ? `contenido:${ambito.tipo}:${ambito.id}:${clave}` : null, (m) => {
    if (m.tipo !== 'cambio') return;
    if (!sucio) {
      doc.recargar(); // no tengo cambios míos: me pongo al día sin preguntar
      aviso('ok', `${m.por.nombre} guardó la versión ${m.version}. Esta pantalla se actualizó.`);
    } else {
      setAjeno({ por: m.por.nombre, version: m.version });
    }
  });
  useEffect(() => {
    if (!sucio) return;
    const f = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener('beforeunload', f);
    return () => window.removeEventListener('beforeunload', f);
  }, [sucio]);

  const cambiarAmbito = async (t: TipoAmbito) => {
    if (sucio && !(await confirmar({ titulo: '¿Descartar los cambios?', texto: 'Tienes cambios sin guardar en esta sección.', confirmar: 'Descartar', peligro: true }))) return;
    setSp({ ambito: t, ...(seccionQ ? { s: seccionQ } : {}), ...(sp.get('p') ? { p: sp.get('p')! } : {}) });
  };

  const guardar = async (versionBase: number = version) => {
    setGuardando(true);
    setErrorGuardar('');
    try {
      // If-Match: «guardo sobre la versión que vi». Si otra persona guardó antes, el servidor responde 409.
      const r = await api.put<DocContenido>(base, borrador, { 'If-Match': String(versionBase) });
      setOriginal(JSON.stringify(borrador));
      setVersion(r.version);
      setAjeno(null);
      aviso('ok', `Guardado (versión ${r.version}). Ya está publicado en el sitio.`);
    } catch (e) {
      const c = comoConflicto<{ datos: unknown }>(e);
      if (c) setConflicto({ por: c.por, version: c.version, actual: c.actual?.datos ?? {} });
      else setErrorGuardar((e as Error).message);
    } finally {
      setGuardando(false);
    }
  };

  const resolverConflicto = (como: 'actual' | 'combinar' | 'sobrescribir') => {
    if (!conflicto) return;
    const { actual, version: vNueva } = conflicto;
    setConflicto(null);
    setAjeno(null);
    setVersion(vNueva);
    if (como === 'actual') {
      setBorrador(actual);
      setOriginal(JSON.stringify(actual));
    } else if (como === 'combinar') {
      setBorrador(combinar(JSON.parse(original), borrador, actual));
      setOriginal(JSON.stringify(actual)); // queda «sin guardar»: se revisa y se guarda con calma
    } else {
      void guardar(vNueva);
    }
  };

  const cargarHeredado = async () => {
    try {
      const r = await fetch(`/api/v1/public/escuelas/${escuelaSlug}/perfil`);
      const p = await r.json();
      if (p[clave] === undefined) return aviso('error', 'No hay valor heredado para esta sección.');
      setBorrador(p[clave]);
      aviso('ok', 'Se cargó el valor actual del sitio. Revisa y guarda para fijarlo en este ámbito.');
    } catch {
      aviso('error', 'No se pudo leer el perfil público.');
    }
  };

  const abrirHistorial = async () => {
    try {
      setHistorial(await api.get<VersionInfo[]>(`${base}/versiones`));
    } catch (e) {
      aviso('error', (e as Error).message);
    }
  };
  const restaurar = async (v: number) => {
    if (!(await confirmar({ titulo: `¿Restaurar la versión ${v}?`, texto: 'Se guardará como una versión nueva; la actual no se pierde.', confirmar: 'Restaurar' }))) return;
    try {
      await api.post(`${base}/revertir`, { version: v });
      aviso('ok', `Versión ${v} restaurada`);
      setHistorial(null);
      doc.recargar();
    } catch (e) {
      aviso('error', (e as Error).message);
    }
  };

  if ((defs.cargando && !defs.datos) || (doc.cargando && !doc.datos)) return <EsqueletoBloques n={3} />;
  if (!def) return <ErrorCaja mensaje={defs.error || 'Sección no encontrada.'} />;
  if (!ambito) return <ErrorCaja mensaje="No tienes acceso a este ámbito." />;

  const camposPagina = paginaActual?.campos && def.schema.properties && lugar && lugar.paginas.length > 1 ? paginaActual.campos : undefined;
  // Cada campo puede declarar en qué nivel se edita («x-ambito»): lo de la UNT se edita a nivel universidad y lo de la
  // escuela a nivel escuela. Dentro de una escuela no se muestran los campos de la universidad (y al revés), para no confundir.
  const delNivel = (v: unknown) => { const n = (v as { 'x-ambito'?: string[] })['x-ambito']; return !n || n.includes(tipo); };
  const ocultosPorNivel = Object.entries(def.schema.properties ?? {}).filter(([, v]) => !delNivel(v)).map(([k]) => k);
  const propiedadesDelNivel = Object.fromEntries(Object.entries(def.schema.properties ?? {}).filter(([k, v]) => delNivel(v) && (!camposPagina || verTodo || camposPagina.includes(k))));
  const schemaForm = { ...def.schema, properties: propiedadesDelNivel };
  // Campos que esta página muestra pero que pertenecen a otro nivel (p. ej. la misión de la UNT dentro de una escuela).
  const deOtroNivel = ocultosPorNivel.filter((k) => !camposPagina || verTodo || camposPagina.includes(k));
  const puedeEditarUniversidad = ambitos.some((a) => a.tipo === 'universidad' && a.editable);
  const info = previaDe(clave);
  const paginasVista = info.paginas.some((x) => x.ruta === rutaP) || !rutaP ? info.paginas : [...info.paginas, { etiqueta: paginaActual?.nombre ?? 'Página', ruta: rutaP }];
  const ef = (efectivo ?? {}) as Record<string, string>;

  return (
    <>
      <BarraSecciones activa={lugar?.seccion.id} onElegir={async (id) => { if (!sucio || (await confirmar({ titulo: '¿Descartar los cambios?', texto: 'Tienes cambios sin guardar en esta sección.', confirmar: 'Descartar', peligro: true }))) nav(`/contenido?s=${id}&ambito=${tipo}`); }} />
      <nav aria-label="Ubicación" className="mb-3 flex flex-wrap items-center gap-1 text-sm text-gray-600">
        <Link to={`/contenido?s=${lugar?.seccion.id ?? 'inicio'}&ambito=${tipo}`} className="inline-flex items-center gap-1 font-semibold text-primary hover:underline"><ArrowLeft className="h-4 w-4" /> Contenido del sitio</Link>
        {lugar && <><span aria-hidden>›</span><span>{lugar.seccion.nombre}</span></>}
        <span aria-hidden>›</span><strong className="text-primary">{paginaActual?.nombre ?? def.titulo}</strong>
      </nav>
      {lugar && lugar.paginas.length > 1 && (
        <div className="mb-4 flex flex-wrap items-center gap-2 text-sm">
          <span className="font-semibold text-gray-500">Esta sección alimenta:</span>
          {lugar.paginas.map((pg) => (
            <button key={pg.ruta + pg.nombre} type="button" onClick={() => setSp({ ambito: tipo, s: lugar.seccion.id, p: pg.ruta })}
              className={`rounded-full border px-3 py-1 text-xs font-semibold ${pg.ruta === rutaP ? 'border-primary bg-primary text-white' : 'border-gray-300 bg-white text-primary hover:bg-gray-100'}`}>{pg.nombre}</button>
          ))}
        </div>
      )}
      <div className="mb-5 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold text-primary">{def.titulo}</h1>
          <p className="mt-1 max-w-2xl text-sm text-gray-600">{def.descripcion}</p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {version > 0 ? <Insignia tono="verde">versión {version}</Insignia> : <Insignia>sin contenido propio</Insignia>}
          {sucio && <Insignia tono="dorado">cambios sin guardar</Insignia>}
        </div>
      </div>

      {(otros.length > 0 || ajeno) && (
        <div className="mb-4 space-y-2">
          <Colaboradores otros={otros} />
          {ajeno && <AvisoCambioAjeno por={ajeno.por} version={ajeno.version} />}
        </div>
      )}

      <div className={`flex flex-col gap-6 ${previa ? 'xl:grid xl:grid-cols-2' : ''}`}>
        <div className="min-w-0">
          <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
            <div className="min-w-0 flex-1"><SelectorAmbito tipo={tipo} onCambiar={cambiarAmbito} /></div>
            <div className="flex flex-wrap gap-2">
              <Boton variante="secundario" onClick={() => setPrevia(!previa)} aria-pressed={previa}>{previa ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />} {previa ? 'Ocultar vista previa' : 'Vista previa'}</Boton>
              <Boton variante="secundario" onClick={cargarHeredado}><Download className="h-4 w-4" /> Cargar valor actual del sitio</Boton>
              <Boton variante="secundario" onClick={abrirHistorial} disabled={version === 0}><History className="h-4 w-4" /> Historial</Boton>
            </div>
          </div>

          <Tarjeta>
            <>
              {camposPagina && (
                  <p className="mb-4 rounded-lg bg-gray-50 px-3 py-2 text-sm text-gray-600">
                    {verTodo ? 'Mostrando todos los campos de la sección. ' : <>Mostrando solo lo que se ve en <strong>{paginaActual?.nombre}</strong>. </>}
                    <button type="button" onClick={() => setVerTodo(!verTodo)} className="font-semibold text-primary hover:underline">{verTodo ? 'Mostrar solo esta página' : 'Mostrar todos los campos de la sección'}</button>
                  </p>
                )}
                {deOtroNivel.length > 0 && tipo === 'escuela' && (
                  <p className="mb-4 rounded-lg border border-primary/15 bg-primary/5 px-3 py-2 text-sm text-graphite">
                    Aquí solo editas lo propio de la escuela. Esta página también muestra datos de la universidad ({deOtroNivel.map((k) => ((def.schema.properties?.[k] as { title?: string } | undefined)?.title ?? k).toLowerCase()).join(', ')}): los define la universidad y son iguales en todas las escuelas.{' '}
                    {puedeEditarUniversidad
                      ? <button type="button" onClick={() => cambiarAmbito('universidad')} className="font-semibold text-primary underline underline-offset-2">Editar lo de la universidad</button>
                      : 'Si hay un error, avisa al administrador del sistema.'}
                  </p>
                )}
                {Object.keys(propiedadesDelNivel).length === 0
                  ? <p className="rounded-lg bg-gray-50 px-3 py-4 text-sm text-gray-600">Esta página no tiene campos para este nivel. {tipo !== 'escuela' && 'Vuelve a la escuela para editar su contenido.'}</p>
                  : <FuentesContext.Provider value={fuentes}><SchemaForm schema={schemaForm} valor={borrador} onChange={setBorrador} /></FuentesContext.Provider>}
            </>
          </Tarjeta>

          {errorGuardar && <div className="mt-4"><ErrorCaja mensaje={errorGuardar} /></div>}
          <div className="sticky bottom-0 -mx-4 mt-4 flex items-center justify-end gap-3 border-t border-gray-200 bg-white px-4 py-3 sm:-mx-8 sm:px-8 xl:mx-0 xl:rounded-b-2xl xl:px-4">
            {sucio && <Boton variante="fantasma" onClick={() => { setBorrador(JSON.parse(original)); setErrorGuardar(''); }}>Descartar</Boton>}
            <Boton onClick={() => guardar()} disabled={guardando || !sucio}><Save className="h-4 w-4" /> {guardando ? 'Guardando…' : 'Guardar y publicar'}</Boton>
          </div>
        </div>

        {previa && (
          <div className="order-first min-w-0 space-y-4 xl:sticky xl:top-20 xl:order-none xl:self-start">
            {clave === 'seo'
              ? <TarjetaBuscador titulo={ef.title} descripcion={ef.description} url={`${hostDe(sitio)} › inicio`} />
              : <VistaPrevia paginas={paginasVista} ruta={rutaP} borradores={efectivo === null ? [] : [{ clave, datos: efectivo }]}
                  nota={`${info.donde} ${tipo !== 'escuela' ? `Editas el nivel «${nombres[tipo]}»: se ve cómo queda en esta escuela.` : ''}`.trim()} />}
          </div>
        )}
      </div>

      {conflicto && (
        <ModalConflicto por={conflicto.por} base={JSON.parse(original)} mio={borrador} actual={conflicto.actual} conHistorial
          etiquetas={Object.fromEntries(Object.entries(def.schema.properties ?? {}).map(([k, v]) => [k, (v as { title?: string }).title ?? k]))}
          onUsarActual={() => resolverConflicto('actual')} onCombinar={() => resolverConflicto('combinar')} onSobrescribir={() => resolverConflicto('sobrescribir')} onCerrar={() => setConflicto(null)} />
      )}

      {historial && (
        <Modal titulo="Historial de versiones" onCerrar={() => setHistorial(null)}>
          <ul className="divide-y divide-gray-100">
            {historial.map((v) => (
              <li key={v.version} className="flex items-center justify-between gap-3 py-2.5">
                <div><span className="font-semibold text-primary">Versión {v.version}</span> {v.version === version && <Insignia tono="verde">actual</Insignia>}<div className="text-xs text-gray-500">{new Date(v.fecha).toLocaleString('es-PE')}</div></div>
                {v.version !== version && <Boton variante="secundario" onClick={() => restaurar(v.version)}>Restaurar</Boton>}
              </li>
            ))}
          </ul>
        </Modal>
      )}
    </>
  );
}
