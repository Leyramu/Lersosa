import { ensureBrowserSupport } from '@/lib/browserCheck';
import React from 'react';
import ReactDOM from 'react-dom/client';
import App from './app/App';
import 'antd/dist/reset.css';
import './styles/index.scss';

// 浏览器兼容性检测
ensureBrowserSupport();

const rootEl = document.getElementById('root');
if (!rootEl) throw new Error('Root element #root not found');

ReactDOM.createRoot(rootEl).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
);
