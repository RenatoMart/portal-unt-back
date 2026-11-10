import { Building2, MessageSquare, Newspaper, Users, type LucideIcon } from 'lucide-react';
import { api } from '../lib/api';
import { useCarga, Encabezado } from '../components/ui';
import { TabCuentas, TabEscuelas, type EscuelaAdm } from './Administracion';

function Cifra({ icono: Icono, valor, texto, tono }: { icono: LucideIcon; valor: number | string; texto: string; tono: 'primary' | 'gold' }) {
  return (
    <div className={`rounded-2xl border border-gray-200 border-t-4 bg-white p-5 ${tono === 'gold' ? 'border-t-gold' : 'border-t-primary'}`}>
      <Icono className={`h-5 w-5 ${tono === 'gold' ? 'text-gold-deep' : 'text-primary'}`} aria-hidden="true" />
      <div className="mt-3 font-display text-3xl font-bold text-ink">{valor}</div>
      <div className="text-sm text-gray-600">{texto}</div>
    </div>
  );
}

/** Vista general: todas las escuelas, por facultad, con sus cifras. Desde aquí se entra a supervisar o editar cada una. */
export default function Consola() {
  const { datos } = useCarga(() => api.get<EscuelaAdm[]>('/admin/escuelas'), [], '/admin/escuelas');
  const e = datos ?? [];
  const suma = (k: 'docentes' | 'noticias' | 'consultasNuevas') => e.reduce((t, x) => t + x[k], 0);
  const facultades = new Set(e.map((x) => x.facultadId)).size;
  return (
    <>
      <Encabezado titulo="Todas las escuelas" descripcion="Aquí ves la universidad completa, organizada por facultades. Entra a cualquier escuela para revisar o editar su sitio." />
      <div className="mb-8 grid grid-cols-2 gap-4 lg:grid-cols-4">
        <Cifra icono={Building2} valor={e.length} texto={`${e.length === 1 ? 'escuela' : 'escuelas'} en ${facultades} ${facultades === 1 ? 'facultad' : 'facultades'}`} tono="primary" />
        <Cifra icono={Users} valor={suma('docentes')} texto="docentes registrados" tono="primary" />
        <Cifra icono={Newspaper} valor={suma('noticias')} texto="noticias publicadas" tono="primary" />
        <Cifra icono={MessageSquare} valor={suma('consultasNuevas')} texto="consultas por atender" tono="gold" />
      </div>
      <TabEscuelas />
    </>
  );
}

export function ConsolaCuentas() {
  return (
    <>
      <Encabezado titulo="Cuentas" descripcion="Quién puede entrar al panel y a qué escuela o facultad pertenece. Cada cuenta solo ve lo suyo." />
      <TabCuentas />
    </>
  );
}
