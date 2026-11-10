import { useState, type FormEvent } from 'react';
import { Eye, EyeOff, Lock, Mail, Pencil, ShieldCheck, Users } from 'lucide-react';
import { useSesion } from '../lib/sesion';
import { Boton, Campo, ErrorCaja, claseInput } from '../components/ui';

const escudo = `${import.meta.env.BASE_URL}escudo.png`;


export default function Login() {
  const { iniciar } = useSesion();
  const [correo, setCorreo] = useState('');
  const [clave, setClave] = useState('');
  const [ver, setVer] = useState(false);
  const [error, setError] = useState('');
  const [enviando, setEnviando] = useState(false);

  const enviar = async (e: FormEvent) => {
    e.preventDefault();
    setEnviando(true);
    setError('');
    try {
      await iniciar(correo, clave);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setEnviando(false);
    }
  };

  const puntos = [
    { i: Pencil, t: 'Edita todo el sitio', d: 'Textos, docentes, noticias y plan de estudios.' },
    { i: Eye, t: 'Mira antes de publicar', d: 'La vista previa muestra el sitio real mientras escribes.' },
    { i: Users, t: 'Cada escuela, lo suyo', d: 'Tu cuenta solo ve y edita tu escuela.' },
  ];

  return (
    <main className="grid min-h-screen lg:grid-cols-[minmax(0,1.15fr)_minmax(0,1fr)]">
      <section className="relative hidden flex-col justify-between overflow-hidden bg-primary px-14 py-12 text-white lg:flex">
        <div aria-hidden="true" className="pointer-events-none absolute inset-0 opacity-[0.07]" style={{ backgroundImage: 'radial-gradient(circle, #fff 1px, transparent 1px)', backgroundSize: '22px 22px' }} />
        <img src={escudo} alt="" aria-hidden="true" className="pointer-events-none absolute -bottom-20 -right-24 w-[30rem] opacity-[0.08]" />
        <div className="relative flex items-center gap-3">
          <img src={escudo} alt="" className="h-12 w-auto" />
          <div className="leading-tight">
            <div className="font-display text-lg font-bold">Universidad Nacional de Trujillo</div>
            <div className="text-xs font-semibold uppercase tracking-[0.14em] text-gold">Portal de contenido</div>
          </div>
        </div>
        <div className="relative max-w-lg">
          <h1 className="font-display text-[2.6rem] font-bold leading-[1.12]">Todo lo que se ve en el sitio de tu escuela, <span className="text-gold">en un solo lugar.</span></h1>
          <ul className="mt-10 space-y-5">
            {puntos.map(({ i: Icono, t, d }) => (
              <li key={t} className="flex items-start gap-4">
                <span aria-hidden="true" className="grid h-10 w-10 shrink-0 place-items-center rounded-xl bg-white/10 ring-1 ring-inset ring-white/15"><Icono className="h-5 w-5 text-gold" /></span>
                <span><span className="block font-semibold">{t}</span><span className="block text-sm leading-relaxed text-white/75">{d}</span></span>
              </li>
            ))}
          </ul>
        </div>
        <div className="relative text-sm text-white/60">© Universidad Nacional de Trujillo</div>
      </section>

      <section className="flex items-center justify-center bg-gray-50 px-5 py-10 sm:px-10">
        <div className="anim-entrada w-full max-w-md">
          <div className="mb-6 flex items-center gap-3 lg:hidden">
            <img src={escudo} alt="" className="h-11 w-auto" />
            <div className="leading-tight"><div className="font-display font-bold text-primary">Portal UNT</div><div className="text-xs text-gray-600">Panel de contenido</div></div>
          </div>
          <div className="rounded-2xl border border-gray-200 bg-white p-7 shadow-sm sm:p-9">
            <h2 className="font-display text-[1.75rem] font-bold leading-tight text-primary">Iniciar sesión</h2>
            <p className="mt-1.5 text-sm text-gray-600">Usa la cuenta de tu escuela para continuar.</p>
            <form onSubmit={enviar} autoComplete="off" className="mt-7 space-y-5">
              <Campo etiqueta="Correo">
                <div className="relative">
                  <Mail className="pointer-events-none absolute left-3.5 top-1/2 h-[18px] w-[18px] -translate-y-1/2 text-gray-400" aria-hidden="true" />
                  <input type="email" name="portal-correo" required autoComplete="off" readOnly onFocus={(e) => e.currentTarget.removeAttribute('readonly')} value={correo} onChange={(e) => setCorreo(e.target.value)} placeholder="nombre@unitru.edu.pe" className={`${claseInput} !py-3 pl-11`} />
                </div>
              </Campo>
              <Campo etiqueta="Contraseña">
                <div className="relative">
                  <Lock className="pointer-events-none absolute left-3.5 top-1/2 h-[18px] w-[18px] -translate-y-1/2 text-gray-400" aria-hidden="true" />
                  <input type={ver ? 'text' : 'password'} name="portal-clave" required autoComplete="new-password" readOnly onFocus={(e) => e.currentTarget.removeAttribute('readonly')} value={clave} onChange={(e) => setClave(e.target.value)} className={`${claseInput} !py-3 pl-11 pr-12 tracking-wider`} />
                  <button type="button" onClick={() => setVer(!ver)} aria-label={ver ? 'Ocultar contraseña' : 'Mostrar contraseña'} className="absolute right-2 top-1/2 grid h-9 w-9 -translate-y-1/2 place-items-center rounded-lg text-gray-500 transition-colors hover:bg-gray-100 hover:text-primary focus-visible:ring-2 focus-visible:ring-gold">
                    {ver ? <EyeOff className="h-[18px] w-[18px]" /> : <Eye className="h-[18px] w-[18px]" />}
                  </button>
                </div>
              </Campo>
              {error && <ErrorCaja mensaje={error} />}
              <Boton type="submit" cargando={enviando} className="w-full !py-3 !text-[15px]">{enviando ? 'Ingresando…' : 'Ingresar'}</Boton>
            </form>
          </div>
          <p className="mt-5 flex items-center justify-center gap-1.5 text-center text-xs text-gray-600"><ShieldCheck className="h-4 w-4 text-success" aria-hidden="true" /> Conexión protegida · ¿Problemas para entrar? Pide ayuda al administrador.</p>
        </div>
      </section>
    </main>
  );
}
