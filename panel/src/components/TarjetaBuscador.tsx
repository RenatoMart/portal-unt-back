import { Search } from 'lucide-react';

/** Simula cómo aparece la página en los resultados de un buscador. */
export function TarjetaBuscador({ titulo, descripcion, url }: { titulo?: string; descripcion?: string; url: string }) {
  const t = (titulo ?? '').trim() || 'Título de la página';
  const d = (descripcion ?? '').trim() || 'Sin descripción.';
  return (
    <div className="rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
      <div className="mb-2 flex items-center gap-2 text-xs font-semibold text-gray-600"><Search className="h-3.5 w-3.5" /> Así se ve en un buscador</div>
      <div className="truncate text-xs text-graphite">{url}</div>
      <div className="mt-0.5 text-lg leading-snug text-primary">{t.length > 60 ? t.slice(0, 60) + '…' : t}</div>
      <div className="mt-0.5 text-sm text-gray-600">{d.length > 160 ? d.slice(0, 160) + '…' : d}</div>
      {(t.length > 60 || d.length > 160) && <p className="mt-2 text-xs text-gray-500">Los buscadores cortan el título después de ~60 caracteres y la descripción después de ~160.</p>}
    </div>
  );
}
