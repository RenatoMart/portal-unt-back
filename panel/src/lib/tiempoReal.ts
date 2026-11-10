/**
 * Cliente de tiempo real (WebSocket): presencia («Ana también está editando esto») y avisos de
 * cambio («Luis guardó la versión 5»). Una sola conexión compartida; se reconecta sola.
 * Si el WebSocket no está disponible el panel sigue funcionando: el control de versiones del
 * servidor evita igualmente que dos personas se pisen.
 */
import { api, haySesion } from './api';

export interface Persona { id: number; nombre: string }
export interface Presente extends Persona { desde: string }
export type MensajeRT =
  | { tipo: 'presencia'; sala: string; personas: Presente[] }
  | { tipo: 'cambio'; sala: string; version: number; por: Persona; accion: 'guardado' | 'eliminado' | 'creado' }
  | { tipo: 'lista'; sala: string; recurso: string; por: Persona };

type Manejador = (m: MensajeRT) => void;
const salas = new Map<string, Set<Manejador>>();
const estadoOyentes = new Set<(c: boolean) => void>();
let ws: WebSocket | null = null;
let conectado = false;
let intento = 0;
let temporizador: number | undefined;
let latido: number | undefined;

const fijarEstado = (c: boolean) => { conectado = c; estadoOyentes.forEach((f) => f(c)); };
const enviar = (o: unknown) => { if (ws?.readyState === WebSocket.OPEN) ws.send(JSON.stringify(o)); };

async function conectar() {
  if (ws || !haySesion() || salas.size === 0) return;
  try {
    const { ticket } = await api.post<{ ticket: string }>('/ws-ticket');
    const url = `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/v1/panel/ws?ticket=${ticket}`;
    const s = new WebSocket(url);
    ws = s;
    s.onopen = () => {
      intento = 0;
      fijarEstado(true);
      salas.forEach((_, sala) => enviar({ tipo: 'entrar', sala }));
      latido = window.setInterval(() => enviar({ tipo: 'ping' }), 25000);
    };
    s.onmessage = (e) => {
      try {
        const m = JSON.parse(e.data) as MensajeRT;
        salas.get(m.sala)?.forEach((f) => f(m));
      } catch { /* mensaje ajeno */ }
    };
    s.onclose = () => {
      window.clearInterval(latido);
      ws = null;
      fijarEstado(false);
      if (salas.size > 0) programarReconexion();
    };
    s.onerror = () => s.close();
  } catch {
    ws = null;
    programarReconexion();
  }
}

function programarReconexion() {
  window.clearTimeout(temporizador);
  intento += 1;
  temporizador = window.setTimeout(conectar, Math.min(15000, 1000 * 2 ** Math.min(intento, 4)));
}

/** Entra a una sala (y la abandona al cancelar la suscripción). */
export function suscribir(sala: string, f: Manejador): () => void {
  let set = salas.get(sala);
  if (!set) {
    set = new Set();
    salas.set(sala, set);
    enviar({ tipo: 'entrar', sala });
  }
  set.add(f);
  void conectar();
  return () => {
    const s = salas.get(sala);
    if (!s) return;
    s.delete(f);
    if (s.size === 0) {
      salas.delete(sala);
      enviar({ tipo: 'salir', sala });
    }
    if (salas.size === 0) {
      window.clearTimeout(temporizador);
      ws?.close();
    }
  };
}

export const alCambiarConexion = (f: (c: boolean) => void) => {
  estadoOyentes.add(f);
  f(conectado);
  return () => { estadoOyentes.delete(f); };
};
