import { useEffect, useRef, useState } from 'react';
import { alCambiarConexion, suscribir, type MensajeRT, type Presente } from './tiempoReal';
import { useSesion } from './sesion';

/**
 * Entra a la sala de un recurso mientras la pantalla está abierta.
 * Devuelve las OTRAS personas presentes y si hay conexión en tiempo real.
 * `alMensaje` recibe los avisos de cambio hechos por otras personas (no los propios).
 */
export function useSala(sala: string | null, alMensaje?: (m: MensajeRT) => void) {
  const { usuario } = useSesion();
  const [personas, setPersonas] = useState<Presente[]>([]);
  const [conectado, setConectado] = useState(false);
  const cb = useRef(alMensaje);
  cb.current = alMensaje;

  useEffect(() => alCambiarConexion(setConectado), []);
  useEffect(() => {
    setPersonas([]);
    if (!sala) return;
    return suscribir(sala, (m) => {
      if (m.tipo === 'presencia') setPersonas(m.personas);
      else if (!('por' in m) || m.por?.id !== usuario?.id) cb.current?.(m);
    });
  }, [sala, usuario?.id]);

  return { otros: personas.filter((p) => p.id !== usuario?.id), conectado };
}
