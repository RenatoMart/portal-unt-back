import { useLayoutEffect, useRef, useState } from 'react';
import { Bold, LayoutTemplate, Heading2, Heading3, ImagePlus, Italic, Link2, List, ListOrdered, Quote, type LucideIcon } from 'lucide-react';
import { Biblioteca } from './MediaPicker';
import { Modal } from './ui';

interface Props { valor: string; onChange: (v: string) => void; }

/**
 * Editor de texto con barra de formato. Guarda texto sencillo (## títulos, **negrita**, [enlaces](url), - listas…)
 * que el sitio sabe mostrar con su diseño; no hace falta saber escribirlo: se usan los botones.
 */
export default function EditorTexto({ valor, onChange }: Props) {
  const ta = useRef<HTMLTextAreaElement>(null);
  const [imagen, setImagen] = useState(false);
  // El cuadro crece con el texto: no hay que desplazarse dentro de él.
  useLayoutEffect(() => {
    const el = ta.current;
    if (!el) return;
    el.style.height = 'auto';
    el.style.height = `${Math.max(el.scrollHeight + 2, 288)}px`;
  }, [valor]);
  const palabras = valor.trim() ? valor.trim().split(/\s+/).length : 0;

  /** Reemplaza la selección y vuelve a seleccionar `dentro` (para seguir escribiendo encima). */
  const editar = (fn: (sel: string, antes: string, despues: string) => { texto: string; sel?: [number, number] }) => {
    const el = ta.current;
    if (!el) return;
    const { selectionStart: a, selectionEnd: b } = el;
    const r = fn(valor.slice(a, b), valor.slice(0, a), valor.slice(b));
    const nuevo = valor.slice(0, a) + r.texto + valor.slice(b);
    onChange(nuevo);
    requestAnimationFrame(() => {
      el.focus();
      if (r.sel) el.setSelectionRange(a + r.sel[0], a + r.sel[1]);
    });
  };
  const envolver = (marca: string, ejemplo: string) => editar((sel) => {
    const t = sel || ejemplo;
    return { texto: `${marca}${t}${marca}`, sel: [marca.length, marca.length + t.length] };
  });
  /** Pone un prefijo al inicio de cada línea seleccionada, en un bloque propio. */
  const bloque = (prefijo: (i: number) => string, ejemplo: string) => editar((sel, antes) => {
    const lineas = (sel || ejemplo).split('\n');
    const texto = lineas.map((l, i) => `${prefijo(i)}${l}`).join('\n');
    const pre = antes.length === 0 || antes.endsWith('\n\n') ? '' : antes.endsWith('\n') ? '\n' : '\n\n';
    return { texto: `${pre}${texto}\n\n`, sel: [pre.length + prefijo(0).length, pre.length + texto.length] };
  });
  const enlace = () => editar((sel) => {
    const t = sel || 'texto del enlace';
    const url = 'https://';
    return { texto: `[${t}](${url})`, sel: [t.length + 3, t.length + 3 + url.length] };
  });
  const insertarImagen = (url: string) => {
    setImagen(false);
    editar((_, antes) => {
      const pre = antes.length === 0 || antes.endsWith('\n\n') ? '' : antes.endsWith('\n') ? '\n' : '\n\n';
      const alt = 'Describe la imagen';
      return { texto: `${pre}![${alt}](${url} "Pie de foto (opcional)")\n\n`, sel: [pre.length + 2, pre.length + 2 + alt.length] };
    });
  };

  const alPulsar = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    const el = e.currentTarget;
    if ((e.ctrlKey || e.metaKey) && !e.shiftKey && !e.altKey) {
      const k = e.key.toLowerCase();
      if (k === 'b') { e.preventDefault(); envolver('**', 'texto en negrita'); return; }
      if (k === 'i') { e.preventDefault(); envolver('*', 'texto en cursiva'); return; }
      if (k === 'k') { e.preventDefault(); enlace(); return; }
    }
    // Enter dentro de una lista: sigue con la siguiente viñeta/número; si el punto está vacío, termina la lista.
    if (e.key === 'Enter' && !e.shiftKey && el.selectionStart === el.selectionEnd) {
      const pos = el.selectionStart;
      const ini = valor.lastIndexOf('\n', pos - 1) + 1;
      const linea = valor.slice(ini, pos);
      const m = /^(\s*)(?:(-|\*)|(\d+)\.)\s(.*)$/.exec(linea);
      if (!m || valor.slice(pos).split('\n')[0] !== '') return;
      e.preventDefault();
      if (m[4].trim() === '') {
        onChange(valor.slice(0, ini) + valor.slice(pos));
        requestAnimationFrame(() => el.setSelectionRange(ini, ini));
      } else {
        const marca = m[3] ? `${Number(m[3]) + 1}. ` : '- ';
        const ins = `\n${m[1]}${marca}`;
        onChange(valor.slice(0, pos) + ins + valor.slice(pos));
        requestAnimationFrame(() => el.setSelectionRange(pos + ins.length, pos + ins.length));
      }
    }
  };
  const estructura = () => onChange(`Primer párrafo: lo más importante en dos o tres líneas (qué, quién, cuándo y dónde).

## Detalles

Cuenta el contexto: por qué es importante y qué se hizo.

## Cómo participar

- Fecha y hora
- Lugar
- Quiénes pueden asistir

> Una frase de una autoridad o participante que quieras destacar.
`);

  const botones: { icono: LucideIcon; nombre: string; accion: () => void }[] = [
    { icono: Heading2, nombre: 'Título de sección', accion: () => bloque(() => '## ', 'Título de la sección') },
    { icono: Heading3, nombre: 'Subtítulo', accion: () => bloque(() => '### ', 'Subtítulo') },
    { icono: Bold, nombre: 'Negrita', accion: () => envolver('**', 'texto en negrita') },
    { icono: Italic, nombre: 'Cursiva', accion: () => envolver('*', 'texto en cursiva') },
    { icono: List, nombre: 'Lista con viñetas', accion: () => bloque(() => '- ', 'Primer punto\nSegundo punto') },
    { icono: ListOrdered, nombre: 'Lista numerada', accion: () => bloque((i) => `${i + 1}. `, 'Primer paso\nSegundo paso') },
    { icono: Quote, nombre: 'Cita destacada', accion: () => bloque(() => '> ', 'Una frase que quieras resaltar') },
    { icono: Link2, nombre: 'Enlace', accion: enlace },
    { icono: ImagePlus, nombre: 'Insertar imagen', accion: () => setImagen(true) },
  ];

  return (
    <div className="overflow-hidden rounded-xl border border-gray-300 bg-white transition-colors focus-within:border-primary focus-within:ring-2 focus-within:ring-primary/15">
      <div role="toolbar" aria-label="Formato del texto" className="flex flex-wrap items-center gap-0.5 border-b border-gray-200 bg-gray-50 px-2 py-1.5">
        {botones.map(({ icono: Icono, nombre, accion }, i) => (
          <span key={nombre} className="contents">
            {(i === 2 || i === 4 || i === 7) && <span aria-hidden="true" className="mx-1 h-5 w-px bg-gray-300" />}
            <button type="button" onClick={accion} title={nombre} aria-label={nombre}
              className="grid h-9 w-9 place-items-center rounded-lg text-graphite transition-colors hover:bg-white hover:text-primary hover:shadow-sm focus-visible:ring-2 focus-visible:ring-gold">
              <Icono className="h-[18px] w-[18px]" aria-hidden="true" />
            </button>
          </span>
        ))}
      </div>
      <textarea ref={ta} value={valor} onChange={(e) => onChange(e.target.value)} onKeyDown={alPulsar} rows={10} aria-label="Texto de la noticia"
        placeholder={'Escribe aquí. Deja una línea en blanco entre párrafos.\n\nUsa los botones de arriba para títulos, listas, enlaces e imágenes.'}
        className="block min-h-[18rem] w-full resize-none overflow-hidden bg-white px-4 py-3.5 text-[0.9375rem] leading-7 text-ink placeholder:text-gray-400 focus:outline-none" />
      {!valor.trim() && (
        <div className="flex flex-wrap items-center gap-3 border-t border-gray-100 bg-white px-4 py-3 text-sm text-gray-600">
          <span>¿No sabes cómo empezar?</span>
          <button type="button" onClick={estructura} className="inline-flex items-center gap-1.5 rounded-lg border border-primary/30 px-3 py-1.5 font-semibold text-primary transition-colors hover:bg-primary/5">
            <LayoutTemplate className="h-4 w-4" aria-hidden="true" /> Usar una estructura sugerida
          </button>
        </div>
      )}
      <div className="flex items-center justify-between border-t border-gray-100 bg-gray-50 px-4 py-2 text-xs text-gray-500">
        <span>{palabras} {palabras === 1 ? 'palabra' : 'palabras'} · atajos: Ctrl+B negrita, Ctrl+I cursiva, Ctrl+K enlace</span>
        <span>{palabras > 0 ? `${Math.max(1, Math.round(palabras / 200))} min de lectura` : 'Empieza a escribir'}</span>
      </div>
      {imagen && (
        <Modal titulo="Insertar una imagen en el texto" onCerrar={() => setImagen(false)} ancho="max-w-3xl">
          <Biblioteca aceptar="imagen" onElegir={insertarImagen} />
        </Modal>
      )}
    </div>
  );
}
