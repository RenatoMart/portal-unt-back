import { useRef, useState, type DragEvent } from 'react';
import { ImagePlus, Images, Replace, Trash2 } from 'lucide-react';
import { api, type MediaItem } from '../lib/api';
import { useSesion } from '../lib/sesion';
import { Biblioteca } from './MediaPicker';
import { Boton, Modal, useAviso } from './ui';

/** Subir con arrastrar y soltar (o clic), o elegir de los archivos ya subidos. Muestra la imagen tal como se verá. */
export default function SubirImagen({ valor, onChange }: { valor?: string | null; onChange: (url: string | undefined) => void }) {
  const { ambitos } = useSesion();
  const aviso = useAviso();
  const entrada = useRef<HTMLInputElement>(null);
  const [arrastrando, setArrastrando] = useState(false);
  const [subiendo, setSubiendo] = useState(false);
  const [eligiendo, setEligiendo] = useState(false);
  const ambito = ambitos.find((a) => a.tipo === 'escuela' && a.editable) ?? ambitos.find((a) => a.editable);

  const subir = async (archivo?: File) => {
    if (!archivo || !ambito) return;
    if (!archivo.type.startsWith('image/')) { aviso('error', 'Elige una imagen (JPG, PNG o WebP).'); return; }
    setSubiendo(true);
    try {
      const m = await api.subir<MediaItem>(`/ambitos/${ambito.tipo}/${ambito.id}/media`, archivo);
      onChange(m.url);
    } catch (e) {
      aviso('error', (e as Error).message);
    } finally {
      setSubiendo(false);
      if (entrada.current) entrada.current.value = '';
    }
  };
  const soltar = (e: DragEvent) => { e.preventDefault(); setArrastrando(false); void subir(e.dataTransfer.files[0]); };

  return (
    <div>
      <input ref={entrada} type="file" accept="image/*" className="sr-only" aria-label="Subir imagen de portada" onChange={(e) => void subir(e.target.files?.[0])} />
      {valor ? (
        <div className="group relative overflow-hidden rounded-2xl border border-gray-200 bg-gray-100">
          <img src={valor} alt="Imagen de portada" className="aspect-[16/9] w-full object-cover" />
          <div className="absolute inset-x-0 bottom-0 flex flex-wrap justify-end gap-2 bg-gradient-to-t from-ink/70 to-transparent p-3 pt-10">
            <Boton variante="secundario" tamano="sm" onClick={() => entrada.current?.click()} cargando={subiendo}><Replace className="h-4 w-4" /> Cambiar</Boton>
            <Boton variante="secundario" tamano="sm" onClick={() => setEligiendo(true)}><Images className="h-4 w-4" /> De mis archivos</Boton>
            <Boton variante="secundario" tamano="sm" onClick={() => onChange(undefined)}><Trash2 className="h-4 w-4" /> Quitar</Boton>
          </div>
        </div>
      ) : (
        <div
          onDragOver={(e) => { e.preventDefault(); setArrastrando(true); }} onDragLeave={() => setArrastrando(false)} onDrop={soltar}
          className={`flex flex-col items-center rounded-2xl border-2 border-dashed px-6 py-10 text-center transition-colors ${arrastrando ? 'border-primary bg-primary/5' : 'border-gray-300 bg-white'}`}
        >
          <span className="mb-3 grid h-12 w-12 place-items-center rounded-full bg-primary/10 text-primary"><ImagePlus className="h-6 w-6" aria-hidden="true" /></span>
          <p className="font-semibold text-ink">{arrastrando ? 'Suelta la imagen aquí' : 'Arrastra una imagen o súbela desde tu equipo'}</p>
          <p className="mt-1 text-sm text-gray-500">Horizontal se ve mejor (16:9). JPG, PNG o WebP, hasta 10 MB.</p>
          <div className="mt-5 flex flex-wrap justify-center gap-2">
            <Boton onClick={() => entrada.current?.click()} cargando={subiendo}>{subiendo ? 'Subiendo…' : 'Subir imagen'}</Boton>
            <Boton variante="secundario" onClick={() => setEligiendo(true)}><Images className="h-4 w-4" /> Elegir de mis archivos</Boton>
          </div>
        </div>
      )}
      {eligiendo && (
        <Modal titulo="Elegir una imagen" onCerrar={() => setEligiendo(false)} ancho="max-w-3xl">
          <Biblioteca aceptar="imagen" onElegir={(u) => { onChange(u); setEligiendo(false); }} />
        </Modal>
      )}
    </div>
  );
}
