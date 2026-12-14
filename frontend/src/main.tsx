import React from 'react';
import { createRoot } from 'react-dom/client';
import './styles/theme.css';
import App from './App';
import { TooltipProvider } from './components/Tooltip';

const container = document.getElementById('root');
if (container) {
  createRoot(container).render(
    <React.StrictMode>
      <TooltipProvider>
        <App />
      </TooltipProvider>
    </React.StrictMode>,
  );
}
