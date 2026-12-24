import { useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api } from '../shared/api';
import { normProduct, unwrapList } from '../shared/lib';
import { EmptyState, ErrorState, ProductCard, SkeletonGrid } from '../shared/ui';
import { isAdminUser, useStore } from '../app/store';

export const DEMO_ACCOUNTS = [
  { label: 'Khách demo', email: 'customer@gearforge.local', password: 'Customer@123456' },
  { label: 'Admin demo', email: 'admin@gearforge.local', password: 'Admin@123456' },
];

export function LoginPage() {
  const { login, toast } = useStore();
  const navigate = useNavigate();
  const location = useLocation();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const from = (location.state as any)?.from || '/account';

  const submit = async (e: React.FormEvent, em = email, pw = password) => {
    e.preventDefault(); setBusy(true); setError('');
    try { const u = await login(em.trim(), pw); toast(`Xin chào ${u.name}!`); navigate(isAdminUser(u) && from === '/account' ? '/admin' : from); }
    catch (err: any) { setError(err.message || 'Đăng nhập chưa thành công.'); }
    finally { setBusy(false); }
  };

  return (
    <div className="page-light"><div className="wrap narrow">
      <div className="auth-card">
        <h1>Đăng nhập</h1>
        <p className="muted">Xem đơn của bạn, wishlist và thanh toán nhanh hơn. Mua hàng không cần tài khoản vẫn được.</p>
        <form onSubmit={submit}>
          <label className="field">Email<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" required /></label>
          <label className="field">Mật khẩu<input type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" required /></label>
          {error && <p className="field-error" role="alert">{error}</p>}
          <button className="btn btn-lime btn-block btn-lg" disabled={busy}>{busy ? 'Đang đăng nhập…' : 'Đăng nhập'}</button>
        </form>
        <div className="demo-box">
          <span className="field-label">Tài khoản demo — bấm là vào thử ngay</span>
          {DEMO_ACCOUNTS.map((a) => (
            <button key={a.email} className="demo-account" disabled={busy}
              onClick={(e) => { setEmail(a.email); setPassword(a.password); submit(e, a.email, a.password); }}>
              <strong>{a.label}</strong><span>{a.email} · {a.password}</span>
            </button>
          ))}
        </div>
        <p className="muted center">Chưa có tài khoản? <Link to="/register">Đăng ký</Link></p>
      </div>
    </div></div>
  );
}

export function RegisterPage() {
  const { register, toast } = useStore();
  const navigate = useNavigate();
  const [form, setForm] = useState({ name: '', email: '', phone: '', password: '' });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) => setForm((f) => ({ ...f, [k]: e.target.value }));
  return (
    <div className="page-light"><div className="wrap narrow">
      <div className="auth-card">
        <h1>Tạo tài khoản</h1>
        <p className="muted">Giỏ hàng hiện tại sẽ được giữ nguyên và gộp vào tài khoản của bạn.</p>
        <form onSubmit={async (e) => {
          e.preventDefault(); setBusy(true); setError('');
          try { await register(form.name.trim(), form.email.trim(), form.phone.trim(), form.password); toast('Đã tạo tài khoản. Chào mừng bạn tới GearForge!'); navigate('/account'); }
          catch (err: any) { setError(err.message || 'Đăng ký chưa thành công.'); }
          finally { setBusy(false); }
        }}>
          <label className="field">Họ tên<input value={form.name} onChange={set('name')} autoComplete="name" required /></label>
          <label className="field">Email<input type="email" value={form.email} onChange={set('email')} autoComplete="email" required /></label>
          <label className="field">Số điện thoại<input value={form.phone} onChange={set('phone')} inputMode="tel" autoComplete="tel" /></label>
          <label className="field">Mật khẩu<input type="password" value={form.password} onChange={set('password')} autoComplete="new-password" required minLength={6} /></label>
          {error && <p className="field-error" role="alert">{error}</p>}
          <button className="btn btn-lime btn-block btn-lg" disabled={busy}>{busy ? 'Đang tạo…' : 'Đăng ký'}</button>
        </form>
        <p className="muted center">Đã có tài khoản? <Link to="/login">Đăng nhập</Link></p>
      </div>
    </div></div>
  );
}

export function AccountPage() {
  const { user, logout } = useStore();
  const navigate = useNavigate();
  if (!user) {
    return <div className="page-light"><div className="wrap narrow">
      <EmptyState title="Bạn chưa đăng nhập" hint="Đăng nhập để xem đơn hàng và wishlist của bạn."
        action={<Link className="btn btn-lime" to="/login">Đăng nhập</Link>} />
    </div></div>;
  }
  return (
    <div className="page-light"><div className="wrap narrow">
      <h1>Tài khoản</h1>
      <div className="auth-card">
        <dl className="summary-rows">
          <div><dt>Họ tên</dt><dd>{user.name}</dd></div>
          <div><dt>Email</dt><dd>{user.email}</dd></div>
          {user.phone && <div><dt>Điện thoại</dt><dd>{user.phone}</dd></div>}
          {user.roles.length > 0 && <div><dt>Vai trò</dt><dd>{user.roles.join(', ')}</dd></div>}
        </dl>
        <div className="row-gap">
          <Link className="btn btn-lime" to="/orders">Đơn của tôi</Link>
          <Link className="btn btn-dark" to="/wishlist">Danh sách mua sau</Link>
          {isAdminUser(user) && <Link className="btn btn-dark" to="/admin">Vào quản trị</Link>}
          <button className="btn btn-ghost" onClick={() => { logout(); navigate('/'); }}>Đăng xuất</button>
        </div>
      </div>
    </div></div>
  );
}

export function WishlistPage() {
  const { user, wishlistIds } = useStore();
  const wishlistQ = useQuery({
    queryKey: ['wishlist-products', user?.email, [...wishlistIds].join(',')],
    enabled: wishlistIds.size > 0, retry: false,
    queryFn: async () => {
      if (user) {
        const data = await api('/wishlist');
        const items = unwrapList(data);
        const products = items.map((w: any) => normProduct(w.product ?? w)).filter((p) => p.name !== 'Sản phẩm' || p.imageUrl);
        if (products.length) return products;
      }
      const all = unwrapList(await api('/products?page_size=100')).map(normProduct);
      return all.filter((p) => wishlistIds.has(String(p.id)));
    },
  });
  return (
    <div className="page-light"><div className="wrap">
      <h1>Mua sau</h1>
      <p className="muted">Món bạn lưu để cân nhắc thêm. Giá và tồn kho luôn cập nhật theo thời điểm xem.</p>
      {wishlistIds.size === 0 ? (
        <EmptyState title="Chưa lưu món nào" hint="Bấm biểu tượng trái tim trên thẻ sản phẩm để lưu mua sau."
          action={<Link className="btn btn-lime" to="/catalog">Xem sản phẩm</Link>} />
      ) : wishlistQ.isLoading ? <SkeletonGrid n={4} /> : wishlistQ.isError ? (
        <ErrorState message={(wishlistQ.error as Error).message} onRetry={() => wishlistQ.refetch()} />
      ) : wishlistQ.data?.length ? (
        <div className="grid-products">{wishlistQ.data.map((p) => <ProductCard key={String(p.id)} p={p} />)}</div>
      ) : (
        <EmptyState title="Không tải được danh sách đã lưu" hint="Sản phẩm có thể đã bị ẩn khỏi cửa hàng." />
      )}
    </div></div>
  );
}
