/**
 * Mapa del sitio para el panel: replica la barra de navegación de la página pública
 * (Inicio · Nosotros · Organización · Académico · Investigación · Admisión · Contacto) e indica,
 * para cada página, qué sección del panel la edita. Así el administrador navega por el panel
 * igual que por el sitio. Si cambia el menú del sitio, se actualiza aquí.
 */
export interface PaginaMapa {
  nombre: string;
  /** Ruta de la página en el sitio (para abrirla en la vista previa). */
  ruta: string;
  /** Sección de contenido que la alimenta... */
  clave?: string;
  /** Campos de esa sección que se ven en ESTA página; si falta, se muestran todos. */
  campos?: string[];
  /** ...o pantalla propia del panel (docentes, noticias, plan). */
  pantalla?: { a: string; texto: string };
  nota?: string;
  /** Página que no se edita desde el panel (aún no desarrollada o con contenido fijo): se muestra como información. */
  noEditable?: string;
}
export interface GrupoMapa { etiqueta: string; paginas: PaginaMapa[] }
export interface SeccionMapa { id: string; nombre: string; resumen: string; grupos: GrupoMapa[] }

export const MAPA: SeccionMapa[] = [
  {
    id: 'inicio', nombre: 'Inicio', resumen: 'La portada y lo que se ve en todas las páginas (menú, logos, pie de página).',
    grupos: [
      { etiqueta: 'Portada', paginas: [
        { nombre: 'Título, cifras y bienvenida', ruta: '/', clave: 'site' },
        { nombre: 'Accesos rápidos y ambientes', ruta: '/', clave: 'home' },
        { nombre: 'Avisos sobre el menú', ruta: '/', clave: 'avisos' },
      ] },
      { etiqueta: 'Marca y menú', paginas: [
        { nombre: 'Logos e imágenes', ruta: '/', clave: 'branding' },
        { nombre: 'Menú principal', ruta: '/', clave: 'navegacion' },
        { nombre: 'Aparición en buscadores (Google)', ruta: '/', clave: 'seo' },
      ] },
    ],
  },
  {
    id: 'nosotros', nombre: 'Nosotros', resumen: 'Identidad de la escuela.',
    grupos: [
      { etiqueta: 'Identidad', paginas: [
        { nombre: 'Historia', ruta: '/nosotros/historia', clave: 'identidad', campos: ["historia"] },
        { nombre: 'Misión y Visión', ruta: '/nosotros/mision-vision', clave: 'identidad', campos: ["mision", "vision", "misionUnt", "visionUnt", "valores"] },
      ] },
    ],
  },
  {
    id: 'organizacion', nombre: 'Organización', resumen: 'Autoridades, personal, comités y estructura.',
    grupos: [
      { etiqueta: 'Autoridades', paginas: [
        { nombre: 'Dirección', ruta: '/organizacion/direccion', clave: 'autoridades', campos: ["director", "directorDepartamento", "coordinadores"] },
      ] },
      { etiqueta: 'Órganos de gobierno', paginas: [
        { nombre: 'Decano y Centro Federado', ruta: '/organizacion/organos-gobierno', clave: 'autoridades', campos: ["decano", "organigrama"] },
      ] },
      { etiqueta: 'Personal', paginas: [
        { nombre: 'Docentes', ruta: '/organizacion/docentes', pantalla: { a: '/docentes', texto: 'Lista de docentes' } },
        { nombre: 'Administrativos', ruta: '/organizacion/administrativos', clave: 'administrativos' },
      ] },
      { etiqueta: 'Comités', paginas: [
        { nombre: 'Comités', ruta: '/organizacion/comites', clave: 'comites' },
      ] },
      { etiqueta: 'Estructura', paginas: [
        { nombre: 'Mapa de procesos', ruta: '/organizacion/estructura', noEditable: 'Es el mapa de procesos institucional de la UNT (imagen fija): no se edita aquí.' },
      ] },
    ],
  },
  {
    id: 'academico', nombre: 'Académico', resumen: 'Formación, plan de estudios, titulación y convenios.',
    grupos: [
      { etiqueta: 'Formación', paginas: [
        { nombre: 'Objetivos', ruta: '/academico/objetivos', clave: 'identidad', campos: ["objetivosEducacionales", "objetivosEducacionalesUnt", "objetivosAcademicos"] },
        { nombre: 'Perfiles de ingreso y egreso', ruta: '/academico/perfiles', clave: 'academico', campos: ["perfilIngresante", "perfilEgresado", "perspectivasOcupacionales"] },
      ] },
      { etiqueta: 'Plan de estudios', paginas: [
        { nombre: 'Malla curricular', ruta: '/academico/malla-curricular', pantalla: { a: '/plan', texto: 'Plan de estudios y cursos' } },
        { nombre: 'Titulación', ruta: '/academico/titulacion', clave: 'academico', campos: ["gradoAcademico", "tituloProfesional", "titulacion", "tramites"] },
      ] },
      { etiqueta: 'Recursos', paginas: [
        { nombre: 'Laboratorios y talleres', ruta: '/academico/laboratorios', clave: 'laboratorios' },
      ] },
      { etiqueta: 'Vinculación', paginas: [
        { nombre: 'Convenios', ruta: '/academico/convenios', clave: 'investigacion', campos: ["convenios", "conveniosOrni"] },
        { nombre: 'Movilidad', ruta: '/academico/movilidad', clave: 'academico', campos: ["movilidad"] },
      ] },
    ],
  },
  {
    id: 'investigacion', nombre: 'Investigación', resumen: 'Líneas, publicaciones, revistas y proyectos.',
    grupos: [
      { etiqueta: 'Producción', paginas: [
        { nombre: 'Líneas de investigación', ruta: '/investigacion/lineas', clave: 'investigacion', campos: ["lineasInvestigacion"] },
        { nombre: 'Publicaciones', ruta: '/investigacion/publicaciones', clave: 'investigacion', campos: ["publicaciones"] },
        { nombre: 'Revistas', ruta: '/investigacion/revistas', clave: 'investigacion', campos: ["revistas"] },
      ] },
      { etiqueta: 'Proyectos', paginas: [
        { nombre: 'Proyectos de investigación y tesis', ruta: '/investigacion/proyectos', clave: 'investigacion', campos: ["proyectos"] },
      ] },
    ],
  },
  {
    id: 'contacto', nombre: 'Contacto', resumen: 'Dirección, teléfonos, mapa y redes sociales (también en el pie de página).',
    grupos: [
      { etiqueta: 'Contacto', paginas: [
        { nombre: 'Datos de contacto y redes', ruta: '/contacto', clave: 'contacto' },
      ] },
    ],
  },
  {
    id: 'noticias', nombre: 'Noticias', resumen: 'Noticias y comunicados.',
    grupos: [
      { etiqueta: 'Noticias', paginas: [
        { nombre: 'Noticias y actualidad', ruta: '/noticias', pantalla: { a: '/noticias', texto: 'Lista de noticias' } },
      ] },
    ],
  },
  {
    id: 'admision', nombre: 'Admisión', resumen: 'Panel lateral dorado «Admisión» que aparece en todas las páginas.',
    grupos: [
      { etiqueta: 'Admisión', paginas: [
        { nombre: 'Modalidades, vacantes y guía del postulante', ruta: '/', clave: 'admision', nota: 'Se abre con el botón dorado del costado derecho.' },
        { nombre: 'Estadísticas: matriculados, egresados y graduados', ruta: '/admision/estadisticas', clave: 'estadisticas' },
      ] },
    ],
  },
];

/** La sección del menú (y página) donde está una clave de contenido, para ubicar al administrador. */
export function ubicar(clave: string, seccionPreferida?: string): { seccion: SeccionMapa; paginas: PaginaMapa[] } | null {
  const orden = [...MAPA].sort((a, b) => (a.id === seccionPreferida ? -1 : b.id === seccionPreferida ? 1 : 0));
  for (const s of orden) {
    const paginas = s.grupos.flatMap((g) => g.paginas).filter((p) => p.clave === clave);
    if (paginas.length) return { seccion: s, paginas };
  }
  return null;
}
