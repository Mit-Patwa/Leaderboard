import React from 'react';
import ReactDOM from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';  // ✅ This line is required
import App from './App';
import './index.css'; // optional

ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <BrowserRouter>  {/* ✅ Must wrap App in BrowserRouter */}
      <App/>
    </BrowserRouter>
  </React.StrictMode>
);
