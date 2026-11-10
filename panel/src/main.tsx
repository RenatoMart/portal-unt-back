import React from 'react';
import ReactDOM from 'react-dom/client';
import { HashRouter } from 'react-router-dom';
import App from './App';
import { SesionProvider } from './lib/sesion';
import { AvisosProvider, ConfirmarProvider } from './components/ui';
import './index.css';

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <HashRouter>
      <AvisosProvider>
        <ConfirmarProvider>
          <SesionProvider>
            <App />
          </SesionProvider>
        </ConfirmarProvider>
      </AvisosProvider>
    </HashRouter>
  </React.StrictMode>,
);
