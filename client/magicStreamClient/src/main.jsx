// @ts-ignore
import "bootstrap/dist/css/bootstrap.min.css";
import { StrictMode } from 'react';
import "react-bootstrap";
import { createRoot } from 'react-dom/client';
import { BrowserRouter, Route, Routes } from 'react-router-dom';
import App from './App.jsx';
import { AuthProvider } from "./context/AuthProvider.jsx";

const rootElement = document.getElementById( 'root' );

if ( !rootElement )
{
  throw new Error( 'Root element not found' );
}

createRoot( rootElement ).render(
  <StrictMode>
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          <Route path='/*' element={ <App /> } ></Route>
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  </StrictMode>,
);
