export interface PaginaPrevia { etiqueta: string; ruta: string }
export interface InfoPrevia { donde: string; paginas: PaginaPrevia[] }

const inicio: PaginaPrevia[] = [{ etiqueta: 'Inicio', ruta: '/' }];

/** En qué páginas del sitio aparece cada sección del panel. */
export const PREVIA: Record<string, InfoPrevia> = {
  site: { donde: 'Portada: título, cifras, mensaje de bienvenida, acreditación y pie de página.', paginas: inicio },
  branding: { donde: 'Logos del menú y del pie de página, e imágenes de la portada.', paginas: inicio },
  seo: { donde: 'Es lo que ven los buscadores (Google); no aparece dentro de la página.', paginas: inicio },
  navegacion: { donde: 'Menú principal y panel lateral de Admisión.', paginas: inicio },
  avisos: { donde: 'Banner de avisos sobre el menú (si no hay avisos, no se muestra).', paginas: inicio },
  home: { donde: 'Accesos rápidos y ambientes de la portada.', paginas: inicio },
  identidad: {
    donde: 'Historia, Misión y visión, y Objetivos.',
    paginas: [
      { etiqueta: 'Historia', ruta: '/nosotros/historia' },
      { etiqueta: 'Misión y visión', ruta: '/nosotros/mision-vision' },
      { etiqueta: 'Objetivos', ruta: '/academico/objetivos' },
    ],
  },
  autoridades: {
    donde: 'Dirección y Órganos de gobierno.',
    paginas: [
      { etiqueta: 'Dirección', ruta: '/organizacion/direccion' },
      { etiqueta: 'Órganos de gobierno', ruta: '/organizacion/organos-gobierno' },
    ],
  },
  academico: {
    donde: 'Perfiles, Titulación y Movilidad (menú Académico).',
    paginas: [
      { etiqueta: 'Perfiles', ruta: '/academico/perfiles' },
      { etiqueta: 'Titulación', ruta: '/academico/titulacion' },
      { etiqueta: 'Movilidad', ruta: '/academico/movilidad' },
    ],
  },
  investigacion: {
    donde: 'Menú Investigación y la página de Convenios.',
    paginas: [
      { etiqueta: 'Líneas', ruta: '/investigacion/lineas' },
      { etiqueta: 'Publicaciones', ruta: '/investigacion/publicaciones' },
      { etiqueta: 'Revistas', ruta: '/investigacion/revistas' },
      { etiqueta: 'Proyectos', ruta: '/investigacion/proyectos' },
      { etiqueta: 'Convenios', ruta: '/academico/convenios' },
    ],
  },
  admision: { donde: 'Panel lateral «Admisión» (botón dorado al costado derecho de cualquier página): ábrelo en la vista previa.', paginas: inicio },
  contacto: { donde: 'Página de Contacto, menú superior y pie de página.', paginas: [{ etiqueta: 'Contacto', ruta: '/contacto' }] },
  comites: { donde: 'Página de Comités: cada comité con sus integrantes (los que no tienen integrantes muestran «en construcción»).', paginas: [{ etiqueta: 'Comités', ruta: '/organizacion/comites' }] },
  laboratorios: { donde: 'Página de Laboratorios: la portada con fotos y la lista de laboratorios y talleres.', paginas: [{ etiqueta: 'Laboratorios', ruta: '/academico/laboratorios' }] },
  estadisticas: { donde: 'Página de Estadísticas dentro de Admisión: cifras destacadas, gráficos y tabla por año.', paginas: [{ etiqueta: 'Estadísticas', ruta: '/admision/estadisticas' }] },
};

export const previaDe = (clave: string): InfoPrevia => PREVIA[clave] ?? { donde: '', paginas: inicio };
