/** Misma regla que el backend: los objetos se mezclan campo a campo; listas y textos reemplazan. */
export function fusionProfunda(base: unknown, sobre: unknown): unknown {
  const esObj = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
  if (!esObj(base) || !esObj(sobre)) return sobre === undefined || sobre === null ? base : sobre;
  const r: Record<string, unknown> = { ...base };
  for (const k of Object.keys(sobre)) r[k] = fusionProfunda(base[k], sobre[k]);
  return r;
}
