import { useRef, useState } from 'react';
import { FileText, ImageIcon, Trash2, Upload } from 'lucide-react';
import { api, type MediaItem, type TipoAmbito } from '../lib/api';
import SelectorAmbito from './SelectorAmbito';
import { useSesion } from '../lib/sesion';
import { Boton, Cargando, claseIcono, ErrorCaja, Modal, useAviso, useCarga, useConfirmar } from './ui';

const esImagen = (m: MediaItem) => m.mime.startsWith('image/');
export const tamanoLegible = (b: number) => (b > 1048576 ? `${(b / 1048576).toFixed(1)} MB` : `${Math.max(1, Math.round(b / 1024))} KB`);

/** Biblioteca de archivos por ámbito. Con `onElegir` funciona como selector; sin él, como gestor. */
export function Biblioteca({ onElegir, aceptar }: { onElegir?: (url: string) => void; aceptar?: 'imagen' | 'documento' | 'todo' }) {
  const { ambitos } = useSesion();
  const aviso = useAviso();
  const confirmar = useConfirmar();
  const editables = ambitos.filter((a) => a.editable);
  const [tipo, setTipo] = useState<TipoAmbito>(editables.some((a) => a.tipo === 'escuela') ? 'escuela' : (editables[0]?.tipo ?? 'escuela'));
  const ambito = ambitos.find((a) => a.tipo === tipo);
  const entrada = useRef<HTMLInputElement>(null);
  const [subiendo, setSubiendo] = useState(false);
  const { datos, error, cargando, recargar } = useCarga(
    () => (ambito ? api.get<MediaItem[]>(`/ambitos/${ambito.tipo}/${ambito.id}/media`) : Promise.resolve([])),
    [ambito?.tipo, ambito?.id],
  );

  const subir = async (archivos: FileList | null) => {
    if (!archivos?.length || !ambito) return;
    setSubiendo(true);
    try {
      for (const f of Array.from(archivos)) {
        const m = await api.subir<MediaItem>(`/ambitos/${ambito.tipo}/${ambito.id}/media?tipo=${aceptar === 'documento' || (aceptar !== 'imagen' && f.type === 'application/pdf') ? 'documento' : 'imagen'}`, f);
        aviso('ok', `Subido: ${m.nombreOriginal}`);
      }
      recargar();
    } catch (e) {
      aviso('error', (e as Error).message);
    } finally {
      setSubiendo(false);
      if (entrada.current) entrada.current.value = '';
    }
  };

  const eliminar = async (m: MediaItem) => {
    if (!(await confirmar({ titulo: `¿Eliminar «${m.nombreOriginal}»?`, texto: 'Si alguna sección, docente o noticia usa este archivo, dejará de verse.', confirmar: 'Eliminar archivo', peligro: true }))) return;
    try {
      await api.del(`/media/${m.id}`);
      aviso('ok', 'Archivo eliminado');
      recargar();
    } catch (e) {
      aviso('error', (e as Error).message);
    }
  };

  const lista = (datos ?? []).filter((m) => aceptar === 'imagen' ? esImagen(m) : aceptar === 'documento' ? !esImagen(m) : true);
  return (
    <div>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="min-w-0 flex-1"><SelectorAmbito tipo={ambito?.tipo ?? tipo} onCambiar={setTipo} /></div>
        <div>
          <input ref={entrada} type="file" multiple hidden accept={aceptar === 'documento' ? 'application/pdf' : aceptar === 'imagen' ? 'image/jpeg,image/png,image/webp,image/gif,image/svg+xml' : 'image/jpeg,image/png,image/webp,image/gif,image/svg+xml,application/pdf'} onChange={(e) => subir(e.target.files)} />
          <Boton onClick={() => entrada.current?.click()} disabled={subiendo || !ambito}>
            <Upload className="h-4 w-4" /> {subiendo ? 'Subiendo…' : 'Subir archivo'}
          </Boton>
        </div>
      </div>
      {ambito && <p className="mb-3 text-xs text-gray-500">Archivos de: {ambito.nombre}. Máximo 10 MB ({aceptar === 'documento' ? 'solo PDF' : aceptar === 'imagen' ? 'JPG, PNG, WebP, GIF o SVG' : 'imágenes JPG, PNG, WebP, GIF o SVG, y PDF'}).</p>}
      {error && <ErrorCaja mensaje={error} />}
      {cargando ? <Cargando /> : lista.length === 0 ? (
        <p className="py-10 text-center text-sm text-gray-500">No hay archivos en este ámbito todavía.</p>
      ) : (
        <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
          {lista.map((m) => (
            <li key={m.id} className="group overflow-hidden rounded-lg border border-gray-200 bg-white">
              <button type="button" disabled={!onElegir} onClick={() => onElegir?.(m.url)} className="block w-full text-left enabled:hover:bg-gray-50">
                <div className="flex h-28 items-center justify-center bg-gray-100">
                  {esImagen(m) ? <img src={m.url} alt={m.nombreOriginal} loading="lazy" className="max-h-full max-w-full object-contain" /> : <FileText className="h-10 w-10 text-gray-400" />}
                </div>
                <div className="px-2.5 py-2">
                  <div className="truncate text-xs font-semibold text-ink" title={m.nombreOriginal}>{m.nombreOriginal}</div>
                  <div className="text-[11px] text-gray-500">{tamanoLegible(m.tamano)}{m.ancho ? ` · ${m.ancho}×${m.alto}` : ''}</div>
                </div>
              </button>
              <div className="flex items-center justify-between border-t border-gray-100 px-1">
                <a href={m.url} target="_blank" rel="noreferrer" className="inline-flex min-h-11 items-center px-2 text-xs font-semibold text-primary hover:underline sm:min-h-9">Abrir</a>
                <button type="button" aria-label={`Eliminar ${m.nombreOriginal}`} onClick={() => eliminar(m)} className={`${claseIcono} hover:!bg-danger/10 hover:!text-danger`}>
                  <Trash2 className="h-4 w-4" />
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

/** Campo de URL con vista previa y botón para elegir/subir desde la biblioteca. */
export function CampoArchivo({ valor, onChange, etiqueta, aceptar = 'imagen' }: { valor: string; onChange: (v: string | undefined) => void; etiqueta: string; aceptar?: 'imagen' | 'documento' }) {
  const [abierto, setAbierto] = useState(false);
  const imagen = /\.(png|jpe?g|webp|gif|svg)$/i.test(valor);
  return (
    <div>
      <div className="flex items-center gap-2">
        <div className="flex h-12 w-12 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-gray-200 bg-gray-100">
          {valor && imagen ? <img src={valor} alt="" className="max-h-full max-w-full object-contain" /> : valor ? <FileText className="h-5 w-5 text-gray-400" /> : <ImageIcon className="h-5 w-5 text-gray-300" />}
        </div>
        <input type="text" value={valor} aria-label={etiqueta} placeholder="/media/… o https://…" onChange={(e) => onChange(e.target.value || undefined)}
          className="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20" />
        <Boton variante="secundario" onClick={() => setAbierto(true)}>Elegir</Boton>
      </div>
      {abierto && (
        <Modal titulo={`Elegir archivo · ${etiqueta}`} onCerrar={() => setAbierto(false)} ancho="max-w-4xl">
          <Biblioteca aceptar={aceptar} onElegir={(u) => { onChange(u); setAbierto(false); }} />
        </Modal>
      )}
    </div>
  );
}
