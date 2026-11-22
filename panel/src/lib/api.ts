import { vaciarCache } from './cache';

const BASE = '/api/v1/panel';

/**
 * La sesión vive en una cookie HttpOnly que el navegador envía solo (credentials: 'include'): ningún código JavaScript
 * —ni el nuestro ni uno inyectado por XSS— puede leerla. Lo único que guardamos aquí es el token anti-CSRF,
 * EN MEMORIA (no en localStorage): se pide al servidor al abrir el panel y se manda en cada petición que modifica datos.
 */
let csrf = '';
export const fijarCsrf = (t: string) => { csrf = t; };
export const haySesion = () => csrf !== '';

export class ApiError extends Error {
  constructor(public status: number, message: string, public datos: unknown = null) {
    super(message);
  }
}

let alNoAutorizado: () => void = () => {};
export const onNoAutorizado = (f: () => void) => {
  alNoAutorizado = f;
};

async function pedir<T>(metodo: string, ruta: string, cuerpo?: unknown, formData?: FormData, extra?: Record<string, string>): Promise<T> {
  const cab: Record<string, string> = { ...extra };
  if (metodo !== 'GET' && csrf) cab['X-CSRF-Token'] = csrf;
  let body: BodyInit | undefined;
  if (formData) body = formData;
  else if (cuerpo !== undefined) {
    cab['Content-Type'] = 'application/json';
    body = JSON.stringify(cuerpo);
  }
  const r = await fetch(BASE + ruta, { method: metodo, headers: cab, body, credentials: 'include' });
  if (metodo !== 'GET' && r.ok) vaciarCache(); // algo cambió: lo recordado ya no vale
  if (r.status === 204) return undefined as T;
  let datos: unknown = null;
  try {
    datos = await r.json();
  } catch {
    /* sin cuerpo JSON */
  }
  if (!r.ok) {
    if (r.status === 401 && ruta !== '/auth/login') alNoAutorizado();
    const msg = (datos as { error?: { mensaje?: string } } | null)?.error?.mensaje ?? `Error ${r.status}`;
    throw new ApiError(r.status, msg, datos);
  }
  return datos as T;
}

// Los esquemas no cambian mientras el panel está abierto: se piden una sola vez.
let esquemasPromesa: Promise<unknown> | null = null;
const esquemas = <T,>() => {
  esquemasPromesa ??= pedir<T>('GET', '/contenido/esquemas').catch((e) => { esquemasPromesa = null; throw e; });
  return esquemasPromesa as Promise<T>;
};

export const api = {
  get: <T>(ruta: string) => (ruta === '/contenido/esquemas' ? esquemas<T>() : pedir<T>('GET', ruta)),
  post: <T>(ruta: string, cuerpo?: unknown) => pedir<T>('POST', ruta, cuerpo ?? {}),
  put: <T>(ruta: string, cuerpo: unknown, cab?: Record<string, string>) => pedir<T>('PUT', ruta, cuerpo, undefined, cab),
  del: (ruta: string) => pedir<void>('DELETE', ruta),
  subir: <T>(ruta: string, archivo: File) => {
    const f = new FormData();
    f.append('file', archivo);
    return pedir<T>('POST', ruta, undefined, f);
  },
};

// ---- Tipos del dominio ----
export type TipoAmbito = 'universidad' | 'facultad' | 'escuela';
export interface Rol { rol: string; ambitoTipo: TipoAmbito; ambitoId: number }
export interface Usuario { id: number; correo: string; nombre: string; roles: Rol[] }
export interface NodoEscuela { id: number; slug: string; nombre: string; editable: boolean; dominio?: string }
export interface NodoFacultad { id: number; nombre: string; editable: boolean; escuelas: NodoEscuela[] }
export interface NodoUniversidad { id: number; nombre: string; siglas: string; editable: boolean; facultades: NodoFacultad[] }

export interface Definicion { clave: string; titulo: string; descripcion: string; orden: number; schema: JsonSchema }
export interface JsonSchema {
  type?: string;
  title?: string;
  description?: string;
  properties?: Record<string, JsonSchema>;
  items?: JsonSchema;
  enum?: string[];
  required?: string[];
  additionalProperties?: JsonSchema | boolean;
  'x-ui'?: string;
  /** El valor sale de una lista que ya existe en el sistema (hoy: «docentes»). */
  'x-fuente'?: string;
  format?: string;
}
/** Cómo se muestra a un docente en las autoridades: «grado nombre» (igual que en el servidor). */
export const etiquetaDocente = (d: Pick<Docente, 'grado' | 'nombre'>) => `${d.grado ?? ''} ${d.nombre}`.trim();
export interface DocContenido { clave: string; datos: unknown; version: number; actualizadoEn?: string }
export interface ResumenContenido { clave: string; version: number; actualizadoEn: string }
export interface VersionInfo { version: number; autorId: number | null; fecha: string }

export interface Docente {
  id: number; escuelaId: number; nombre: string; grado: string; departamento: string; cursoPrincipal: string;
  condicion: 'Nombrado' | 'Contratado' | null; investigador: boolean; categoriaInvestigacion: string | null;
  foto: string | null; fotoPosicion: string | null; orden: number; publicado: boolean; especialidades: string[]; version?: number;
}
export interface Noticia {
  id: number; escuelaId: number; titulo: string; resumen: string; contenido: string; categoria: string;
  color: 'primary' | 'gold' | 'ink'; imagen: string | null; enlace: string; fecha: string; publicada: boolean; version?: number;
}
export interface Plan { id: number; escuelaId: number; anio: number; version: string; nombre: string; vigente: boolean; pdfUrl: string | null; numCursos: number }
export interface Curso {
  id: number; planId: number; codigo: string; nombre: string; area: 'general' | 'especifico' | 'especialidad';
  creditos: number; horasTeoria: number; horasPractica: number; ciclo: number; electivo: boolean; descripcion: string; requisitos: number[];
}
export interface MediaItem { id: number; ambitoTipo: TipoAmbito; ambitoId: number; nombreOriginal: string; mime: string; tamano: number; ancho: number | null; alto: number | null; url: string; creadoEn: string }
export interface Consulta { id: number; nombre: string; correo: string; asunto: string; mensaje: string; estado: string; respuesta: string; creadoEn: string }

/** Cuerpo del 409: otra persona guardó antes. `actual` es lo vigente en el servidor. */
export interface ConflictoVersion<T = unknown> { version: number; actual: T; por: string }
export const comoConflicto = <T = unknown>(e: unknown): ConflictoVersion<T> | null =>
  e instanceof ApiError && e.status === 409 && e.datos && typeof e.datos === 'object' && 'actual' in (e.datos as object) ? (e.datos as ConflictoVersion<T>) : null;
