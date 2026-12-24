import { useEffect, useRef, useState, type ReactNode } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useStore } from '../app/store';
import { deliveryText, fmtVND, stockText } from './lib';
import type { Product } from './types';

export const Icon = ({ d, size = 20 }: { d: string; size?: number }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d={d} /></svg>
);
export const I = {
  search: 'M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14zM21 21l-4.3-4.3',
  cart: 'M3 3h2l2.4 12.4A2 2 0 0 0 9.4 17h7.9a2 2 0 0 0 2-1.6L21 7H6M9 21a1 1 0 1 0 0-2 1 1 0 0 0 0 2zM18 21a1 1 0 1 0 0-2 1 1 0 0 0 0 2z',
  user: 'M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2M12 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8z',
  heart: 'M19 14c1.5-1.5 3-3.2 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.8 0-3.4 1-4.5 2.5C10.9 4 9.3 3 7.5 3A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4 3 5.5l7 7z',
  compare: 'M8 3v18M16 3v18M3 8h5M16 8h5M3 16h5M16 16h5',
  x: 'M18 6 6 18M6 6l12 12',
  check: 'M20 6 9 17l-5-5',
  chevD: 'M6 9l6 6 6-6',
  trash: 'M3 6h18M8 6V4h8v2M6 6l1 15h10l1-15M10 11v6M14 11v6',
  shield: 'M12 22s8-3.5 8-10V5l-8-3-8 3v7c0 6.5 8 10 8 10z',
  truck: 'M1 8h13v9H1zM14 11h4l3 3v3h-7zM5.5 20a1.8 1.8 0 1 0 0-3.6 1.8 1.8 0 0 0 0 3.6zM17.5 20a1.8 1.8 0 1 0 0-3.6 1.8 1.8 0 0 0 0 3.6z',
  zap: 'M13 2 4 14h6l-1 8 9-12h-6z',
  star: 'M12 2l3 6.6 7 .8-5.2 4.8 1.4 7L12 17.8 5.8 21.2l1.4-7L2 9.4l7-.8z',
  eye: 'M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7zM12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z',
  menu: 'M4 6h16M4 12h16M4 18h16',
  arrowR: 'M5 12h14M13 6l6 6-6 6',
  package: 'M21 8l-9-5-9 5v8l9 5 9-5zM3 8l9 5 9-5M12 13v8',
};

export const Stars = ({ value, size = 14 }: { value: number; size?: number }) => (
  <span className="stars" aria-label={`Đánh giá ${value.toFixed(1)} trên 5`}>
    {[1, 2, 3, 4, 5].map((i) => (
      <svg key={i} width={size} height={size} viewBox="0 0 24 24" aria-hidden="true" fill={value >= i - 0.25 ? 'currentColor' : 'none'} stroke="currentColor" strokeWidth="1.6"><path d={I.star} /></svg>
    ))}
  </span>
);

export const Price = ({ value, compareAt, large }: { value: number; compareAt?: number; large?: boolean }) => (
  <span className={`price ${large ? 'price-lg' : ''}`}>
    <strong>{fmtVND(value)}</strong>
    {compareAt && compareAt > value ? <s>{fmtVND(compareAt)}</s> : null}
    {compareAt && compareAt > value ? <em>-{Math.round((1 - value / compareAt) * 100)}%</em> : null}
  </span>
);

export const SkeletonGrid = ({ n = 8 }: { n?: number }) => (
  <div className="grid-products" aria-busy="true" aria-label="Đang tải sản phẩm">
    {Array.from({ length: n }).map((_, i) => <div key={i} className="skeleton-card"><div className="sk sk-img" /><div className="sk sk-line w70" /><div className="sk sk-line w45" /><div className="sk sk-line w55" /></div>)}
  </div>
);

export const EmptyState = ({ title, hint, action }: { title: string; hint?: string; action?: ReactNode }) => (
  <div className="state-box"><h3>{title}</h3>{hint && <p>{hint}</p>}{action}</div>
);

export const ErrorState = ({ message, onRetry }: { message?: string; onRetry: () => void }) => (
  <div className="state-box" role="alert">
    <h3>Chưa tải được dữ liệu</h3>
    <p>{message || 'Máy chủ chưa phản hồi. Thử lại sau ít giây.'}</p>
    <button className="btn btn-dark" onClick={onRetry}>Thử lại</button>
  </div>
);

export function Modal({ open, onClose, title, children, sheet }: { open: boolean; onClose: () => void; title: string; children: ReactNode; sheet?: boolean }) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const prev = document.activeElement as HTMLElement | null;
    ref.current?.querySelector<HTMLElement>('button, a, input, select')?.focus();
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose(); };
    document.addEventListener('keydown', onKey);
    document.body.style.overflow = 'hidden';
    return () => { document.removeEventListener('keydown', onKey); document.body.style.overflow = ''; prev?.focus?.(); };
  }, [open, onClose]);
  if (!open) return null;
  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div ref={ref} className={`modal ${sheet ? 'modal-sheet' : ''}`} role="dialog" aria-modal="true" aria-label={title} onClick={(e) => e.stopPropagation()}>
        <div className="modal-head"><h3>{title}</h3><button className="icon-btn" onClick={onClose} aria-label="Đóng"><Icon d={I.x} /></button></div>
        <div className="modal-body">{children}</div>
      </div>
    </div>
  );
}

export function useCountdown(endsAt?: string) {
  const [left, setLeft] = useState('');
  useEffect(() => {
    if (!endsAt) { setLeft(''); return; }
    const tick = () => {
      const ms = new Date(endsAt).getTime() - Date.now();
      if (ms <= 0) { setLeft('Đã kết thúc'); return; }
      const s = Math.floor(ms / 1000);
      const h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60), sec = s % 60;
      setLeft(`${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(sec).padStart(2, '0')}`);
    };
    tick();
    const t = setInterval(tick, 1000);
    return () => clearInterval(t);
  }, [endsAt]);
  return left;
}

export function ProductCard({ p, dark }: { p: Product; dark?: boolean }) {
  const { addToCart, toggleCompare, inCompare, wishlistIds, toggleWishlist, toast } = useStore();
  const [busy, setBusy] = useState(false);
  const [quick, setQuick] = useState(false);
  const navigate = useNavigate();
  const variant = p.variants.find((v) => v.stock > 0) || p.variants[0];
  const needsVariant = p.variants.length > 1;

  const add = async () => {
    if (needsVariant) { setQuick(true); return; }
    if (!variant) { navigate(`/product/${p.slug}`); return; }
    setBusy(true);
    try { await addToCart(variant.id); } catch (e: any) { toast(e.message, 'err'); } finally { setBusy(false); }
  };

  return (
    <article className={`p-card ${dark ? 'p-card-dark' : ''}`}>
      <div className="p-media">
        <Link to={`/product/${p.slug}`} aria-label={`Xem ${p.name}`}>
          {p.imageUrl ? <img src={p.imageUrl} alt={p.name} loading="lazy" /> : <span className="p-noimg">GearForge</span>}
        </Link>
        <div className="p-badges">{p.badges.map((b) => <span key={b} className={`badge ${b === 'Flash sale' ? 'badge-flash' : ''}`}>{b}</span>)}</div>
        <button className={`p-wish ${wishlistIds.has(String(p.id)) ? 'on' : ''}`} aria-label={wishlistIds.has(String(p.id)) ? `Bỏ ${p.name} khỏi mua sau` : `Lưu ${p.name} mua sau`} onClick={() => toggleWishlist(p).catch((e) => toast(e.message, 'err'))}>
          <Icon d={I.heart} size={18} />
        </button>
      </div>
      <div className="p-body">
        <span className="p-brand">{p.brand || p.categoryName}</span>
        <Link className="p-name" to={`/product/${p.slug}`}>{p.name}</Link>
        {p.reason && <p className="p-reason">{p.reason}</p>}
        <div className="p-meta">
          {p.reviewCount > 0 ? <span className="p-rating"><Stars value={p.rating} /> {p.rating.toFixed(1)} ({p.reviewCount})</span> : <span className="p-rating muted">Chưa có review</span>}
        </div>
        <Price value={p.price} compareAt={p.compareAtPrice} />
        <p className={`p-stock ${p.stock <= 0 ? 'out' : p.stock <= 5 ? 'low' : ''}`}>{stockText(p.stock)} · {deliveryText(p)}</p>
        <div className="p-actions">
          <button className="btn btn-lime btn-sm" disabled={busy || p.stock <= 0} onClick={add}>
            {p.stock <= 0 ? 'Hết hàng' : busy ? 'Đang thêm…' : needsVariant ? 'Chọn phiên bản' : 'Thêm vào giỏ'}
          </button>
          <button className="icon-btn bordered" aria-label={`Xem nhanh ${p.name}`} onClick={() => setQuick(true)}><Icon d={I.eye} size={18} /></button>
          <button className={`icon-btn bordered ${inCompare(p.id) ? 'on' : ''}`} aria-label={`${inCompare(p.id) ? 'Bỏ so sánh' : 'So sánh'} ${p.name}`} aria-pressed={inCompare(p.id)} onClick={() => toggleCompare(p)}><Icon d={I.compare} size={18} /></button>
        </div>
      </div>
      <QuickView p={p} open={quick} onClose={() => setQuick(false)} />
    </article>
  );
}

export function QuickView({ p, open, onClose }: { p: Product; open: boolean; onClose: () => void }) {
  const { addToCart, toggleCompare, toast } = useStore();
  const [variantId, setVariantId] = useState<string>('');
  const [busy, setBusy] = useState(false);
  useEffect(() => { if (open) setVariantId(String((p.variants.find((v) => v.stock > 0) || p.variants[0])?.id ?? '')); }, [open, p]);
  const variant = p.variants.find((v) => String(v.id) === variantId);
  const price = variant?.price ?? p.price;
  const stock = variant?.stock ?? p.stock;
  const highlights = [...p.suitableFor.slice(0, 2), ...p.specs.slice(0, 3).map((s) => `${s.label}: ${s.value}`)].slice(0, 5);
  return (
    <Modal open={open} onClose={onClose} title="Xem nhanh" sheet>
      <div className="quick">
        <div className="quick-media">{p.imageUrl && <img src={p.imageUrl} alt={p.name} />}</div>
        <div>
          <span className="p-brand">{p.brand} · {p.categoryName}</span>
          <h3 className="quick-name">{p.name}</h3>
          {p.reason && <p className="muted">{p.reason}</p>}
          {p.reviewCount > 0 && <p className="p-rating"><Stars value={p.rating} /> {p.rating.toFixed(1)} ({p.reviewCount} review)</p>}
          <Price value={price} compareAt={variant?.compareAtPrice ?? p.compareAtPrice} large />
          <p className="p-stock">{stockText(stock)} · {deliveryText(p)}{p.warrantyMonths ? ` · Bảo hành ${p.warrantyMonths} tháng` : ''}</p>
          {p.variants.length > 1 && (
            <div className="variant-row" role="group" aria-label="Chọn phiên bản">
              {p.variants.map((v) => (
                <button key={String(v.id)} className={`chip-btn ${String(v.id) === variantId ? 'on' : ''}`} disabled={v.stock <= 0} onClick={() => setVariantId(String(v.id))}>
                  {v.name}{v.stock <= 0 ? ' (hết)' : ''}
                </button>
              ))}
            </div>
          )}
          {highlights.length > 0 && <ul className="tick-list">{highlights.map((h) => <li key={h}><Icon d={I.check} size={16} />{h}</li>)}</ul>}
          <div className="row-gap">
            <button className="btn btn-lime" disabled={busy || stock <= 0 || !variant} onClick={async () => {
              if (!variant) return; setBusy(true);
              try { await addToCart(variant.id); onClose(); } catch (e: any) { toast(e.message, 'err'); } finally { setBusy(false); }
            }}>{stock <= 0 ? 'Hết hàng' : 'Thêm vào giỏ'}</button>
            <Link className="btn btn-ghost" to={`/product/${p.slug}`} onClick={onClose}>Xem chi tiết</Link>
            <button className="btn btn-ghost" onClick={() => toggleCompare(p)}>So sánh</button>
          </div>
        </div>
      </div>
    </Modal>
  );
}

export const QtyStepper = ({ value, onChange, max }: { value: number; onChange: (n: number) => void; max?: number }) => (
  <div className="qty">
    <button aria-label="Giảm số lượng" disabled={value <= 1} onClick={() => onChange(value - 1)}>−</button>
    <input aria-label="Số lượng" type="number" min={1} max={max} value={value}
      onChange={(e) => { const n = Math.max(1, Math.min(max ?? 99, Number(e.target.value) || 1)); onChange(n); }} />
    <button aria-label="Tăng số lượng" disabled={max != null && value >= max} onClick={() => onChange(value + 1)}>+</button>
  </div>
);
