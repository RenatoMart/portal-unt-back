import { api } from './api';
import { guardarCache, leerCache } from './cache';

const enVuelo = new Set<string>();
/** Pide por adelantado los datos de una pantalla (al pasar el mouse por el menú) y los deja en la caché. */
export function precargar(ruta: string) {
  if (leerCache(ruta) !== undefined || enVuelo.has(ruta)) return;
  enVuelo.add(ruta);
  api.get(ruta).then((d) => guardarCache(ruta, d)).catch(() => {}).finally(() => enVuelo.delete(ruta));
}

/** Datos que necesita cada pantalla del menú (las mismas rutas que usan sus `useCarga`). */
export const rutasDe = (pantalla: string, escuelaId: number | null): string[] => {
  if (!escuelaId) return [];
  switch (pantalla) {
    case '/docentes': return [`/escuelas/${escuelaId}/docentes`];
    case '/noticias': return [`/escuelas/${escuelaId}/noticias?pagina=1&por_pagina=20`];
    case '/plan': return [`/escuelas/${escuelaId}/planes`];
    case '/consultas': return [`/escuelas/${escuelaId}/consultas`];
    case '/contenido': return ['/contenido/esquemas', `/ambitos/escuela/${escuelaId}/contenido`];
    default: return [];
  }
};
