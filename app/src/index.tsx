import React from 'react';
import { createRoot } from 'react-dom/client';
import { configure } from 'mobx';
import './i18n';
import './index.css';
import { log } from 'util/log';
import App from './App';

log.info('Rendering the App');

// ensure all state updates are made inside of an action
configure({ enforceActions: 'observed' });

createRoot(document.getElementById('root') as HTMLElement).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
