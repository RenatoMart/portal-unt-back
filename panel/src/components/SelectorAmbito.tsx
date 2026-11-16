import { ArrowLeft } from 'lucide-react';
import type { TipoAmbito } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { Boton } from './ui';

const nombres: Record<TipoAmbito, string> = { escuela: 'Escuela', facultad: 'Facultad', universidad: 'Universidad' };
const alcance: Record<Exclude<TipoAmbito, 'escuela'>, string> = {
  facultad: 'todas las escuelas de esta facultad',
  universidad: 'todas las escuelas de la universidad',
};

/**
 * Nivel en el que se está trabajando. Dentro de una escuela NO se muestran botones de nivel: se trabaja sobre la escuela.
 * Solo quien puede editar la facultad o la universidad ve un enlace discreto para entrar al «contenido compartido»,
 * que se avisa con claridad porque lo que se cambie ahí lo ven otras escuelas.
 */
export default function SelectorAmbito({ tipo, onCambiar }: { tipo: TipoAmbito; onCambiar: (t: TipoAmbito) => void }) {
  const { ambitos, escuelaNombre } = useSesion();
  const editables = ambitos.filter((a) => a.editable);
  const compartidos = editables.filter((a) => a.tipo !== 'escuela');
  const puedeEscuela = editables.some((a) => a.tipo === 'escuela');
  if (compartidos.length === 0) return null;

  if (tipo === 'escuela' && puedeEscuela) {
    return (
      <p className="mb-3 text-xs text-gray-500">
        ¿Quieres cambiar algo que comparten varias escuelas?{' '}
        <button type="button" onClick={() => onCambiar(compartidos[0].tipo)} className="font-semibold text-primary underline underline-offset-2 hover:text-primary/80">
          Editar contenido compartido
        </button>
      </p>
    );
  }

  const actual = ambitos.find((a) => a.tipo === tipo && a.editable) ?? compartidos[0];
  const donde = actual.tipo === 'escuela' ? 'esta escuela' : alcance[actual.tipo];
  return (
    <div role="group" aria-label="Contenido compartido" className="mb-4 rounded-xl border border-gold/60 bg-gold/10 p-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="min-w-0 flex-1 text-sm font-semibold text-graphite">
          Estás editando contenido compartido: lo que cambies aquí se verá en {donde}.
        </p>
        {puedeEscuela && (
          <Boton tamano="sm" variante="secundario" onClick={() => onCambiar('escuela')}>
            <ArrowLeft className="h-3.5 w-3.5" aria-hidden="true" /> Volver a {escuelaNombre || 'la escuela'}
          </Boton>
        )}
      </div>
      {compartidos.length > 1 && (
        <div className="mt-2 flex gap-1 rounded-lg bg-white/70 p-1 sm:w-fit" role="tablist" aria-label="Nivel compartido">
          {compartidos.map((a) => (
            <button key={a.tipo} role="tab" aria-selected={a.tipo === actual.tipo} type="button" onClick={() => onCambiar(a.tipo)}
              className={`rounded-md px-3 py-1.5 text-sm font-semibold ${a.tipo === actual.tipo ? 'bg-white text-primary shadow-sm' : 'text-gray-600 hover:text-primary'}`}>
              {nombres[a.tipo]}
            </button>
          ))}
        </div>
      )}
      <p className="mt-2 text-xs text-gray-600"><strong>{actual.nombre}</strong></p>
    </div>
  );
}
