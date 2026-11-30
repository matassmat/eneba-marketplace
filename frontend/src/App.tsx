// The layout (header + footer on every page) and the list of routes: which URL shows which page.
import { Navigate, Route, Routes } from 'react-router'
import Header from './components/Header/Header.tsx'
import Footer from './components/Footer/Footer.tsx'
import StorePage from './pages/StorePage/StorePage.tsx'
import ProductPage from './pages/ProductPage/ProductPage.tsx'
import CartPage from './pages/CartPage/CartPage.tsx'
import MessagePage from './pages/MessagePage/MessagePage.tsx'

export default function App() {
  return (
    <>
      <Header />
      <main>
        <Routes>
          {/* No homepage yet, so "/" sends you to the store. */}
          <Route path="/" element={<Navigate to="/store" replace />} />
          <Route path="/store" element={<StorePage />} />
          <Route path="/product/:slug" element={<ProductPage />} />
          <Route path="/cart" element={<CartPage />} />
          <Route path="/login" element={<MessagePage title="Login" text="Login and registration come in the auth step." />} />
          <Route path="*" element={<MessagePage title="Page not found" text="This page doesn't exist." />} />
        </Routes>
      </main>
      <Footer />
    </>
  )
}
