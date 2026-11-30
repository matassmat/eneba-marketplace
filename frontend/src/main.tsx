// Entry point: mounts React into <div id="root"> and wraps the app in
// the router (URLs -> pages) and the cart provider (cart state for every page).
// global.css must be imported FIRST: CSS is added to the page in import order,
// and later rules win. Component *.module.css files (imported through App)
// must come after it so they can override global classes like .container.
import './styles/global.css'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import App from './App.tsx'
import { CartProvider } from './cart/CartContext.tsx'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <CartProvider>
        <App />
      </CartProvider>
    </BrowserRouter>
  </StrictMode>,
)
