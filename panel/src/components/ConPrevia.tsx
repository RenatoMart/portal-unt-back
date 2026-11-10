import type { ReactNode } from 'react';
import { Eye, EyeOff } from 'lucide-react';
import { Boton } from './ui';

export const esAncho = () => window.matchMedia('(min-width: 1280px)').matches;

/** Formulario a la izquierda y vista previa fija a la derecha (arriba en pantallas pequeñas). */
export function ConPrevia({ abierta, panel, children }: { abierta: boolean; panel: ReactNode; children: ReactNode }) {
  return (
    <div className={`flex flex-col gap-6 ${abierta ? 'xl:grid xl:grid-cols-2' : ''}`}>
      <div className="min-w-0">{children}</div>
      {abierta && <div className="order-first min-w-0 xl:sticky xl:top-20 xl:order-none xl:self-start">{panel}</div>}
    </div>
  );
}

export function BotonPrevia({ abierta, onClick }: { abierta: boolean; onClick: () => void }) {
  return (
    <Boton variante="secundario" onClick={onClick} aria-pressed={abierta}>
      {abierta ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />} {abierta ? 'Ocultar vista previa' : 'Vista previa'}
    </Boton>
  );
}
