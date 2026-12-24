import { useEffect, useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api } from '../shared/api';
import { fmtVND, normVoucher, unwrapList, unwrapObj } from '../shared/lib';
import { EmptyState, ErrorState, I, Icon, QtyStepper, SkeletonGrid } from '../shared/ui';
import { useStore } from '../app/store';
import type { Voucher } from '../shared/types';

export function useVoucher(cartSubtotal: number, itemCount: number) {
  const [code, setCode] = useState(() => sessionStorage.getItem('gf_voucher') || '');
  const [manual, setManual] = useState('');
  const [message, setMessage] = useState('');
  const [discount, setDiscount] = useState(0);
  const [checking, setChecking] = useState(false);

  const availableQ = useQuery({
    queryKey: ['vouchers-available', cartSubtotal], enabled: itemCount > 0, retry: false,
    queryFn: async () => unwrapList(await api('/vouchers/available')).map(normVoucher),
  });
  const available: Voucher[] = availableQ.data ?? [];

  const validate = async (voucherCode: string, silent = false): Promise<boolean> => {
    if (!voucherCode) return false;
    setChecking(true);
    try {
      const data = unwrapObj(await api('/vouchers/validate', { body: { code: voucherCode } }));
      const ok = data.valid !== false && data.applicable !== false && data.eligible !== false;
      const amount = Number(data.discount_amount ?? data.discount ?? data.amount ?? 0);
      if (ok) {
        setCode(voucherCode); sessionStorage.setItem('gf_voucher', voucherCode);
        setDiscount(amount);
        setMessage(data.message ? String(data.message) : `Đã áp mã ${voucherCode}${amount ? ` — giảm ${fmtVND(amount)}` : ''}.`);
        return true;
      }
      if (!silent) setMessage(String(data.reason || data.message || `Mã ${voucherCode} không áp dụng được cho giỏ này.`));
      return false;
    } catch (e: any) {
      if (!silent) setMessage(e.message || `Mã ${voucherCode} không áp dụng được.`);
      return false;
    } finally { setChecking(false); }
  };

  // Auto-apply the best eligible voucher once, unless the shopper picked one.
  useEffect(() => {
    if (!available.length || code) return;
    const eligible = available.filter((v) => v.applicable !== false);
    const best = [...eligible].sort((a, b) => (b.discountAmount ?? 0) - (a.discountAmount ?? 0))[0];
    if (best?.code) validate(best.code, true);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [availableQ.data]);

  const remove = () => { setCode(''); setDiscount(0); setMessage(''); sessionStorage.removeItem('gf_voucher'); };
  return { code, discount, message, checking, manual, setManual, available, validate, remove };
}

export function VoucherBox({ v }: { v: ReturnType<typeof useVoucher> }) {
  return (
    <div className="voucher-box">
      <span className="field-label">Voucher</span>
      {v.code ? (
        <div className="voucher-applied">
          <span><strong>{v.code}</strong>{v.discount > 0 ? ` · giảm ${fmtVND(v.discount)}` : ''}</span>
          <button className="link-btn" onClick={v.remove}>Bỏ mã</button>
        </div>
      ) : null}
      <form className="voucher-form" onSubmit={(e) => { e.preventDefault(); if (v.manual.trim()) v.validate(v.manual.trim().toUpperCase()); }}>
        <input value={v.manual} onChange={(e) => setManualSafe(v, e.target.value)} placeholder="Nhập mã giảm giá" aria-label="Mã giảm giá" />
        <button className="btn btn-dark" disabled={v.checking || !v.manual.trim()}>{v.checking ? 'Đang kiểm tra…' : 'Áp dụng'}</button>
      </form>
      {v.message && <p className="voucher-msg" aria-live="polite">{v.message}</p>}
      {v.available.length > 0 && (
        <ul className="voucher-list">
          {v.available.slice(0, 4).map((vc) => (
            <li key={vc.code}>
              <button className="voucher-chip" disabled={vc.applicable === false} onClick={() => v.validate(vc.code)}>
                <strong>{vc.code}</strong>
                <span>{vc.description || (vc.discountPercent ? `Giảm ${vc.discountPercent}%` : vc.discountAmount ? `Giảm ${fmtVND(vc.discountAmount)}` : '')}
                  {vc.minOrder ? ` · đơn từ ${fmtVND(vc.minOrder)}` : ''}</span>
              </button>
              {vc.applicable === false && vc.reason && <small className="voucher-reason">{vc.reason}</small>}
            </li>
          ))}
        </ul>
      )}
      <p className="muted small">Hệ thống tự áp mã tốt nhất bạn đủ điều kiện. Voucher không giảm trên món đang flash sale.</p>
    </div>
  );
}
function setManualSafe(v: ReturnType<typeof useVoucher>, val: string) { v.setManual(val); }

export default function CartPage() {
  const { cart, cartLoading, cartError, refetchCart, updateCartItem, removeCartItem, toggleWishlist, toast } = useStore();
  const [busyId, setBusyId] = useState('');
  const voucher = useVoucher(cart.subtotal, cart.items.length);
  const shipping = cart.shippingFee ?? (cart.subtotal >= 500000 || cart.subtotal === 0 ? 0 : 30000);
  const discount = cart.discount ?? voucher.discount;
  const total = cart.total ?? Math.max(0, cart.subtotal + shipping - discount);
  const freeShipGap = useMemo(() => Math.max(0, 500000 - cart.subtotal), [cart.subtotal]);

  if (cartLoading) return <div className="page-light"><div className="wrap"><h1>Giỏ hàng</h1><SkeletonGrid n={2} /></div></div>;
  if (cartError) return <div className="page-light"><div className="wrap"><h1>Giỏ hàng</h1><ErrorState onRetry={refetchCart} /></div></div>;

  return (
    <div className="page-light"><div className="wrap">
      <h1>Giỏ hàng</h1>
      {cart.items.length === 0 ? (
        <EmptyState title="Giỏ đang trống" hint="Chưa biết chọn gì? Build setup theo ngân sách trong 3 bước ngắn."
          action={<div className="row-gap center"><Link className="btn btn-lime" to="/setup">Build setup</Link><Link className="btn btn-dark" to="/catalog">Xem sản phẩm</Link></div>} />
      ) : (
        <div className="cart-layout">
          <section aria-label="Sản phẩm trong giỏ">
            {freeShipGap > 0
              ? <p className="ship-hint">Mua thêm {fmtVND(freeShipGap)} để được miễn phí giao hàng.</p>
              : <p className="ship-hint ok"><Icon d={I.check} size={15} /> Đơn của bạn được miễn phí giao hàng.</p>}
            <ul className="cart-list">
              {cart.items.map((item) => (
                <li key={String(item.variantId)} className="cart-item">
                  {item.imageUrl ? <img src={item.imageUrl} alt={item.name} /> : <span className="cart-noimg" />}
                  <div className="cart-item-main">
                    {item.slug ? <Link className="p-name" to={`/product/${item.slug}`}>{item.name}</Link> : <span className="p-name">{item.name}</span>}
                    {item.variantName && <small className="muted">{item.variantName}</small>}
                    {item.isFlashSale && <span className="badge badge-flash">Flash sale</span>}
                    <span className="cart-unit">{fmtVND(item.price)}</span>
                    <div className="row-gap">
                      <button className="link-btn" disabled={busyId === String(item.variantId)} onClick={async () => {
                        setBusyId(String(item.variantId));
                        try {
                          if (item.productId) await toggleWishlist({ id: item.productId } as any);
                          await removeCartItem(item.variantId);
                          toast('Đã chuyển sang danh sách mua sau.');
                        } catch (e: any) { toast(e.message, 'err'); } finally { setBusyId(''); }
                      }}>Lưu mua sau</button>
                      <button className="link-btn danger" disabled={busyId === String(item.variantId)} aria-label={`Xóa ${item.name} khỏi giỏ`}
                        onClick={async () => { setBusyId(String(item.variantId)); try { await removeCartItem(item.variantId); } catch (e: any) { toast(e.message, 'err'); } finally { setBusyId(''); } }}>
                        <Icon d={I.trash} size={15} /> Xóa
                      </button>
                    </div>
                  </div>
                  <div className="cart-item-side">
                    <QtyStepper value={item.quantity} max={item.stock} onChange={async (n) => {
                      try { await updateCartItem(item.variantId, n); } catch (e: any) { toast(e.message, 'err'); refetchCart(); }
                    }} />
                    <strong>{fmtVND(item.price * item.quantity)}</strong>
                  </div>
                </li>
              ))}
            </ul>
            <Link to="/catalog" className="link-arrow">Tiếp tục mua sắm <Icon d={I.arrowR} size={15} /></Link>
          </section>

          <aside className="summary-card" aria-label="Tóm tắt đơn hàng">
            <h2>Tóm tắt</h2>
            <VoucherBox v={voucher} />
            <dl className="summary-rows">
              <div><dt>Tạm tính</dt><dd>{fmtVND(cart.subtotal)}</dd></div>
              <div><dt>Phí giao hàng</dt><dd>{shipping === 0 ? 'Miễn phí' : fmtVND(shipping)}</dd></div>
              {discount > 0 && <div className="discount"><dt>Giảm voucher</dt><dd>−{fmtVND(discount)}</dd></div>}
              <div className="total"><dt>Tổng cộng</dt><dd>{fmtVND(total)}</dd></div>
            </dl>
            <p className="muted small">Giá cuối do máy chủ tính lại khi đặt hàng; nếu giá/tồn kho thay đổi bạn sẽ được báo trước khi xác nhận.</p>
            <Link to="/checkout" className="btn btn-lime btn-block btn-lg">Đặt hàng</Link>
            <p className="muted small center">Không cần đăng ký · Thanh toán giả lập, không thu tiền thật</p>
          </aside>
        </div>
      )}
    </div></div>
  );
}
