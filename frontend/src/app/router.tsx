import { createBrowserRouter, Link } from 'react-router-dom';
import Layout from './Layout';
import Home from '../pages/Home';
import Catalog from '../pages/Catalog';
import ProductPage from '../pages/Product';
import ComparePage from '../pages/Compare';
import SetupPage from '../pages/Setup';
import CartPage from '../pages/Cart';
import CheckoutPage from '../pages/Checkout';
import OrdersPage from '../pages/Orders';
import AdminPage from '../pages/Admin';
import { AccountPage, LoginPage, RegisterPage, WishlistPage } from '../pages/Auth';
import { EmptyState } from '../shared/ui';

const NotFound = () => (
  <div className="page-light"><div className="wrap narrow">
    <EmptyState title="Trang này không tồn tại" hint="Đường dẫn có thể đã đổi. Về trang chủ để tìm lại món bạn cần."
      action={<Link className="btn btn-lime" to="/">Về trang chủ</Link>} />
  </div></div>
);

export const router = createBrowserRouter([
  {
    element: <Layout />,
    children: [
      { path: '/', element: <Home /> },
      { path: '/catalog', element: <Catalog /> },
      { path: '/products', element: <Catalog /> },
      { path: '/product/:slug', element: <ProductPage /> },
      { path: '/compare', element: <ComparePage /> },
      { path: '/setup', element: <SetupPage /> },
      { path: '/cart', element: <CartPage /> },
      { path: '/checkout', element: <CheckoutPage /> },
      { path: '/orders', element: <OrdersPage /> },
      { path: '/orders/:code', element: <OrdersPage /> },
      { path: '/login', element: <LoginPage /> },
      { path: '/register', element: <RegisterPage /> },
      { path: '/account', element: <AccountPage /> },
      { path: '/wishlist', element: <WishlistPage /> },
      { path: '/admin', element: <AdminPage /> },
      { path: '*', element: <NotFound /> },
    ],
  },
]);
