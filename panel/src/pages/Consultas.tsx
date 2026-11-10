import { useState } from 'react';
import { ChevronDown, Inbox } from 'lucide-react';
import { api, type Consulta } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { Boton, Campo, Encabezado, ErrorCaja, EsqueletoBloques, EstadoVacio, Insignia, Tarjeta, claseInput, useAviso, useCarga } from '../components/ui';

const estados = ['recibida', 'en_atencion', 'atendida', 'descartada'] as const;
// Flujo de una consulta (igual al del servidor, que es quien lo hace cumplir): desde cada estado, a cuáles se puede pasar.
const transiciones: Record<string, readonly string[]> = {
  recibida: ['en_atencion', 'atendida', 'descartada'],
  en_atencion: ['atendida', 'descartada'],
  atendida: ['en_atencion'],
  descartada: ['recibida'],
};
const tono = { recibida: 'dorado', en_atencion: 'azul', atendida: 'verde', descartada: 'gris' } as const;
const nombreEstado = { recibida: 'Sin atender', en_atencion: 'En atención', atendida: 'Atendida', descartada: 'Descartada' } as const;

function Item({ c, alGuardar }: { c: Consulta; alGuardar: () => void }) {
  const aviso = useAviso();
  const [estado, setEstado] = useState(c.estado);
  const [respuesta, setRespuesta] = useState(c.respuesta);
  const [abierta, setAbierta] = useState(false);
  const guardar = async () => {
    try {
      await api.put(`/consultas/${c.id}`, { estado, respuesta });
      aviso('ok', 'Consulta actualizada');
      alGuardar();
    } catch (e) {
      aviso('error', (e as Error).message);
    }
  };
  return (
    <Tarjeta className="!p-0">
      <button type="button" aria-expanded={abierta} onClick={() => setAbierta(!abierta)} className="flex w-full flex-wrap items-center justify-between gap-2 rounded-2xl px-5 py-4 text-left transition-colors hover:bg-gray-50">
        <div>
          <div className="font-semibold text-primary">{c.asunto || '(sin asunto)'}</div>
          <div className="text-xs text-gray-500">{c.nombre} · {c.correo} · {new Date(c.creadoEn).toLocaleString('es-PE')}</div>
        </div>
        <span className="flex items-center gap-2"><Insignia tono={tono[c.estado as keyof typeof tono] ?? 'gris'}>{nombreEstado[c.estado as keyof typeof nombreEstado] ?? c.estado}</Insignia><ChevronDown className={`h-4 w-4 text-gray-400 transition-transform ${abierta ? 'rotate-180' : ''}`} aria-hidden="true" /></span>
      </button>
      {abierta && (
        <div className="space-y-3 border-t border-gray-100 px-5 py-4">
          <p className="whitespace-pre-wrap text-sm text-ink">{c.mensaje}</p>
          <div className="grid gap-3 sm:grid-cols-[12rem_1fr]">
            <Campo etiqueta="Estado">
              <select value={estado} onChange={(e) => setEstado(e.target.value)} className={claseInput}>{estados.filter((s) => s === c.estado || (transiciones[c.estado] ?? []).includes(s)).map((s) => <option key={s} value={s}>{nombreEstado[s]}</option>)}</select>
            </Campo>
            <Campo etiqueta="Nota o respuesta (interna)"><textarea rows={2} value={respuesta} onChange={(e) => setRespuesta(e.target.value)} className={claseInput} /></Campo>
          </div>
          <Boton onClick={guardar}>Guardar</Boton>
        </div>
      )}
    </Tarjeta>
  );
}

export default function Consultas() {
  const { escuelaId } = useSesion();
  const [filtro, setFiltro] = useState('');
  const ruta = escuelaId ? `/escuelas/${escuelaId}/consultas${filtro ? `?estado=${filtro}` : ''}` : undefined;
  const { datos, cargando, error, recargar } = useCarga(() => (ruta ? api.get<Consulta[]>(ruta) : Promise.resolve([])), [ruta], ruta);
  return (
    <>
      <Encabezado titulo="Consultas" descripcion="Mensajes enviados desde el formulario de contacto del sitio." />
      <label className="mb-4 flex items-center gap-2 text-sm font-semibold text-gray-600">Estado:
        <select value={filtro} onChange={(e) => setFiltro(e.target.value)} className={`${claseInput} !w-auto`}>
          <option value="">Todas</option>{estados.map((s) => <option key={s} value={s}>{nombreEstado[s]}</option>)}
        </select>
      </label>
      {error && <div className="mb-4"><ErrorCaja mensaje={error} onReintentar={recargar} /></div>}
      {cargando && !datos ? <EsqueletoBloques /> : (datos ?? []).length === 0 ? (
        <EstadoVacio icono={Inbox} titulo={filtro ? 'No hay consultas con ese estado' : 'No hay consultas'} texto="Cuando alguien escriba desde el formulario de contacto del sitio, su mensaje aparecerá aquí." />
      ) : (
        <div className="space-y-2">{(datos ?? []).map((c) => <Item key={c.id} c={c} alGuardar={recargar} />)}</div>
      )}
    </>
  );
}
