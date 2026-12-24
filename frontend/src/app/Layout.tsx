import { useEffect, useRef, useState } from 'react';
import { Link, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api, qs } from '../shared/api';
import { fmtVND, normCategory, normProduct, unwrapList } from '../shared/lib';
import { I, Icon } from '../shared/ui';
import { isAdminUser, useStore } from './store';
import type { Category } from '../shared/types';

function SearchBox() {
  const [q, setQ] = useState('');
  const [debounced, setDebounced] = useState('');
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const navigate = useNavigate();
  const boxRef = useRef<HTMLDivElement>(null);

  useEffect(() => { const t = setTimeout(() => setDebounced(q.trim()), 250); return () => clearTimeout(t); }, [q]);
  useEffect(() => {
    const onDoc = (e: MouseEvent) => { if (!boxRef.current?.contains(e.target as Node)) setOpen(false); };
    document.addEventListener('mousedown', onDoc);
    return () => document.removeEventListener('mousedown', onDoc);
  }, []);

  const suggestQ = useQuery({
    queryKey: ['suggest', debounced], enabled: debounced.length >= 2, retry: false,
    queryFn: async () => unwrapList(await api(`/search/suggest${qs({ q: debounced })}`)).map(normProduct),
  });
  const suggestions = suggestQ.data ?? [];

  const go = (term: string) => { setOpen(false); navigate(`/catalog?q=${encodeURIComponent(term)}`); };

  return (
    <div className="searchbox" ref={boxRef}>
      <form role="search" onSubmit={(e) => { e.preventDefault(); if (q.trim()) go(q.trim()); }}>
        <Icon d={I.search} size={20} />
        <input
          value={q} onChange={(e) => { setQ(e.target.value); setOpen(true); setActive(-1); }}
          onFocus={() => setOpen(true)}
          onKeyDown={(e) => {
            if (e.key === 'ArrowDown') { e.preventDefault(); setActive((a) => Math.min(a + 1, suggestions.length - 1)); }
            if (e.key === 'ArrowUp') { e.preventDefault(); setActive((a) => Math.max(a - 1, -1)); }
            if (e.key === 'Enter' && active >= 0 && suggestions[active]) { e.preventDefault(); setOpen(false); navigate(`/product/${suggestions[active].slug}`); }
            if (e.key === 'Escape') setOpen(false);
          }}
          placeholder="Tìm chuột FPS dưới 1 triệu, phím 75%, headset…" aria-label="Tìm sản phẩm"
          aria-expanded={open && debounced.length >= 2} aria-controls="search-suggest" autoComplete="off" />
        <button type="submit" className="search-go">Tìm</button>
      </form>
      {open && debounced.length >= 2 && (
        <div className="suggest" id="search-suggest" role="listbox">
          {suggestQ.isLoading && <p className="suggest-note">Đang tìm…</p>}
          {!suggestQ.isLoading && suggestions.length === 0 && (
            <button className="suggest-note as-btn" onClick={() => go(debounced)}>Không có gợi ý khớp — xem kết quả cho “{debounced}”</button>
          )}
          {suggestions.slice(0, 7).map((p, i) => (
            <button key={String(p.id)} role="option" aria-selected={i === active} className={`suggest-item ${i === active ? 'on' : ''}`}
              onMouseEnter={() => setActive(i)} onClick={() => { setOpen(false); navigate(`/product/${p.slug}`); }}>
              {p.imageUrl ? <img src={p.imageUrl} alt="" /> : <span className="suggest-noimg" />}
              <span className="suggest-main"><strong>{p.name}</strong><small>{p.categoryName}{p.stock > 0 ? ` · còn ${p.stock}` : ' · hết hàng'}</small></span>
              <span className="suggest-price">{fmtVND(p.price)}</span>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

export default function Layout() {
  const { cartCount, user, compare, clearCompare, toasts } = useStore();
  const [menuOpen, setMenuOpen] = useState(false);
  const location = useLocation();
  useEffect(() => { setMenuOpen(false); window.scrollTo({ top: 0 }); }, [location.pathname]);

  const catQ = useQuery({
    queryKey: ['categories'], staleTime: 5 * 60_000,
    queryFn: async () => unwrapList(await api('/categories')).map(normCategory),
  });
  const categories: Category[] = catQ.data?.length ? catQ.data : [
    { slug: 'mouse', name: 'Chuột' }, { slug: 'keyboard', name: 'Bàn phím' }, { slug: 'headset', name: 'Tai nghe' },
    { slug: 'monitor', name: 'Màn hình' }, { slug: 'chair', name: 'Ghế gaming' }, { slug: 'mousepad', name: 'Lót chuột' },
  ].map((c) => ({ ...c, raw: {} }));

  const dark = location.pathname === '/' || location.pathname.startsWith('/setup');

  return (
    <div className={`shell ${dark ? 'shell-dark' : ''}`}>
      <a className="skip-link" href="#main">Bỏ qua tới nội dung</a>
      <header className="header">
        <div className="wrap header-row">
          <Link to="/" className="logo" aria-label="GearForge — trang chủ"><span className="logo-mark">F</span>Gear<em>Forge</em></Link>
          <div className="header-search"><SearchBox /></div>
          <nav className="header-actions" aria-label="Tài khoản và giỏ hàng">
            <Link to="/wishlist" className="h-action" aria-label="Danh sách mua sau"><Icon d={I.heart} /><span>Mua sau</span></Link>
            <Link to={user ? '/account' : '/login'} className="h-action" aria-label={user ? `Tài khoản ${user.name}` : 'Đăng nhập'}>
              <Icon d={I.user} /><span>{user ? user.name.split(' ').slice(-1)[0] : 'Đăng nhập'}</span>
            </Link>
            <Link to="/cart" className="h-action" aria-label={`Giỏ hàng, ${cartCount} sản phẩm`}>
              <Icon d={I.cart} /><span>Giỏ</span>
              {cartCount > 0 && <span className="cart-badge">{cartCount}</span>}
            </Link>
            <button className="icon-btn only-mobile" aria-label="Mở menu danh mục" aria-expanded={menuOpen} onClick={() => setMenuOpen((v) => !v)}><Icon d={I.menu} /></button>
          </nav>
        </div>
        <div className="wrap header-search-mobile"><SearchBox /></div>
        <nav className={`cat-nav wrap ${menuOpen ? 'open' : ''}`} aria-label="Danh mục sản phẩm">
          {categories.map((c) => (
            <NavLink key={c.slug} to={`/catalog?category=${c.slug}`} className={({ isActive }) => (isActive && location.search.includes(c.slug) ? 'on' : '')}>{c.name}</NavLink>
          ))}
          <NavLink to="/setup" className="cat-nav-cta">Build setup</NavLink>
          <NavLink to="/orders">Tra cứu đơn</NavLink>
          {isAdminUser(user) && <NavLink to="/admin" className="cat-nav-admin">Quản trị</NavLink>}
        </nav>
      </header>

      <main id="main"><Outlet /></main>

      <footer className="footer">
        <div className="wrap footer-grid">
          <div>
            <Link to="/" className="logo"><span className="logo-mark">F</span>Gear<em>Forge</em></Link>
            <p>Gear chọn theo nhu cầu thật — thông số diễn giải dễ hiểu, giá và tồn kho rõ ràng trước khi bạn bấm mua.</p>
            <p className="footer-sim">Thanh toán trên GearForge là <strong>giả lập cho mục đích demo, không thu tiền thật</strong>.</p>
          </div>
          <nav aria-label="Mua sắm">
            <h4>Mua sắm</h4>
            {categories.slice(0, 6).map((c) => <Link key={c.slug} to={`/catalog?category=${c.slug}`}>{c.name}</Link>)}
          </nav>
          <nav aria-label="Hỗ trợ">
            <h4>Hỗ trợ</h4>
            <Link to="/orders">Tra cứu đơn hàng</Link>
            <Link to="/setup">Build Your Setup</Link>
            <Link to="/compare">So sánh sản phẩm</Link>
            <Link to="/wishlist">Danh sách mua sau</Link>
          </nav>
          <div>
            <h4>Cam kết</h4>
            <ul className="footer-list">
              <li><Icon d={I.shield} size={17} /> Bảo hành theo từng sản phẩm, ghi rõ chính hãng / xách tay.</li>
              <li><Icon d={I.check} size={17} /> Đổi trả trong 7 ngày nếu lỗi nhà sản xuất.</li>
              <li><Icon d={I.truck} size={17} /> Phí giao hiện ngay trong giỏ, không phí ẩn ở bước cuối.</li>
            </ul>
          </div>
        </div>
        <div className="wrap footer-bottom">© 2026 GearForge — dự án portfolio. Ảnh sản phẩm là ảnh mockup có ghi nguồn trong hồ sơ dự án.</div>
      </footer>

      {compare.length > 0 && !location.pathname.startsWith('/compare') && (
        <div className="compare-bar" role="region" aria-label="Thanh so sánh">
          <div className="compare-thumbs">
            {compare.map((p) => p.imageUrl ? <img key={String(p.id)} src={p.imageUrl} alt={p.name} title={p.name} /> : <span key={String(p.id)} className="compare-thumb-ph">{p.name.slice(0, 1)}</span>)}
          </div>
          <span className="compare-bar-text">So sánh {compare.length}/3{compare.length < 2 ? ' — chọn thêm 1 món nữa' : ''}</span>
          <button className="btn btn-ghost btn-sm" onClick={clearCompare}>Xóa</button>
          <Link to="/compare" className={`btn btn-lime btn-sm ${compare.length < 2 ? 'disabled-link' : ''}`} aria-disabled={compare.length < 2}
            onClick={(e) => { if (compare.length < 2) e.preventDefault(); }}>So sánh ngay</Link>
        </div>
      )}

      <div className="toasts" aria-live="polite">
        {toasts.map((t) => <div key={t.id} className={`toast ${t.kind}`}>{t.text}</div>)}
      </div>
    </div>
  );
}
