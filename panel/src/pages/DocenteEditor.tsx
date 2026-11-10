import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { ArrowLeft, Save, Trash2, X } from 'lucide-react';
import { api, comoConflicto, type Docente, type JsonSchema } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { SchemaForm } from '../components/SchemaForm';
import EncuadreFoto from '../components/EncuadreFoto';
import VistaPrevia from '../components/VistaPrevia';
import { AvisoCambioAjeno, Colaboradores, ModalConflicto, combinar } from '../components/Colaboracion';
import { useSala } from '../lib/useSala';
import { BotonPrevia, ConPrevia, esAncho } from '../components/ConPrevia';
import { Boton, EsqueletoBloques, Encabezado, ErrorCaja, Tarjeta, useAviso, useCarga, useConfirmar } from '../components/ui';

const esquema: JsonSchema = {
  type: 'object',
  properties: {
    nombre: { type: 'string', title: 'Nombre completo' },
    grado: { type: 'string', title: 'Grado (Dr., Mg., Ing.…)' },
    departamento: { type: 'string', title: 'Departamento académico' },
    cursoPrincipal: { type: 'string', title: 'Curso, área o cargo principal (se ve en la tarjeta)' },
    condicion: { type: 'string', title: 'Condición', enum: ['Nombrado', 'Contratado'] },
    investigador: { type: 'boolean', title: 'Es investigador' },
    categoriaInvestigacion: { type: 'string', title: 'Categoría (p. ej. RENACYT · Nivel VI)' },
    especialidades: { type: 'array', title: 'Especialidades', items: { type: 'string' } },
    foto: { type: 'string', title: 'Foto', 'x-ui': 'media' },
    orden: { type: 'integer', title: 'Posición en la lista (0 = primero)' },
    publicado: { type: 'boolean', title: 'Visible en el sitio' },
  },
};

/** Forma que consume el sitio (igual a la que arma el backend en el perfil público). */
const aPublico = (d: Partial<Docente>) => ({
  nombre: d.nombre ?? '', grado: d.grado ?? '', departamento: d.departamento ?? '', cursoPrincipal: d.cursoPrincipal ?? '',
  especialidades: d.especialidades ?? [], foto: d.foto || null, fotoPosicion: d.fotoPosicion || undefined,
  investigador: !!d.investigador, categoriaInvestigacion: d.investigador ? d.categoriaInvestigacion || undefined : undefined,
  condicion: d.condicion || undefined,
});

export default function DocenteEditor() {
  const { id = 'nuevo' } = useParams();
  const nuevo = id === 'nuevo';
  const { escuelaId } = useSesion();
  const navegar = useNavigate();
  const cancelar = async () => {
    if (inicial !== null && JSON.stringify(d) !== inicial && !(await confirmar({ titulo: '¿Salir sin guardar?', texto: 'Los cambios de este docente se perderán.', confirmar: 'Salir sin guardar', peligro: true }))) return;
    navegar('/docentes');
  };
  const aviso = useAviso();
  const confirmar = useConfirmar();
  const [d, setD] = useState<Record<string, unknown>>({ publicado: true, especialidades: [], investigador: false, orden: 0 });
  const [cargando, setCargando] = useState(!nuevo);
  const [error, setError] = useState('');
  const [guardando, setGuardando] = useState(false);
  const [fallo, setFallo] = useState(false);
  const [intento, setIntento] = useState(0);
  const [inicial, setInicial] = useState<string | null>(null);
  const [ajeno, setAjeno] = useState<{ por: string; version: number } | null>(null);
  const [conflicto, setConflicto] = useState<{ por: string; actual: Record<string, unknown> } | null>(null);
  const [previa, setPrevia] = useState(esAncho);
  const todos = useCarga(() => (escuelaId ? api.get<Docente[]>(`/escuelas/${escuelaId}/docentes`) : Promise.resolve([])), [escuelaId]);

  useEffect(() => {
    if (nuevo) return;
    api.get<Docente>(`/docentes/${id}`).then((x) => setD({ ...x })).catch((e: Error) => { setError(e.message); setFallo(true); }).finally(() => setCargando(false));
  }, [id, nuevo, intento]);

  // Lista pública con este docente tal como queda en el formulario (sin guardar).
  const borradores = useMemo(() => {
    const otros = (todos.datos ?? []).filter((x) => String(x.id) !== id && x.publicado);
    const actual = d as unknown as Docente;
    const lista = actual.publicado !== false && actual.nombre ? [...otros, { ...actual, id: Number(id) || 0 }] : otros;
    lista.sort((a, b) => (a.orden ?? 0) - (b.orden ?? 0) || a.id - b.id);
    return [{ clave: 'docentes', datos: lista.map(aPublico) }];
  }, [todos.datos, d, id]);

  const guardar = async (cuerpo: Record<string, unknown> = d) => {
    setGuardando(true);
    setError('');
    try {
      if (nuevo) await api.post(`/escuelas/${escuelaId}/docentes`, cuerpo);
      else await api.put(`/docentes/${id}`, cuerpo);
      aviso('ok', 'Docente guardado');
      navegar('/docentes');
    } catch (e) {
      const c = comoConflicto<Record<string, unknown>>(e);
      if (c) setConflicto({ por: c.por, actual: c.actual });
      else setError((e as Error).message);
    } finally {
      setGuardando(false);
    }
  };
  const eliminar = async () => {
    if (!(await confirmar({ titulo: '¿Eliminar este docente?', texto: 'Se borra por completo y deja de verse en el sitio. Si solo quieres ocultarlo, desmarca «Visible en el sitio».', confirmar: 'Eliminar docente', peligro: true }))) return;
    try {
      await api.del(`/docentes/${id}`);
      aviso('ok', 'Docente eliminado');
      navegar('/docentes');
    } catch (e) {
      setError((e as Error).message);
    }
  };

  useEffect(() => { if (!cargando && inicial === null) setInicial(JSON.stringify(d)); }, [cargando, inicial, d]);

  const sucio = inicial !== null && JSON.stringify(d) !== inicial;
  const recargar = () => { setCargando(true); setInicial(null); setAjeno(null); setIntento((i) => i + 1); };
  // Tiempo real: quién más está aquí y avisos cuando alguien guarda o elimina.
  const { otros } = useSala(nuevo ? null : `docente:${id}`, (m) => {
    if (m.tipo !== 'cambio') return;
    if (m.accion === 'eliminado') { aviso('error', `${m.por.nombre} eliminó a este docente.`); navegar('/docentes'); return; }
    if (!sucio) { recargar(); aviso('ok', `${m.por.nombre} guardó cambios. Esta pantalla se actualizó.`); }
    else setAjeno({ por: m.por.nombre, version: m.version });
  });
  const resolverConflicto = (como: 'actual' | 'combinar' | 'sobrescribir') => {
    if (!conflicto) return;
    const { actual } = conflicto;
    setConflicto(null);
    setAjeno(null);
    if (como === 'actual') { setD(actual); setInicial(JSON.stringify(actual)); }
    else if (como === 'combinar') {
      const unido = { ...(combinar(JSON.parse(inicial ?? '{}'), d, actual) as Record<string, unknown>), version: actual.version };
      setD(unido); setInicial(JSON.stringify(actual)); // queda «sin guardar»: se revisa y se guarda
    } else void guardar({ ...d, version: actual.version });
  };

  if (cargando) return <EsqueletoBloques n={3} />;
  if (fallo) {
    return (
      <>
        <Link to="/docentes" className="mb-3 inline-flex items-center gap-1 text-sm font-semibold text-primary hover:underline"><ArrowLeft className="h-4 w-4" /> Volver</Link>
        <ErrorCaja mensaje={`No se pudo cargar el docente: ${error}`} />
        <Boton className="mt-4" onClick={() => { setFallo(false); setError(''); setCargando(true); setIntento(intento + 1); }}>Reintentar</Boton>
      </>
    );
  }
  return (
    <>
      <Link to="/docentes" className="mb-3 inline-flex items-center gap-1 text-sm font-semibold text-primary hover:underline"><ArrowLeft className="h-4 w-4" /> Docentes</Link>
      <Encabezado titulo={nuevo ? 'Nuevo docente' : String(d.nombre ?? 'Docente')} acciones={<BotonPrevia abierta={previa} onClick={() => setPrevia(!previa)} />} />
      {(otros.length > 0 || ajeno) && (
        <div className="mb-4 space-y-2">
          <Colaboradores otros={otros} />
          {ajeno && <AvisoCambioAjeno por={ajeno.por} version={ajeno.version} />}
        </div>
      )}
      <ConPrevia abierta={previa} panel={<VistaPrevia paginas={[{ etiqueta: 'Plana docente', ruta: '/organizacion/docentes' }]} borradores={borradores}
        nota="Plana docente. Pasa el cursor sobre la tarjeta para ver las especialidades. Si «Visible en el sitio» está apagado, el docente no aparece." />}>
        <Tarjeta><SchemaForm schema={esquema} valor={d} onChange={(v) => setD(v as Record<string, unknown>)} /></Tarjeta>
        {typeof d.foto === 'string' && d.foto && (
          <Tarjeta className="mt-4">
            <h2 className="mb-1 font-bold text-primary">Encuadre de la foto</h2>
            <p className="mb-3 text-sm text-gray-600">Mueve la foto dentro del recuadro hasta que el rostro quede bien encajado.</p>
            <EncuadreFoto foto={d.foto} valor={d.fotoPosicion as string | undefined} onChange={(v) => setD({ ...d, fotoPosicion: v })} />
          </Tarjeta>
        )}
        {error && <div className="mt-4"><ErrorCaja mensaje={error} /></div>}
        <div className="mt-4 flex justify-between gap-3">
          {!nuevo ? <Boton variante="peligro" onClick={eliminar}><Trash2 className="h-4 w-4" /> Eliminar</Boton> : <span />}
          <div className="flex gap-2">
            <Boton variante="secundario" onClick={cancelar}><X className="h-4 w-4" /> No guardar</Boton>
            <Boton onClick={() => guardar()} disabled={guardando || !String(d.nombre ?? '').trim()}><Save className="h-4 w-4" /> {guardando ? 'Guardando…' : 'Guardar'}</Boton>
          </div>
        </div>
      </ConPrevia>
      {conflicto && (
        <ModalConflicto por={conflicto.por} base={JSON.parse(inicial ?? '{}')} mio={d} actual={conflicto.actual}
          etiquetas={{ nombre: 'Nombre', grado: 'Grado', departamento: 'Departamento', cursoPrincipal: 'Curso o cargo', condicion: 'Condición', investigador: 'Es investigador', categoriaInvestigacion: 'Categoría', especialidades: 'Especialidades', foto: 'Foto', fotoPosicion: 'Encuadre de la foto', orden: 'Posición en la lista', publicado: 'Visible en el sitio' }}
          onUsarActual={() => resolverConflicto('actual')} onCombinar={() => resolverConflicto('combinar')} onSobrescribir={() => resolverConflicto('sobrescribir')} onCerrar={() => setConflicto(null)} />
      )}
    </>
  );
}
