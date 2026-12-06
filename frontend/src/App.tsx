// The layout (header + footer on every page) and the list of routes: which URL shows which page.
import { Route, Routes } from 'react-router'
import Header from './components/Header/Header.tsx'
import Footer from './components/Footer/Footer.tsx'
import HomePage from './pages/HomePage/HomePage.tsx'
import StorePage from './pages/StorePage/StorePage.tsx'
import ProductPage from './pages/ProductPage/ProductPage.tsx'
import CartPage from './pages/CartPage/CartPage.tsx'
import MessagePage from './pages/MessagePage/MessagePage.tsx'
import AuthPage from './pages/AuthPage/AuthPage.tsx'
import WishlistPage from './pages/WishlistPage/WishlistPage.tsx'
import OrdersPage from './pages/OrdersPage/OrdersPage.tsx'
import CheckoutSuccessPage from './pages/CheckoutSuccessPage/CheckoutSuccessPage.tsx'
import RequireAuth from './components/RequireAuth.tsx'
import PendingCheckoutSync from './components/PendingCheckoutSync.tsx'
import ScrollManager from './components/ScrollManager.tsx'
import ServerWakeNotice from './components/ServerWakeNotice/ServerWakeNotice.tsx'

export default function App() {
  return (
    <>
      <PendingCheckoutSync />
      <ScrollManager />
      <Header />
      <main>
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/store" element={<StorePage />} />
          <Route path="/product/:slug" element={<ProductPage />} />
          <Route path="/cart" element={<CartPage />} />
          <Route path="/login" element={<AuthPage mode="login" />} />
          <Route path="/register" element={<AuthPage mode="register" />} />
          {/* Pages that need login. */}
          <Route path="/wishlist" element={<RequireAuth><WishlistPage /></RequireAuth>} />
          <Route path="/orders" element={<RequireAuth><OrdersPage /></RequireAuth>} />
          <Route path="/checkout/success" element={<RequireAuth><CheckoutSuccessPage /></RequireAuth>} />
          <Route path="*" element={<MessagePage title="Page not found" text="This page doesn't exist." />} />
        </Routes>
      </main>
      <Footer />
      <ServerWakeNotice />
    </>
  )
}
