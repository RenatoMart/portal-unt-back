import { useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { BookOpen, ChevronRight, Plus } from 'lucide-react';
import { api, type Plan } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { Boton, Campo, Encabezado, ErrorCaja, EsqueletoBloques, EstadoVacio, Insignia, Modal, Tarjeta, claseInput, useAviso, useCarga, useConfirmar } from '../components/ui';

/** Ventana para crear un plan: tres datos, con lo que ya se sabe prellenado. */
function NuevoPlan({ escuelaId, onCerrar, onCreado }: { escuelaId: number; onCerrar: () => void; onCreado: () => void }) {
  const aviso = useAviso();
  const [anio, setAnio] = useState(String(new Date().getFullYear()));
  const [version, setVersion] = useState('1.0');
  const [nombre, setNombre] = useState('');
  const [enviando, setEnviando] = useState(false);
  const [error, setError] = useState('');
  const anioNum = Number(anio);
  const anioValido = Number.isInteger(anioNum) && anioNum >= 1990 && anioNum <= 2100;

  const crear = async (e: FormEvent) => {
    e.preventDefault();
    if (!anioValido) { setError('Escribe un año entre 1990 y 2100.'); return; }
    setEnviando(true);
    setError('');
    try {
      await api.post(`/escuelas/${escuelaId}/planes`, { anio: anioNum, version: version.trim() || '1.0', nombre: nombre.trim() });
      aviso('ok', 'Plan creado. Ahora agrega sus cursos.');
      onCreado();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setEnviando(false);
    }
  };

  return (
    <Modal titulo="Nuevo plan de estudios" onCerrar={onCerrar} ancho="max-w-md">
      <form onSubmit={crear} className="space-y-5">
        <p className="text-sm leading-relaxed text-gray-600">Un plan agrupa los cursos de la malla curricular. Lo creas vacío y después agregas los cursos uno por uno.</p>
        <div className="grid grid-cols-2 gap-4">
          <Campo etiqueta="Año del plan" ayuda="Año de aprobación, p. ej. 2018.">
            <input inputMode="numeric" autoFocus required value={anio} onChange={(e) => setAnio(e.target.value.replace(/\D/g, '').slice(0, 4))} aria-invalid={!anioValido} className={claseInput} />
          </Campo>
          <Campo etiqueta="Versión" ayuda="Si hubo ajustes: 1.1, 2.0…">
            <input value={version} onChange={(e) => setVersion(e.target.value.slice(0, 12))} className={claseInput} />
          </Campo>
        </div>
        <Campo etiqueta="Nombre (opcional)" ayuda="Se muestra junto al año en el panel.">
          <input value={nombre} onChange={(e) => setNombre(e.target.value.slice(0, 120))} placeholder={`Plan de estudios ${anio || ''}`.trim()} className={claseInput} />
        </Campo>
        {error && <ErrorCaja mensaje={error} />}
        <div className="flex justify-end gap-2 border-t border-gray-100 pt-5">
          <Boton variante="fantasma" onClick={onCerrar}>Cancelar</Boton>
          <Boton type="submit" cargando={enviando} disabled={!anioValido}>Crear plan</Boton>
        </div>
      </form>
    </Modal>
  );
}

export default function PlanesLista() {
  const { escuelaId } = useSesion();
  const aviso = useAviso();
  const confirmar = useConfirmar();
  const ruta = escuelaId ? `/escuelas/${escuelaId}/planes` : undefined;
  const { datos, cargando, error, recargar } = useCarga(() => (ruta ? api.get<Plan[]>(ruta) : Promise.resolve([])), [ruta], ruta);
  const [creando, setCreando] = useState(false);

  const vigente = async (p: Plan) => {
    if (!(await confirmar({ titulo: `¿Usar el plan ${p.anio} en el sitio?`, texto: 'La malla curricular que ven los visitantes saldrá de este plan. Puedes cambiarlo cuando quieras.', confirmar: 'Marcar como vigente' }))) return;
    try { await api.post(`/planes/${p.id}/vigente`); aviso('ok', 'Plan vigente actualizado'); recargar(); } catch (e) { aviso('error', (e as Error).message); }
  };
  const eliminar = async (p: Plan) => {
    if (!(await confirmar({ titulo: `¿Eliminar el plan ${p.anio}?`, texto: `Se borrarán también sus ${p.numCursos} cursos. Esta acción no se puede deshacer.`, confirmar: 'Eliminar plan', peligro: true }))) return;
    try { await api.del(`/planes/${p.id}`); aviso('ok', 'Plan eliminado'); recargar(); } catch (e) { aviso('error', (e as Error).message); }
  };
  const botonNuevo = <Boton onClick={() => setCreando(true)}><Plus className="h-4 w-4" /> Nuevo plan</Boton>;

  return (
    <>
      <Encabezado titulo="Plan de estudios" descripcion="La malla curricular del sitio sale del plan marcado como vigente." acciones={botonNuevo} />
      {error && <div className="mb-4"><ErrorCaja mensaje={error} onReintentar={recargar} /></div>}
      {cargando && !datos ? <EsqueletoBloques /> : (datos ?? []).length === 0 ? (
        <EstadoVacio icono={BookOpen} titulo="Aún no hay planes de estudio" texto="Crea el plan (por ejemplo 2018), agrega sus cursos y márcalo como vigente para que se muestre la malla en el sitio." accion={botonNuevo} />
      ) : (
        <div className="grid gap-3">
          {(datos ?? []).map((p) => (
            <Tarjeta key={p.id} className="flex flex-wrap items-center justify-between gap-4">
              <Link to={`/plan/${p.id}`} className="group flex min-w-0 flex-1 items-center gap-4">
                <span className="grid h-12 w-12 shrink-0 place-items-center rounded-xl bg-primary/10 font-display text-lg font-bold text-primary">{String(p.anio).slice(2)}</span>
                <span className="min-w-0">
                  <span className="flex flex-wrap items-center gap-2">
                    <span className="font-display text-lg font-bold text-primary group-hover:underline">Plan {p.anio} · v{p.version}</span>
                    {p.vigente && <Insignia tono="verde">Vigente en el sitio</Insignia>}
                  </span>
                  <span className="block truncate text-sm text-gray-600">{p.nombre || 'Sin nombre'} · {p.numCursos} cursos</span>
                </span>
                <ChevronRight className="ml-auto h-5 w-5 shrink-0 text-gray-400 transition-transform group-hover:translate-x-0.5" aria-hidden="true" />
              </Link>
              <div className="flex flex-wrap items-center gap-2">
                {!p.vigente && <Boton variante="secundario" tamano="sm" onClick={() => vigente(p)}>Usar en el sitio</Boton>}
                {!p.vigente && <Boton variante="fantasma" tamano="sm" onClick={() => eliminar(p)}>Eliminar</Boton>}
              </div>
            </Tarjeta>
          ))}
        </div>
      )}
      {creando && escuelaId && <NuevoPlan escuelaId={escuelaId} onCerrar={() => setCreando(false)} onCreado={() => { setCreando(false); recargar(); }} />}
    </>
  );
}
