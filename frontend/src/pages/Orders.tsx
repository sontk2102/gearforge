import { useState } from 'react';
import { Link, useParams, useSearchParams } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '../shared/api';
import { fmtDate, fmtVND, normOrder, orderStatusLabel, unwrapList } from '../shared/lib';
import { EmptyState, ErrorState, I, Icon, Modal, Stars } from '../shared/ui';
import { useStore } from '../app/store';
import type { Order } from '../shared/types';

const STEPS = ['pending', 'packing', 'shipping', 'delivered'];

export function OrderTimeline({ order }: { order: Order }) {
  if (order.timeline.length) {
    return (
      <ol className="timeline">
        {order.timeline.map((t, i) => (
          <li key={i} className="done"><span className="tl-dot" />
            <div><strong>{t.label}</strong>{t.createdAt && <small>{fmtDate(t.createdAt)}</small>}{t.note && <p>{t.note}</p>}</div>
          </li>
        ))}
      </ol>
    );
  }
  const idx = STEPS.indexOf(order.status);
  return (
    <ol className="timeline">
      {STEPS.map((s, i) => (
        <li key={s} className={order.status === 'cancelled' ? '' : i <= Math.max(idx, 0) ? 'done' : ''}>
          <span className="tl-dot" /><div><strong>{orderStatusLabel(s)}</strong></div>
        </li>
      ))}
      {order.status === 'cancelled' && <li className="done cancelled"><span className="tl-dot" /><div><strong>Đã hủy</strong></div></li>}
    </ol>
  );
}

function ReviewForm({ order, item, onClose }: { order: Order; item: Order['items'][number]; onClose: () => void }) {
  const { toast } = useStore();
  const [rating, setRating] = useState(5);
  const [title, setTitle] = useState('');
  const [content, setContent] = useState('');
  const submit = useMutation({
    mutationFn: () => api('/reviews', {
      body: { product_id: item.productId, order_code: order.code, rating, title: title.trim() || undefined, content: content.trim() },
    }),
    onSuccess: () => { toast('Đã gửi review. Review sẽ hiện sau khi được duyệt.'); onClose(); },
    onError: (e: any) => toast(e.message, 'err'),
  });
  return (
    <form onSubmit={(e) => { e.preventDefault(); if (content.trim().length >= 5) submit.mutate(); }}>
      <p>Đánh giá <strong>{item.name}</strong> từ đơn {order.code}. Chỉ khách đã nhận hàng mới viết được.</p>
      <div className="rating-pick" role="radiogroup" aria-label="Số sao">
        {[1, 2, 3, 4, 5].map((s) => (
          <button type="button" key={s} role="radio" aria-checked={rating === s} aria-label={`${s} sao`}
            className={s <= rating ? 'on' : ''} onClick={() => setRating(s)}>
            <svg width="30" height="30" viewBox="0 0 24 24" fill={s <= rating ? 'currentColor' : 'none'} stroke="currentColor" strokeWidth="1.6"><path d={I.star} /></svg>
          </button>
        ))}
      </div>
      <label className="field">Tiêu đề<input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Ví dụ: Cầm rất vừa tay" /></label>
      <label className="field">Nhận xét *
        <textarea value={content} onChange={(e) => setContent(e.target.value)} rows={4} required minLength={5}
          placeholder="Điều bạn thích, điều chưa hài lòng, bạn dùng cho game/công việc gì…" />
      </label>
      <button className="btn btn-lime btn-block btn-lg" disabled={submit.isPending || content.trim().length < 5}>
        {submit.isPending ? 'Đang gửi…' : 'Gửi review'}
      </button>
    </form>
  );
}

export function OrderDetail({ order, refetch }: { order: Order; refetch: () => void }) {
  const { toast } = useStore();
  const qc = useQueryClient();
  const [reviewItem, setReviewItem] = useState<Order['items'][number] | null>(null);
  const [confirmCancel, setConfirmCancel] = useState(false);
  const cancel = useMutation({
    mutationFn: () => api(`/orders/${encodeURIComponent(order.code)}/cancel`, { method: 'POST', body: {} }),
    onSuccess: () => { toast('Đã hủy đơn. Hàng và voucher (nếu có) đã được hoàn lại.'); setConfirmCancel(false); refetch(); qc.invalidateQueries({ queryKey: ['orders'] }); },
    onError: (e: any) => toast(e.message, 'err'),
  });
  return (
    <article className="order-card">
      <div className="row-between wrap-gap">
        <div>
          <h2>Đơn {order.code}</h2>
          <p className="muted">{order.createdAt ? `Đặt lúc ${fmtDate(order.createdAt)} · ` : ''}{order.paymentMethod ? `Thanh toán: ${order.paymentMethod} (giả lập)` : ''}</p>
        </div>
        <span className={`status-pill st-${order.status}`}>{orderStatusLabel(order.status)}</span>
      </div>
      <div className="order-grid">
        <div>
          <ul className="checkout-items">
            {order.items.map((i, idx) => (
              <li key={idx}>
                {i.imageUrl && <img src={i.imageUrl} alt="" />}
                <span className="grow">
                  {i.slug ? <Link to={`/product/${i.slug}`}>{i.name}</Link> : i.name}
                  {i.variantName && <small>{i.variantName}</small>}
                  <small>Số lượng {i.quantity}</small>
                  {order.status === 'delivered' && (
                    <button className="link-btn" onClick={() => setReviewItem(i)}><Stars value={5} size={12} /> Viết review</button>
                  )}
                </span>
                <strong>{fmtVND(i.price * i.quantity)}</strong>
              </li>
            ))}
          </ul>
          {(order.customerName || order.address) && (
            <p className="muted">Giao tới: {[order.customerName, order.phone, order.address].filter(Boolean).join(' · ')}</p>
          )}
          <dl className="summary-rows">
            {order.subtotal != null && <div><dt>Tạm tính</dt><dd>{fmtVND(order.subtotal)}</dd></div>}
            {order.shippingFee != null && <div><dt>Phí giao</dt><dd>{order.shippingFee === 0 ? 'Miễn phí' : fmtVND(order.shippingFee)}</dd></div>}
            {order.discount ? <div className="discount"><dt>Giảm giá{order.voucherCode ? ` (${order.voucherCode})` : ''}</dt><dd>−{fmtVND(order.discount)}</dd></div> : null}
            <div className="total"><dt>Tổng cộng</dt><dd>{fmtVND(order.total)}</dd></div>
          </dl>
          {order.canCancel && order.status !== 'cancelled' && (
            confirmCancel ? (
              <div className="row-gap">
                <span>Chắc chắn hủy đơn này?</span>
                <button className="btn btn-danger" disabled={cancel.isPending} onClick={() => cancel.mutate()}>{cancel.isPending ? 'Đang hủy…' : 'Hủy đơn'}</button>
                <button className="btn btn-ghost" onClick={() => setConfirmCancel(false)}>Giữ đơn</button>
              </div>
            ) : <button className="btn btn-ghost danger-text" onClick={() => setConfirmCancel(true)}>Hủy đơn</button>
          )}
        </div>
        <div>
          <h3>Tiến trình đơn</h3>
          <OrderTimeline order={order} />
        </div>
      </div>
      <Modal open={Boolean(reviewItem)} onClose={() => setReviewItem(null)} title="Viết review">
        {reviewItem && <ReviewForm order={order} item={reviewItem} onClose={() => setReviewItem(null)} />}
      </Modal>
    </article>
  );
}

export default function OrdersPage() {
  const { code: codeParam } = useParams();
  const [searchParams] = useSearchParams();
  const { user } = useStore();
  const [code, setCode] = useState(codeParam || '');
  const [phone, setPhone] = useState(searchParams.get('phone') || '');
  const [lookup, setLookup] = useState<{ code: string; phone: string } | null>(
    codeParam && searchParams.get('phone') ? { code: codeParam, phone: searchParams.get('phone')! } : null,
  );

  const lookupQ = useQuery({
    queryKey: ['order-lookup', lookup], enabled: Boolean(lookup), retry: false,
    queryFn: async () => normOrder(await api('/orders/lookup', { body: { code: lookup!.code, phone: lookup!.phone } })),
  });
  const mineQ = useQuery({
    queryKey: ['orders'], enabled: Boolean(user), retry: false,
    queryFn: async () => unwrapList(await api('/orders')).map(normOrder),
  });
  const directQ = useQuery({
    queryKey: ['order', codeParam], enabled: Boolean(user && codeParam && !lookup), retry: false,
    queryFn: async () => normOrder(await api(`/orders/${encodeURIComponent(codeParam!)}`)),
  });

  return (
    <div className="page-light"><div className="wrap">
      <h1>Đơn hàng</h1>

      <section className="lookup-card" aria-label="Tra cứu đơn bằng mã và số điện thoại">
        <h2>Tra cứu nhanh — không cần đăng nhập</h2>
        <form className="lookup-form" onSubmit={(e) => { e.preventDefault(); setLookup({ code: code.trim(), phone: phone.trim() }); }}>
          <label className="field">Mã đơn<input value={code} onChange={(e) => setCode(e.target.value)} placeholder="Ví dụ: GF-2026-0001" required /></label>
          <label className="field">Số điện thoại đặt hàng<input value={phone} onChange={(e) => setPhone(e.target.value)} inputMode="tel" placeholder="09xxxxxxxx" required /></label>
          <button className="btn btn-lime btn-lg" disabled={!code.trim() || !phone.trim()}>Tra cứu</button>
        </form>
        {lookupQ.isLoading && <p className="muted">Đang tra cứu…</p>}
        {lookupQ.isError && <p className="field-error" role="alert">{(lookupQ.error as Error).message || 'Không tìm thấy đơn khớp mã và số điện thoại này.'}</p>}
      </section>

      {lookupQ.data && <OrderDetail order={lookupQ.data} refetch={() => lookupQ.refetch()} />}
      {!lookupQ.data && directQ.data && <OrderDetail order={directQ.data} refetch={() => directQ.refetch()} />}

      {user ? (
        <section aria-label="Đơn của tôi">
          <h2>Đơn của tôi</h2>
          {mineQ.isLoading ? <p className="muted">Đang tải đơn…</p> : mineQ.isError ? (
            <ErrorState message={(mineQ.error as Error).message} onRetry={() => mineQ.refetch()} />
          ) : mineQ.data?.length ? (
            <div className="order-list">
              {mineQ.data.map((o) => (
                <Link key={o.code} to={`/orders/${encodeURIComponent(o.code)}`} className="order-row">
                  <span><strong>{o.code}</strong><small>{o.createdAt ? fmtDate(o.createdAt) : ''} · {o.items.length} món</small></span>
                  <span className={`status-pill st-${o.status}`}>{orderStatusLabel(o.status)}</span>
                  <strong>{fmtVND(o.total)}</strong>
                  <Icon d={I.arrowR} size={17} />
                </Link>
              ))}
            </div>
          ) : (
            <EmptyState title="Bạn chưa có đơn nào" hint="Đơn đặt khi đăng nhập sẽ hiện tại đây để theo dõi và viết review."
              action={<Link className="btn btn-lime" to="/catalog">Mua sắm ngay</Link>} />
          )}
        </section>
      ) : (
        <p className="muted"><Link to="/login">Đăng nhập</Link> để xem tất cả đơn của bạn, hoặc tra cứu bằng mã đơn + số điện thoại ở trên.</p>
      )}
    </div></div>
  );
}
