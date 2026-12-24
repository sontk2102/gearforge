import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api } from '../shared/api';
import { deliveryText, fmtDate, normProduct, normReview, stockText, unwrapList } from '../shared/lib';
import { EmptyState, ErrorState, I, Icon, Price, QtyStepper, Stars } from '../shared/ui';
import { useStore } from '../app/store';

export default function ProductPage() {
  const { slug = '' } = useParams();
  const navigate = useNavigate();
  const { addToCart, toggleCompare, inCompare, wishlistIds, toggleWishlist, toast } = useStore();
  const [variantId, setVariantId] = useState('');
  const [qty, setQty] = useState(1);
  const [busy, setBusy] = useState(false);

  const productQ = useQuery({
    queryKey: ['product', slug],
    queryFn: async () => normProduct(await api(`/products/${encodeURIComponent(slug)}`)),
  });
  const p = productQ.data;
  const reviewsQ = useQuery({
    queryKey: ['reviews', slug], enabled: Boolean(p), retry: false,
    queryFn: async () => unwrapList(await api(`/products/${encodeURIComponent(slug)}/reviews`)).map(normReview),
  });

  useEffect(() => {
    if (p && !variantId) setVariantId(String((p.variants.find((v) => v.stock > 0) || p.variants[0])?.id ?? ''));
  }, [p, variantId]);
  useEffect(() => { setVariantId(''); setQty(1); }, [slug]);

  const variant = p?.variants.find((v) => String(v.id) === variantId);
  const price = variant?.price ?? p?.price ?? 0;
  const stock = variant?.stock ?? p?.stock ?? 0;
  const reviews = reviewsQ.data ?? [];
  const dist = useMemo(() => [5, 4, 3, 2, 1].map((s) => ({ s, n: reviews.filter((r) => Math.round(r.rating) === s).length })), [reviews]);

  if (productQ.isLoading) return <div className="page-light"><div className="wrap"><div className="skeleton-card tall"><div className="sk sk-img" /><div className="sk sk-line w70" /><div className="sk sk-line w45" /></div></div></div>;
  if (productQ.isError || !p) return <div className="page-light"><div className="wrap"><ErrorState message={(productQ.error as Error)?.message || 'Không tìm thấy sản phẩm.'} onRetry={() => productQ.refetch()} /></div></div>;

  const add = async (goCart = false) => {
    if (!variant) { toast('Sản phẩm chưa có phiên bản để mua.', 'err'); return; }
    setBusy(true);
    try { await addToCart(variant.id, qty); if (goCart) navigate('/cart'); }
    catch (e: any) { toast(e.message, 'err'); } finally { setBusy(false); }
  };

  return (
    <div className="page-light">
      <div className="wrap">
        <nav className="breadcrumb" aria-label="Đường dẫn">
          <Link to="/">Trang chủ</Link> / <Link to={`/catalog?category=${p.categorySlug}`}>{p.categoryName || 'Danh mục'}</Link> / <span aria-current="page">{p.name}</span>
        </nav>

        <div className="product-layout">
          <div className="product-media">
            {p.imageUrl ? <img src={p.imageUrl} alt={p.name} /> : <span className="p-noimg big">GearForge</span>}
            <div className="p-badges">{p.badges.map((b) => <span key={b} className={`badge ${b === 'Flash sale' ? 'badge-flash' : ''}`}>{b}</span>)}</div>
          </div>

          <div className="product-info">
            <span className="p-brand">{p.brand} · {p.categoryName}</span>
            <h1>{p.name}</h1>
            {p.reason && <p className="product-reason">{p.reason}</p>}
            <div className="p-meta">
              {p.reviewCount > 0
                ? <span className="p-rating"><Stars value={p.rating} /> {p.rating.toFixed(1)} · {p.reviewCount} review từ người đã mua</span>
                : <span className="muted">Chưa có review — review chỉ hiện từ khách đã nhận hàng và qua duyệt.</span>}
              {p.soldCount != null && <span className="muted">Đã bán {p.soldCount}</span>}
            </div>

            <Price value={price} compareAt={variant?.compareAtPrice ?? p.compareAtPrice} large />
            {p.isFlashSale && <p className="flash-note-inline"><Icon d={I.zap} size={15} /> Đang flash sale — voucher không áp chồng lên món này.</p>}

            {p.variants.length > 0 && (
              <div className="variant-block">
                <span className="field-label">Phiên bản{variant ? `: ${variant.name}` : ''}</span>
                <div className="variant-row" role="group" aria-label="Chọn phiên bản">
                  {p.variants.map((v) => (
                    <button key={String(v.id)} className={`chip-btn ${String(v.id) === variantId ? 'on' : ''}`} disabled={v.stock <= 0}
                      aria-pressed={String(v.id) === variantId} onClick={() => { setVariantId(String(v.id)); setQty(1); }}>
                      {v.name}{v.stock <= 0 ? ' · hết hàng' : ''}
                    </button>
                  ))}
                </div>
              </div>
            )}

            <ul className="buy-facts">
              <li><Icon d={I.package} size={18} /><span><strong>{stockText(stock)}</strong> — {deliveryText(p)}</span></li>
              <li><Icon d={I.shield} size={18} /><span>{p.warrantyMonths ? `Bảo hành ${p.warrantyMonths} tháng` : 'Bảo hành theo hãng'} · {p.authenticity || 'Nguồn hàng ghi rõ trên hóa đơn'} · Đổi trả 7 ngày nếu lỗi nhà sản xuất</span></li>
              <li><Icon d={I.truck} size={18} /><span>Phí giao hiện ngay trong giỏ trước khi thanh toán, không phí ẩn.</span></li>
            </ul>

            <div className="buy-row">
              <QtyStepper value={qty} onChange={setQty} max={Math.max(1, stock)} />
              <button className="btn btn-lime btn-lg grow" disabled={busy || stock <= 0} onClick={() => add(false)}>
                {stock <= 0 ? 'Hết hàng' : busy ? 'Đang thêm…' : 'Thêm vào giỏ'}
              </button>
              <button className="btn btn-dark btn-lg" disabled={busy || stock <= 0} onClick={() => add(true)}>Mua ngay</button>
            </div>
            <div className="row-gap">
              <button className={`btn btn-ghost ${inCompare(p.id) ? 'on' : ''}`} aria-pressed={inCompare(p.id)} onClick={() => toggleCompare(p)}>
                <Icon d={I.compare} size={17} /> {inCompare(p.id) ? 'Đang so sánh' : 'Thêm vào so sánh'}
              </button>
              <button className="btn btn-ghost" onClick={() => toggleWishlist(p).catch((e) => toast(e.message, 'err'))}>
                <Icon d={I.heart} size={17} /> {wishlistIds.has(String(p.id)) ? 'Đã lưu mua sau' : 'Lưu mua sau'}
              </button>
            </div>
          </div>
        </div>

        {(p.suitableFor.length > 0 || p.notSuitableFor.length > 0) && (
          <section className="fit-grid" aria-label="Sản phẩm hợp với ai">
            <div className="fit-card good">
              <h2>Hợp với bạn nếu</h2>
              <ul className="tick-list">{p.suitableFor.map((s) => <li key={s}><Icon d={I.check} size={16} />{s}</li>)}</ul>
            </div>
            <div className="fit-card bad">
              <h2>Cân nhắc lại nếu</h2>
              <ul className="tick-list cross">{p.notSuitableFor.map((s) => <li key={s}><Icon d={I.x} size={16} />{s}</li>)}</ul>
            </div>
          </section>
        )}

        {p.description && <section className="detail-section"><h2>Về sản phẩm này</h2><p className="prose">{p.description}</p></section>}

        {p.specs.length > 0 && (
          <section className="detail-section">
            <h2>Thông số — và nó nghĩa là gì</h2>
            <div className="spec-table">
              {p.specs.map((s) => (
                <div className="spec-row" key={s.key}>
                  <span className="spec-label">{s.label}</span>
                  <span className="spec-value">{s.value}{s.explanation && <small>{s.explanation}</small>}</span>
                </div>
              ))}
            </div>
          </section>
        )}

        {p.inBox.length > 0 && (
          <section className="detail-section">
            <h2>Trong hộp có gì</h2>
            <ul className="tick-list cols">{p.inBox.map((s) => <li key={s}><Icon d={I.check} size={16} />{s}</li>)}</ul>
          </section>
        )}

        <section className="detail-section" aria-label="Đánh giá của khách đã mua">
          <h2>Đánh giá từ người đã mua</h2>
          {reviewsQ.isLoading ? <p className="muted">Đang tải review…</p> : reviews.length ? (
            <>
              <div className="review-summary">
                <div className="review-avg"><strong>{p.rating.toFixed(1)}</strong><Stars value={p.rating} /><span>{reviews.length} review đã duyệt</span></div>
                <div className="review-dist">
                  {dist.map((d) => (
                    <div key={d.s} className="dist-row"><span>{d.s}★</span>
                      <span className="quota-bar"><span style={{ width: `${reviews.length ? (d.n / reviews.length) * 100 : 0}%` }} /></span>
                      <span>{d.n}</span>
                    </div>
                  ))}
                </div>
              </div>
              <div className="review-list">
                {reviews.map((r) => (
                  <article key={String(r.id)} className="review-card">
                    <div className="row-between"><strong>{r.author}</strong><span className="muted">{fmtDate(r.createdAt)}</span></div>
                    <Stars value={r.rating} />
                    {r.title && <h3>{r.title}</h3>}
                    <p>{r.content}</p>
                    <span className="verified"><Icon d={I.check} size={14} /> Đã mua tại GearForge</span>
                  </article>
                ))}
              </div>
            </>
          ) : (
            <EmptyState title="Chưa có review nào" hint="GearForge không dùng review mẫu. Khi khách nhận hàng và viết đánh giá, review qua duyệt sẽ hiện tại đây. Bạn vẫn có bảo hành, đổi trả 7 ngày và nguồn hàng ghi rõ để yên tâm." />
          )}
        </section>
      </div>

      <div className="mobile-buy-bar">
        <div><Price value={price} compareAt={variant?.compareAtPrice ?? p.compareAtPrice} /><small>{stockText(stock)}</small></div>
        <button className="btn btn-lime btn-lg" disabled={busy || stock <= 0} onClick={() => add(false)}>
          {stock <= 0 ? 'Hết hàng' : 'Thêm vào giỏ'}
        </button>
      </div>
    </div>
  );
}
