import { useMemo, useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { Building2, Copy, KeyRound, LogIn, Plug, Pencil, Plus, Power, UserPlus } from 'lucide-react';
import { api } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { Boton, Campo, ErrorCaja, EsqueletoBloques, EstadoVacio, Insignia, Modal, Tarjeta, claseInput, useAviso, useCarga, useConfirmar } from '../components/ui';

export interface EscuelaAdm {
  id: number; slug: string; nombre: string; activa: boolean; dominio: string; facultadId: number; facultadNombre: string; universidad: string;
  docentes: number; noticias: number; secciones: number; consultasNuevas: number; cuentas: number; ultimoCambio: string | null;
}
interface CuentaAdm { id: number; correo: string; nombre: string; activo: boolean; roles: { rol: string; ambitoTipo: string; ambitoId: number; ambitoNombre: string }[] }

const ROL: Record<string, string> = { superadmin: 'Superadministrador', admin: 'Administrador', editor: 'Editor' };
const fechaCorta = (s: string | null) => (s ? new Date(s).toLocaleDateString('es-PE', { day: '2-digit', month: 'short', year: 'numeric' }) : 'Sin cambios aún');
const slugDe = (t: string) => t.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');

/** Crear una escuela nueva dentro de una facultad (o crear la facultad también). */
function NuevaEscuela({ facultades, onCerrar, onHecho }: { facultades: { id: number; nombre: string }[]; onCerrar: () => void; onHecho: () => void }) {
  const aviso = useAviso();
  const { arbol } = useSesion();
  const [facultadId, setFacultadId] = useState<string>(facultades[0] ? String(facultades[0].id) : 'nueva');
  const [facultadNueva, setFacultadNueva] = useState('');
  const [nombre, setNombre] = useState('');
  const [slug, setSlug] = useState('');
  const [tocado, setTocado] = useState(false);
  const [error, setError] = useState('');
  const [enviando, setEnviando] = useState(false);
  const identificador = tocado ? slug : slugDe(nombre);

  const crear = async (e: FormEvent) => {
    e.preventDefault();
    setEnviando(true);
    setError('');
    try {
      let fid = Number(facultadId);
      if (facultadId === 'nueva') {
        const r = await api.post<{ id: number }>('/admin/facultades', { universidadId: arbol[0]?.id, nombre: facultadNueva });
        fid = r.id;
      }
      await api.post('/admin/escuelas', { facultadId: fid, nombre, slug: identificador });
      aviso('ok', 'Escuela creada. Ya puedes llenar su contenido.');
      onHecho();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setEnviando(false);
    }
  };
  return (
    <Modal titulo="Nueva escuela" onCerrar={onCerrar} ancho="max-w-lg">
      <form onSubmit={crear} className="space-y-5">
        <p className="text-sm leading-relaxed text-gray-600">La escuela nace vacía: hereda lo de su facultad y de la universidad, y luego le llenas su contenido.</p>
        <Campo etiqueta="Facultad">
          <select value={facultadId} onChange={(e) => setFacultadId(e.target.value)} className={claseInput}>
            {facultades.map((f) => <option key={f.id} value={f.id}>{f.nombre}</option>)}
            <option value="nueva">+ Otra facultad (nueva)…</option>
          </select>
        </Campo>
        {facultadId === 'nueva' && (
          <Campo etiqueta="Nombre de la facultad nueva">
            <input required value={facultadNueva} onChange={(e) => setFacultadNueva(e.target.value.slice(0, 120))} placeholder="Facultad de Ingeniería" className={claseInput} />
          </Campo>
        )}
        <Campo etiqueta="Nombre de la escuela">
          <input autoFocus required value={nombre} onChange={(e) => setNombre(e.target.value.slice(0, 120))} placeholder="Escuela Profesional de Ingeniería Civil" className={claseInput} />
        </Campo>
        <Campo etiqueta="Identificador del sitio" ayuda="Va en la dirección del sitio de esa escuela. Solo minúsculas, números y guiones.">
          <input required value={identificador} onChange={(e) => { setTocado(true); setSlug(e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, '').slice(0, 60)); }} className={claseInput} />
        </Campo>
        {error && <ErrorCaja mensaje={error} />}
        <div className="flex justify-end gap-2 border-t border-gray-100 pt-5">
          <Boton variante="fantasma" onClick={onCerrar}>Cancelar</Boton>
          <Boton type="submit" cargando={enviando} disabled={!nombre.trim() || !identificador}>Crear escuela</Boton>
        </div>
      </form>
    </Modal>
  );
}


/** Datos exactos para conectar el sitio de una escuela con este panel. */
function ConectarSitio({ e, onCerrar, onHecho }: { e: EscuelaAdm; onCerrar: () => void; onHecho: () => void }) {
  const aviso = useAviso();
  const [dominio, setDominio] = useState(e.dominio);
  const [error, setError] = useState('');
  const [enviando, setEnviando] = useState(false);
  const env = `VITE_API_URL=${window.location.origin}\nVITE_ESCUELA_SLUG=${e.slug}\nVITE_PANEL_ORIGINS=${window.location.origin}`;
  const copiar = () => navigator.clipboard.writeText(env).then(() => aviso('ok', 'Copiado'), () => aviso('error', 'No se pudo copiar'));
  const guardar = async (ev: FormEvent) => {
    ev.preventDefault();
    setEnviando(true);
    setError('');
    try { await api.put(`/admin/escuelas/${e.id}`, { nombre: e.nombre, activa: e.activa, dominio }); aviso('ok', 'Dirección del sitio guardada'); onHecho(); } catch (er) { setError((er as Error).message); } finally { setEnviando(false); }
  };
  return (
    <Modal titulo={`Conectar el sitio de ${e.nombre}`} onCerrar={onCerrar} ancho="max-w-2xl">
      <ol className="list-decimal space-y-4 pl-5 text-sm leading-relaxed text-gray-700">
        <li>En el proyecto del sitio de esta escuela (una copia de la plantilla), crea el archivo <code className="rounded bg-gray-100 px-1">.env</code> con estas líneas:
          <pre className="mt-2 overflow-x-auto rounded-xl bg-ink p-3 text-xs text-white">{env}</pre>
          <Boton tamano="sm" variante="secundario" className="mt-2" onClick={copiar}><Copy className="h-3.5 w-3.5" /> Copiar</Boton>
        </li>
        <li>
          <form onSubmit={guardar}>
            <Campo etiqueta="Dirección donde se publicará el sitio" ayuda="Solo la dirección, sin ruta. Al guardarla, el sitio queda autorizado para conectarse y la vista previa del panel lo usa; no hay que tocar la configuración del servidor.">
              <input value={dominio} onChange={(x) => setDominio(x.target.value)} placeholder="https://agroindustrial.unitru.edu.pe" className={claseInput} inputMode="url" />
            </Campo>
            {error && <div className="mt-2"><ErrorCaja mensaje={error} /></div>}
            <Boton type="submit" tamano="sm" className="mt-2" cargando={enviando}>Guardar dirección</Boton>
          </form>
        </li>
        <li>Llena el contenido desde «Entrar a la escuela». Todo lo que guardes aparece en ese sitio al instante.</li>
        <li>Deja la carpeta <code className="rounded bg-gray-100 px-1">profiles/</code> del sitio en blanco (copia de <code className="rounded bg-gray-100 px-1">_template</code>): si algo no está cargado, el sitio muestra eso, y así no aparecen datos de otra escuela.</li>
      </ol>
      <div className="mt-5 flex justify-end border-t border-gray-100 pt-4"><Boton onClick={onCerrar}>Cerrar</Boton></div>
    </Modal>
  );
}

function RenombrarEscuela({ e, onCerrar, onHecho }: { e: EscuelaAdm; onCerrar: () => void; onHecho: () => void }) {
  const aviso = useAviso();
  const [nombre, setNombre] = useState(e.nombre);
  const [error, setError] = useState('');
  const [enviando, setEnviando] = useState(false);
  const guardar = async (ev: FormEvent) => {
    ev.preventDefault();
    setEnviando(true);
    try { await api.put(`/admin/escuelas/${e.id}`, { nombre, activa: e.activa, dominio: e.dominio }); aviso('ok', 'Nombre actualizado'); onHecho(); } catch (err) { setError((err as Error).message); } finally { setEnviando(false); }
  };
  return (
    <Modal titulo="Cambiar el nombre" onCerrar={onCerrar} ancho="max-w-md">
      <form onSubmit={guardar} className="space-y-5">
        <Campo etiqueta="Nombre de la escuela"><input autoFocus required value={nombre} onChange={(x) => setNombre(x.target.value.slice(0, 120))} className={claseInput} /></Campo>
        <p className="text-xs text-gray-500">El identificador del sitio (<strong>{e.slug}</strong>) no cambia, para no romper el enlace.</p>
        {error && <ErrorCaja mensaje={error} />}
        <div className="flex justify-end gap-2 border-t border-gray-100 pt-5"><Boton variante="fantasma" onClick={onCerrar}>Cancelar</Boton><Boton type="submit" cargando={enviando} disabled={!nombre.trim()}>Guardar</Boton></div>
      </form>
    </Modal>
  );
}

export function TabEscuelas() {
  const { escuelaId, elegirEscuela, recargarArbol } = useSesion();
  const navegar = useNavigate();
  const aviso = useAviso();
  const confirmar = useConfirmar();
  const { datos, cargando, error, recargar } = useCarga(() => api.get<EscuelaAdm[]>('/admin/escuelas'), [], '/admin/escuelas');
  const [nueva, setNueva] = useState(false);
  const [renombrar, setRenombrar] = useState<EscuelaAdm | null>(null);
  const [conectar, setConectar] = useState<EscuelaAdm | null>(null);
  const grupos = useMemo(() => {
    const m = new Map<number, { id: number; nombre: string; escuelas: EscuelaAdm[] }>();
    for (const e of datos ?? []) {
      if (!m.has(e.facultadId)) m.set(e.facultadId, { id: e.facultadId, nombre: e.facultadNombre, escuelas: [] });
      m.get(e.facultadId)!.escuelas.push(e);
    }
    return [...m.values()];
  }, [datos]);
  const refrescar = async () => { setNueva(false); setRenombrar(null); await recargarArbol(); recargar(); };

  const editar = (e: EscuelaAdm, ruta = '/escuela') => { elegirEscuela(e.id); navegar(ruta); };
  const alternar = async (e: EscuelaAdm) => {
    if (e.activa && !(await confirmar({ titulo: `¿Desactivar ${e.nombre}?`, texto: 'Su sitio deja de mostrarse y desaparece de la lista de escuelas. Nada se borra: puedes activarla de nuevo.', confirmar: 'Desactivar', peligro: true }))) return;
    try { await api.put(`/admin/escuelas/${e.id}`, { nombre: e.nombre, activa: !e.activa, dominio: e.dominio }); aviso('ok', e.activa ? 'Escuela desactivada' : 'Escuela activada'); await refrescar(); } catch (er) { aviso('error', (er as Error).message); }
  };
  const facultades = grupos.map((g) => ({ id: g.id, nombre: g.nombre }));

  return (
    <>
      <div className="mb-4 flex justify-end"><Boton onClick={() => setNueva(true)}><Plus className="h-4 w-4" /> Nueva escuela</Boton></div>
      {error && <div className="mb-4"><ErrorCaja mensaje={error} onReintentar={recargar} /></div>}
      {cargando && !datos ? <EsqueletoBloques /> : grupos.length === 0 ? (
        <EstadoVacio icono={Building2} titulo="Aún no hay escuelas" accion={<Boton onClick={() => setNueva(true)}><Plus className="h-4 w-4" /> Crear la primera</Boton>} />
      ) : grupos.map((g) => (
        <section key={g.id} className="mb-8">
          <h2 className="mb-3 text-xs font-bold uppercase tracking-wider text-gray-500">{g.nombre}</h2>
          <div className="grid gap-4 md:grid-cols-2">
            {g.escuelas.map((e) => (
              <Tarjeta key={e.id} className={`flex flex-col ${e.activa ? '' : 'opacity-70'}`}>
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <h3 className="font-display text-lg font-bold leading-snug text-primary">{e.nombre}</h3>
                    <p className="text-xs text-gray-500">/{e.slug}</p>
                  </div>
                  <div className="flex shrink-0 flex-wrap justify-end gap-1.5">
                    {e.id === escuelaId && <Insignia tono="azul">Editando ahora</Insignia>}
                    {!e.activa && <Insignia>Desactivada</Insignia>}
                  </div>
                </div>
                <dl className="mt-4 grid grid-cols-4 gap-2 text-center">
                  {[['Docentes', e.docentes], ['Noticias', e.noticias], ['Secciones', e.secciones], ['Consultas', e.consultasNuevas]].map(([t, n]) => (
                    <div key={t as string} className="rounded-xl bg-gray-50 px-2 py-2.5">
                      <dd className={`font-display text-xl font-bold ${t === 'Consultas' && (n as number) > 0 ? 'text-gold-deep' : 'text-ink'}`}>{n}</dd>
                      <dt className="text-[11px] text-gray-600">{t === 'Consultas' ? 'Por atender' : t}</dt>
                    </div>
                  ))}
                </dl>
                <p className="mt-3 text-xs text-gray-500">Último cambio: {fechaCorta(e.ultimoCambio)} · {e.cuentas} {e.cuentas === 1 ? 'cuenta' : 'cuentas'}</p>
                <div className="mt-4 flex flex-wrap items-center gap-2 border-t border-gray-100 pt-4">
                  <Boton tamano="sm" onClick={() => editar(e)} disabled={!e.activa}><LogIn className="h-3.5 w-3.5" /> Entrar a la escuela</Boton>
                  <Boton tamano="sm" variante="secundario" onClick={() => editar(e, '/contenido')} disabled={!e.activa}>Contenido</Boton>
                  <Boton tamano="sm" variante="secundario" onClick={() => editar(e, '/noticias')} disabled={!e.activa}>Noticias</Boton>
                  <Boton tamano="sm" variante="secundario" onClick={() => editar(e, '/docentes')} disabled={!e.activa}>Docentes</Boton>
                  <span className="ml-auto flex gap-1">
                    <button type="button" onClick={() => setConectar(e)} className="grid h-8 w-8 place-items-center rounded-lg text-gray-500 hover:bg-gray-100 hover:text-primary" title="Conectar el sitio" aria-label={`Conectar el sitio de ${e.nombre}`}><Plug className="h-4 w-4" /></button>
                    <button type="button" onClick={() => setRenombrar(e)} className="grid h-8 w-8 place-items-center rounded-lg text-gray-500 hover:bg-gray-100 hover:text-primary" title="Cambiar nombre" aria-label={`Cambiar el nombre de ${e.nombre}`}><Pencil className="h-4 w-4" /></button>
                    <button type="button" onClick={() => alternar(e)} className="grid h-8 w-8 place-items-center rounded-lg text-gray-500 hover:bg-gray-100 hover:text-danger" title={e.activa ? 'Desactivar' : 'Activar'} aria-label={e.activa ? `Desactivar ${e.nombre}` : `Activar ${e.nombre}`}><Power className="h-4 w-4" /></button>
                  </span>
                </div>
              </Tarjeta>
            ))}
          </div>
        </section>
      ))}
      {nueva && <NuevaEscuela facultades={facultades} onCerrar={() => setNueva(false)} onHecho={refrescar} />}
      {conectar && <ConectarSitio e={conectar} onCerrar={() => setConectar(null)} onHecho={async () => { setConectar(null); await recargarArbol(); recargar(); }} />}
      {renombrar && <RenombrarEscuela e={renombrar} onCerrar={() => setRenombrar(null)} onHecho={refrescar} />}
    </>
  );
}

function NuevaCuenta({ escuelas, onCerrar, onHecho }: { escuelas: EscuelaAdm[]; onCerrar: () => void; onHecho: () => void }) {
  const aviso = useAviso();
  const { arbol } = useSesion();
  const [nombre, setNombre] = useState('');
  const [correo, setCorreo] = useState('');
  const [clave, setClave] = useState('');
  const [rol, setRol] = useState('editor');
  const [lugar, setLugar] = useState(escuelas[0] ? `escuela:${escuelas[0].id}` : '');
  const [error, setError] = useState('');
  const [enviando, setEnviando] = useState(false);
  const facultades = useMemo(() => arbol.flatMap((u) => u.facultades.map((f) => ({ id: f.id, nombre: f.nombre }))), [arbol]);
  const crear = async (e: FormEvent) => {
    e.preventDefault();
    const [tipo, id] = lugar.split(':');
    setEnviando(true);
    setError('');
    try { await api.post('/admin/cuentas', { nombre, correo, clave, rol, ambitoTipo: tipo, ambitoId: Number(id) }); aviso('ok', 'Cuenta creada'); onHecho(); } catch (err) { setError((err as Error).message); } finally { setEnviando(false); }
  };
  return (
    <Modal titulo="Nueva cuenta" onCerrar={onCerrar} ancho="max-w-lg">
      <form onSubmit={crear} className="space-y-5">
        <div className="grid gap-4 sm:grid-cols-2">
          <Campo etiqueta="Nombre"><input autoFocus required value={nombre} onChange={(e) => setNombre(e.target.value.slice(0, 120))} className={claseInput} /></Campo>
          <Campo etiqueta="Correo"><input type="email" required value={correo} onChange={(e) => setCorreo(e.target.value)} placeholder="nombre@unitru.edu.pe" className={claseInput} /></Campo>
        </div>
        <Campo etiqueta="Contraseña inicial" ayuda="Mínimo 12 caracteres. Entrégasela a la persona por un medio seguro.">
          <input type="text" required minLength={12} value={clave} onChange={(e) => setClave(e.target.value)} autoComplete="off" className={claseInput} />
        </Campo>
        <div className="grid gap-4 sm:grid-cols-2">
          <Campo etiqueta="Dónde trabaja">
            <select value={lugar} onChange={(e) => setLugar(e.target.value)} className={claseInput}>
              <optgroup label="Una escuela">{escuelas.map((e) => <option key={e.id} value={`escuela:${e.id}`}>{e.nombre}</option>)}</optgroup>
              <optgroup label="Toda una facultad">{facultades.map((f) => <option key={f.id} value={`facultad:${f.id}`}>{f.nombre}</option>)}</optgroup>
            </select>
          </Campo>
          <Campo etiqueta="Rol" ayuda={rol === 'admin' ? 'Edita todo lo de ese lugar.' : 'Edita el contenido de ese lugar.'}>
            <select value={rol} onChange={(e) => setRol(e.target.value)} className={claseInput}><option value="editor">Editor</option><option value="admin">Administrador</option></select>
          </Campo>
        </div>
        {error && <ErrorCaja mensaje={error} />}
        <div className="flex justify-end gap-2 border-t border-gray-100 pt-5"><Boton variante="fantasma" onClick={onCerrar}>Cancelar</Boton><Boton type="submit" cargando={enviando} disabled={!lugar || clave.length < 12}>Crear cuenta</Boton></div>
      </form>
    </Modal>
  );
}

function CambiarClave({ c, onCerrar, onHecho }: { c: CuentaAdm; onCerrar: () => void; onHecho: () => void }) {
  const aviso = useAviso();
  const [clave, setClave] = useState('');
  const [error, setError] = useState('');
  const [enviando, setEnviando] = useState(false);
  const guardar = async (e: FormEvent) => {
    e.preventDefault();
    setEnviando(true);
    try { await api.put(`/admin/cuentas/${c.id}`, { clave }); aviso('ok', 'Contraseña cambiada. Sus sesiones abiertas se cerraron.'); onHecho(); } catch (err) { setError((err as Error).message); } finally { setEnviando(false); }
  };
  return (
    <Modal titulo={`Nueva contraseña para ${c.nombre}`} onCerrar={onCerrar} ancho="max-w-md">
      <form onSubmit={guardar} className="space-y-5">
        <Campo etiqueta="Contraseña nueva" ayuda="Mínimo 12 caracteres. Al guardarla se cierran sus sesiones abiertas."><input autoFocus required minLength={12} value={clave} onChange={(e) => setClave(e.target.value)} autoComplete="off" className={claseInput} /></Campo>
        {error && <ErrorCaja mensaje={error} />}
        <div className="flex justify-end gap-2 border-t border-gray-100 pt-5"><Boton variante="fantasma" onClick={onCerrar}>Cancelar</Boton><Boton type="submit" cargando={enviando} disabled={clave.length < 12}>Cambiar</Boton></div>
      </form>
    </Modal>
  );
}

export function TabCuentas() {
  const aviso = useAviso();
  const confirmar = useConfirmar();
  const { usuario } = useSesion();
  const cuentas = useCarga(() => api.get<CuentaAdm[]>('/admin/cuentas'), [], '/admin/cuentas');
  const escuelas = useCarga(() => api.get<EscuelaAdm[]>('/admin/escuelas'), [], '/admin/escuelas');
  const [nueva, setNueva] = useState(false);
  const [clave, setClave] = useState<CuentaAdm | null>(null);
  const alternar = async (c: CuentaAdm) => {
    if (c.activo && !(await confirmar({ titulo: `¿Desactivar la cuenta de ${c.nombre}?`, texto: 'No podrá entrar al panel. Puedes activarla de nuevo.', confirmar: 'Desactivar', peligro: true }))) return;
    try { await api.put(`/admin/cuentas/${c.id}`, { activo: !c.activo }); aviso('ok', c.activo ? 'Cuenta desactivada' : 'Cuenta activada'); cuentas.recargar(); } catch (e) { aviso('error', (e as Error).message); }
  };
  return (
    <>
      <div className="mb-4 flex justify-end"><Boton onClick={() => setNueva(true)} disabled={!escuelas.datos}><UserPlus className="h-4 w-4" /> Nueva cuenta</Boton></div>
      {cuentas.error && <div className="mb-4"><ErrorCaja mensaje={cuentas.error} onReintentar={cuentas.recargar} /></div>}
      {cuentas.cargando && !cuentas.datos ? <EsqueletoBloques /> : (
        <div className="grid gap-3">
          {(cuentas.datos ?? []).map((c) => (
            <Tarjeta key={c.id} className={`flex flex-wrap items-center gap-4 ${c.activo ? '' : 'opacity-70'}`}>
              <span aria-hidden="true" className="grid h-10 w-10 shrink-0 place-items-center rounded-full bg-primary/10 text-sm font-bold text-primary">{c.nombre.split(/\s+/).slice(0, 2).map((x) => x[0]?.toUpperCase()).join('')}</span>
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2"><span className="font-semibold text-ink">{c.nombre}</span>{c.id === usuario?.id && <Insignia tono="azul">Tú</Insignia>}{!c.activo && <Insignia>Desactivada</Insignia>}</div>
                <div className="truncate text-sm text-gray-600">{c.correo}</div>
                <div className="mt-1 flex flex-wrap gap-1.5">
                  {c.roles.map((r, i) => <Insignia key={i} tono={r.rol === 'superadmin' ? 'dorado' : 'gris'}>{ROL[r.rol] ?? r.rol} · {r.rol === 'superadmin' ? 'todas las escuelas' : r.ambitoNombre}</Insignia>)}
                </div>
              </div>
              {!c.roles.some((r) => r.rol === 'superadmin') && (
                <div className="flex gap-2">
                  <Boton tamano="sm" variante="secundario" onClick={() => setClave(c)}><KeyRound className="h-3.5 w-3.5" /> Contraseña</Boton>
                  <Boton tamano="sm" variante="fantasma" onClick={() => alternar(c)}>{c.activo ? 'Desactivar' : 'Activar'}</Boton>
                </div>
              )}
            </Tarjeta>
          ))}
        </div>
      )}
      {nueva && escuelas.datos && <NuevaCuenta escuelas={escuelas.datos.filter((e) => e.activa)} onCerrar={() => setNueva(false)} onHecho={() => { setNueva(false); cuentas.recargar(); escuelas.recargar(); }} />}
      {clave && <CambiarClave c={clave} onCerrar={() => setClave(null)} onHecho={() => setClave(null)} />}
    </>
  );
}

