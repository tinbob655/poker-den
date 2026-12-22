import { StrictMode, Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import Router from "./pages/Router.tsx";
import {BrowserRouter} from "react-router";
import './scss/index.scss';

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>

      <Suspense>
        <div id={"content"}>
          <Router/>
        </div>
      </Suspense>

    </BrowserRouter>
  </StrictMode>,
)
