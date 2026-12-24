import { useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { useQueryClient } from '@tanstack/react-query';
import { api } from '../shared/api';
import { fmtVND, normOrder, orderStatusLabel } from '../shared/lib';
import { EmptyState, I, Icon } from '../shared/ui';
import { useStore } from '../app/store';
import { VoucherBox, useVoucher } from './Cart';
import type { Order } from '../shared/types';

const PAYMENTS = [
  { value: 'cod', label: 'COD — trả khi nhận hàng', desc: 'Kiểm tra hàng rồi mới trả tiền mặt cho shipper.' },
  { value: 'vietqr', label: 'VietQR (giả lập)', desc: 'Mô phỏng quét mã QR ngân hàng. Không thu tiền thật.' },
  { value: 'wallet', label: 'Ví điện tử (giả lập)', desc: 'Mô phỏng thanh toán ví. Không thu tiền thật.' },
];

const newKey = () =>
  (crypto as any).randomUUID ? crypto.randomUUID() : `gf-${Date.now()}-${Math.random().toString(36).slice(2, 12)}`;

export default function CheckoutPage() {
  const { cart, user, toast } = useStore();
  const qc = useQueryClient();
  const voucher = useVoucher(cart.subtotal, cart.items.length);
  const [form, setForm] = useState({ name: user?.name || '', phone: user?.phone || '', email: user?.email || '', address: '', note: '' });
  const [payment, setPayment] = useState('cod');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [placing, setPlacing] = useState(false);
  const [placed, setPlaced] = useState<Order | null>(null);
  // One Idempotency-Key per checkout session: retries/double-clicks reuse it.
  const idemKey = useRef<string>(sessionStorage.getItem('gf_idem') || '');
  if (!idemKey.current) { idemKey.current = newKey(); sessionStorage.setItem('gf_idem', idemKey.current); }

  const shipping = cart.shippingFee ?? (cart.subtotal >= 500000 ? 0 : 30000);
  const discount = cart.discount ?? voucher.discount;
  const total = cart.total ?? Math.max(0, cart.subtotal + shipping - discount);

  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
    setForm((f) => ({ ...f, [k]: e.target.value }));

  const validate = () => {
    const err: Record<string, string> = {};
    if (form.name.trim().length < 2) err.name = 'Nhập họ tên người nhận.';
    if (!/^0\d{8,10}$/.test(form.phone.replace(/[\s.]/g, ''))) err.phone = 'Số điện thoại chưa đúng (bắt đầu bằng 0, 9–11 số).';
    if (form.email && !/^\S+@\S+\.\S+$/.test(form.email)) err.email = 'Email chưa đúng định dạng.';
    if (form.address.trim().length < 8) err.address = 'Nhập địa chỉ đầy đủ: số nhà, đường, phường/xã, quận/huyện, tỉnh/thành.';
    setErrors(err);
    return Object.keys(err).length === 0;
  };

  const place = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!validate() || placing) return;
    setPlacing(true);
    try {
      const data = await api('/checkout', {
        headers: { 'Idempotency-Key': idemKey.current },
        body: {
          customer_name: form.name.trim(), name: form.name.trim(),
          phone: form.phone.trim(), email: form.email.trim() || undefined,
          address: form.address.trim(), shipping_address: form.address.trim(),
          note: form.note.trim() || undefined,
          payment_method: payment,
          voucher_code: voucher.code || undefined,
        },
      });
      const order = normOrder(data);
      setPlaced(order);
      sessionStorage.removeItem('gf_idem');
      sessionStorage.removeItem('gf_voucher');
      idemKey.current = newKey();
      qc.invalidateQueries({ queryKey: ['cart'] });
      qc.invalidateQueries({ queryKey: ['orders'] });
    } catch (err: any) {
      toast(err.message || 'Đặt hàng chưa thành công. Kiểm tra lại giỏ rồi thử lại.', 'err');
    } finally { setPlacing(false); }
  };

  if (placed) {
    return (
      <div className="page-light"><div className="wrap narrow">
        <div className="success-card">
          <span className="success-icon"><Icon d={I.check} size={30} /></span>
          <h1>Đặt hàng thành công</h1>
          <p>Mã đơn của bạn là <strong className="order-code">{placed.code}</strong>. Lưu mã này cùng số điện thoại để tra cứu bất cứ lúc nào, không cần tài khoản.</p>
          <p className="muted">Thanh toán {placed.paymentMethod || payment} là giả lập — <strong>không có khoản tiền thật nào bị trừ</strong>.</p>
          <ol className="timeline">
            {(placed.timeline.length ? placed.timeline : [{ status: placed.status, label: orderStatusLabel(placed.status), note: undefined, raw: {} }]).map((t, i) => (
              <li key={i} className="done"><span className="tl-dot" /><div><strong>{t.label}</strong>{t.note && <p>{t.note}</p>}</div></li>
            ))}
            <li><span className="tl-dot" /><div><strong>Đóng gói → Giao hàng → Nhận hàng</strong><p>GearForge sẽ cập nhật từng bước tại trang tra cứu.</p></div></li>
          </ol>
          <dl className="summary-rows">
            <div><dt>Tổng đơn</dt><dd>{fmtVND(placed.total || total)}</dd></div>
            <div><dt>Trạng thái</dt><dd>{orderStatusLabel(placed.status)}</dd></div>
          </dl>
          <div className="row-gap center">
            <Link className="btn btn-lime btn-lg" to={`/orders/${encodeURIComponent(placed.code)}?phone=${encodeURIComponent(form.phone)}`}>Theo dõi đơn này</Link>
            <Link className="btn btn-dark btn-lg" to="/catalog">Tiếp tục mua sắm</Link>
          </div>
        </div>
      </div></div>
    );
  }

  if (cart.items.length === 0) {
    return <div className="page-light"><div className="wrap"><h1>Đặt hàng</h1>
      <EmptyState title="Giỏ đang trống" hint="Thêm sản phẩm vào giỏ trước khi đặt hàng."
        action={<Link className="btn btn-lime" to="/catalog">Xem sản phẩm</Link>} /></div></div>;
  }

  return (
    <div className="page-light"><div className="wrap">
      <h1>Đặt hàng</h1>
      <p className="muted">Một trang duy nhất, không bắt đăng ký. Kiểm tra lại giỏ ở cột bên phải trước khi xác nhận.</p>
      <form className="checkout-layout" onSubmit={place} noValidate>
        <section className="checkout-form" aria-label="Thông tin nhận hàng">
          <h2>Thông tin nhận hàng</h2>
          <div className="form-grid">
            <label className="field">Họ tên người nhận *
              <input value={form.name} onChange={set('name')} autoComplete="name" aria-invalid={Boolean(errors.name)} />
              {errors.name && <span className="field-error">{errors.name}</span>}
            </label>
            <label className="field">Số điện thoại *
              <input value={form.phone} onChange={set('phone')} inputMode="tel" autoComplete="tel" placeholder="09xxxxxxxx" aria-invalid={Boolean(errors.phone)} />
              {errors.phone && <span className="field-error">{errors.phone}</span>}
            </label>
            <label className="field span2">Email (để nhận xác nhận đơn)
              <input value={form.email} onChange={set('email')} inputMode="email" autoComplete="email" aria-invalid={Boolean(errors.email)} />
              {errors.email && <span className="field-error">{errors.email}</span>}
            </label>
            <label className="field span2">Địa chỉ nhận hàng *
              <input value={form.address} onChange={set('address')} autoComplete="street-address" placeholder="Số nhà, đường, phường/xã, quận/huyện, tỉnh/thành" aria-invalid={Boolean(errors.address)} />
              {errors.address && <span className="field-error">{errors.address}</span>}
            </label>
            <label className="field span2">Ghi chú cho shop
              <textarea value={form.note} onChange={set('note')} rows={2} placeholder="Ví dụ: giao giờ hành chính, gọi trước khi giao…" />
            </label>
          </div>

          <h2>Phương thức thanh toán</h2>
          <p className="sim-note"><Icon d={I.shield} size={16} /> Đây là bản demo: mọi phương thức đều <strong>giả lập, không thu tiền thật</strong>.</p>
          <div className="payment-list" role="radiogroup" aria-label="Phương thức thanh toán">
            {PAYMENTS.map((p) => (
              <label key={p.value} className={`payment-opt ${payment === p.value ? 'on' : ''}`}>
                <input type="radio" name="payment" value={p.value} checked={payment === p.value} onChange={() => setPayment(p.value)} />
                <span><strong>{p.label}</strong><small>{p.desc}</small></span>
              </label>
            ))}
          </div>
        </section>

        <aside className="summary-card" aria-label="Đơn hàng của bạn">
          <h2>Đơn hàng ({cart.items.length} món)</h2>
          <ul className="checkout-items">
            {cart.items.map((i) => (
              <li key={String(i.variantId)}>
                {i.imageUrl && <img src={i.imageUrl} alt="" />}
                <span className="grow">{i.name}{i.variantName ? <small>{i.variantName}</small> : null}<small>Số lượng {i.quantity}</small></span>
                <strong>{fmtVND(i.price * i.quantity)}</strong>
              </li>
            ))}
          </ul>
          <Link to="/cart" className="link-btn">Sửa giỏ hàng</Link>
          <VoucherBox v={voucher} />
          <dl className="summary-rows">
            <div><dt>Tạm tính</dt><dd>{fmtVND(cart.subtotal)}</dd></div>
            <div><dt>Phí giao hàng</dt><dd>{shipping === 0 ? 'Miễn phí' : fmtVND(shipping)}</dd></div>
            {discount > 0 && <div className="discount"><dt>Giảm voucher</dt><dd>−{fmtVND(discount)}</dd></div>}
            <div className="total"><dt>Tổng cộng</dt><dd>{fmtVND(total)}</dd></div>
          </dl>
          <button type="submit" className="btn btn-lime btn-block btn-lg" disabled={placing}>
            {placing ? 'Đang đặt hàng…' : `Xác nhận đặt hàng · ${fmtVND(total)}`}
          </button>
          <p className="muted small center">Bấm đặt hàng là bạn đồng ý chính sách bảo hành/đổi trả ở chân trang. Thanh toán giả lập, không thu tiền thật.</p>
        </aside>
      </form>
    </div></div>
  );
}
