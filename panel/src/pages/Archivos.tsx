import { Biblioteca } from '../components/MediaPicker';
import { Encabezado, Tarjeta } from '../components/ui';

export default function Archivos() {
  return (
    <>
      <Encabezado titulo="Archivos" descripcion="Imágenes y PDFs que usa el sitio. Súbelos aquí y luego elígelos desde cualquier sección, docente o noticia." />
      <Tarjeta><Biblioteca /></Tarjeta>
    </>
  );
}
