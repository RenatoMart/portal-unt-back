import { lazy, Suspense } from 'react';
import { Navigate, Route, Routes, useLocation } from 'react-router-dom';
import { useSesion } from './lib/sesion';
import { EsqueletoBloques, Cargando } from './components/ui';
import Layout from './components/Layout';
import ConsolaLayout from './components/ConsolaLayout';
import Login from './pages/Login';
import Inicio from './pages/Inicio';

// Cada pantalla se descarga solo cuando se entra a ella: el primer arranque pesa mucho menos.
const ContenidoLista = lazy(() => import('./pages/ContenidoLista'));
const ContenidoEditor = lazy(() => import('./pages/ContenidoEditor'));
const DocentesLista = lazy(() => import('./pages/DocentesLista'));
const DocenteEditor = lazy(() => import('./pages/DocenteEditor'));
const NoticiasLista = lazy(() => import('./pages/NoticiasLista'));
const NoticiaEditor = lazy(() => import('./pages/NoticiaEditor'));
const PlanesLista = lazy(() => import('./pages/PlanesLista'));
const PlanDetalle = lazy(() => import('./pages/PlanDetalle'));
const Archivos = lazy(() => import('./pages/Archivos'));
const Consultas = lazy(() => import('./pages/Consultas'));
const Consola = lazy(() => import('./pages/Consola'));
const ConsolaCuentas = lazy(() => import('./pages/Consola').then((m) => ({ default: m.ConsolaCuentas })));

export default function App() {
  const { usuario, cargando } = useSesion();
  const { pathname } = useLocation();
  if (cargando) return <Cargando texto="Iniciando…" />;
  if (!usuario) return <Login />;
  const superadmin = !!usuario.roles?.some((r) => r.rol === 'superadmin');
  // El superadministrador tiene su propia consola; el panel de escuela queda para entrar a supervisar una.
  if (superadmin && pathname === '/') return <Navigate to="/consola" replace />;
  const enConsola = superadmin && pathname.startsWith('/consola');
  if (enConsola) {
    return (
      <ConsolaLayout>
        <Suspense fallback={<EsqueletoBloques n={3} />}>
          <Routes>
            <Route path="/consola" element={<Consola />} />
            <Route path="/consola/cuentas" element={<ConsolaCuentas />} />
            <Route path="*" element={<Navigate to="/consola" replace />} />
          </Routes>
        </Suspense>
      </ConsolaLayout>
    );
  }
  return (
    <Layout>
      <Suspense fallback={<EsqueletoBloques n={3} />}>
        <Routes>
          <Route path="/" element={<Inicio />} />
          <Route path="/escuela" element={<Inicio />} />
          <Route path="/contenido" element={<ContenidoLista />} />
          <Route path="/contenido/:clave" element={<ContenidoEditor />} />
          <Route path="/docentes" element={<DocentesLista />} />
          <Route path="/docentes/:id" element={<DocenteEditor />} />
          <Route path="/noticias" element={<NoticiasLista />} />
          <Route path="/noticias/nueva" element={<Navigate to="/noticias/nuevo" replace />} />
          <Route path="/noticias/:id" element={<NoticiaEditor />} />
          <Route path="/plan" element={<PlanesLista />} />
          <Route path="/plan/:id" element={<PlanDetalle />} />
          <Route path="/archivos" element={<Archivos />} />
          <Route path="/consultas" element={<Consultas />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </Suspense>
    </Layout>
  );
}
