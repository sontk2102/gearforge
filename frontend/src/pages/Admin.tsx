import { useMemo, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api, apiBlob, qs } from '../shared/api';
import { fmtDate, fmtVND, normOrder, normProduct, normReview, normUser, normVoucher, orderStatusLabel, unwrapList, unwrapObj } from '../shared/lib';
import { EmptyState, ErrorState, I, Icon } from '../shared/ui';
import { isAdminUser, useStore } from '../app/store';

const TABS = [
  { key: 'dashboard', label: 'Bàn điều phối', roles: ['super_admin', 'admin', 'staff', 'catalog', 'order_ops', 'warehouse', 'marketing', 'auditor'] },
  { key: 'products', label: 'Sản phẩm', roles: ['super_admin', 'admin', 'staff', 'catalog', 'warehouse', 'auditor'] },
  { key: 'orders', label: 'Đơn hàng', roles: ['super_admin', 'admin', 'staff', 'order_ops', 'warehouse', 'auditor'] },
  { key: 'vouchers', label: 'Voucher', roles: ['super_admin', 'admin', 'staff', 'marketing', 'auditor'] },
  { key: 'flash', label: 'Flash sale', roles: ['super_admin', 'admin', 'staff', 'marketing', 'auditor'] },
  { key: 'reviews', label: 'Duyệt review', roles: ['super_admin', 'admin', 'staff', 'order_ops', 'catalog', 'auditor'] },
  { key: 'users', label: 'Người dùng', roles: ['super_admin', 'admin', 'auditor'] },
  { key: 'audit', label: 'Audit log', roles: ['super_admin', 'admin', 'auditor'] },
  { key: 'reports', label: 'Báo cáo', roles: ['super_admin', 'admin', 'staff', 'order_ops', 'catalog', 'auditor'] },
];
const ALL_ROLES = ['super_admin', 'catalog', 'order_ops', 'warehouse', 'marketing', 'auditor'];
const ORDER_STATUSES = ['pending', 'paid', 'packing', 'shipping', 'delivered', 'cancelled', 'returned'];

const pick = (o: any, keys: string[]) => { for (const k of keys) if (o?.[k] != null) return o[k]; return undefined; };

function Kpi({ label, value, to, urgent }: { label: string; value: any; to: string; urgent?: boolean }) {
  return (
    <Link to={to} className={`kpi ${urgent && Number(value) > 0 ? 'urgent' : ''}`}>
      <span>{label}</span>
      <strong>{value == null ? '—' : typeof value === 'number' && value >= 100000 ? fmtVND(value) : String(value)}</strong>
      <small>Xem danh sách <Icon d={I.arrowR} size={13} /></small>
    </Link>
  );
}

function Dashboard() {
  const q = useQuery({ queryKey: ['admin-dashboard'], queryFn: async () => unwrapObj(await api('/admin/dashboard')) });
  const searchQ = useQuery({ queryKey: ['admin-search-terms'], retry: false, queryFn: async () => unwrapList(await api('/admin/search-terms')) });
  if (q.isLoading) return <p className="muted">Đang tải bàn điều phối…</p>;
  if (q.isError) return <ErrorState message={(q.error as Error).message} onRetry={() => q.refetch()} />;
  const d = q.data ?? {};
  const topProducts = unwrapList({ items: d.top_products ?? d.best_sellers ?? d.top_selling ?? [] }).map(normProduct);
  const zeroSearch = unwrapList({ items: d.zero_result_searches ?? d.top_zero_searches ?? [] });
  const terms = (searchQ.data?.length ? searchQ.data : zeroSearch).slice(0, 8);
  return (
    <>
      <div className="kpi-grid">
        <Kpi label="Doanh thu hôm nay" value={pick(d, ['revenue_today', 'today_revenue'])} to="/admin?tab=reports" />
        <Kpi label="Doanh thu 7 ngày" value={pick(d, ['revenue_7d', 'revenue_7_days', 'week_revenue'])} to="/admin?tab=reports" />
        <Kpi label="Đơn chờ xác nhận" urgent value={pick(d, ['pending_orders', 'orders_pending'])} to="/admin?tab=orders&status=pending" />
        <Kpi label="Thanh toán giả lập thất bại" urgent value={pick(d, ['failed_payments', 'payment_failures'])} to="/admin?tab=orders&status=pending" />
        <Kpi label="Review chờ duyệt" urgent value={pick(d, ['pending_reviews', 'reviews_pending'])} to="/admin?tab=reviews&status=pending" />
        <Kpi label="Sắp hết hàng" urgent value={pick(d, ['low_stock', 'low_stock_count', 'low_stock_products'])} to="/admin?tab=products&low_stock=true" />
        <Kpi label="Flash sale đã bán / quota" value={(() => { const s = pick(d, ['flash_sold', 'flash_sale_sold']); const t = pick(d, ['flash_quota', 'flash_sale_quota']); return s != null ? `${s}${t != null ? `/${t}` : ''}` : undefined; })()} to="/admin?tab=flash" />
        <Kpi label="Voucher sắp hết lượt" value={pick(d, ['vouchers_ending', 'voucher_low_remaining'])} to="/admin?tab=vouchers" />
      </div>
      <div className="admin-cols">
        <section className="admin-card">
          <h3>Top bán chạy</h3>
          {topProducts.length ? (
            <ul className="simple-list">{topProducts.slice(0, 6).map((p) => (
              <li key={String(p.id)}><Link to={`/product/${p.slug}`}>{p.name}</Link><span>{p.soldCount != null ? `${p.soldCount} đơn` : fmtVND(p.price)}</span></li>
            ))}</ul>
          ) : <p className="muted">Chưa có dữ liệu bán hàng.</p>}
        </section>
        <section className="admin-card">
          <h3>Tìm kiếm 0 kết quả</h3>
          {terms.length ? (
            <ul className="simple-list">{terms.map((t: any, i: number) => (
              <li key={i}><span>{String(t.term ?? t.query ?? t.keyword ?? t)}</span><span>{t.count ?? t.searches ?? ''}</span></li>
            ))}</ul>
          ) : <p className="muted">Chưa ghi nhận truy vấn nào không có kết quả.</p>}
          <p className="muted small">Dùng danh sách này để bổ sung đồng nghĩa tìm kiếm hoặc nhập thêm hàng.</p>
        </section>
      </div>
    </>
  );
}

function ProductsAdmin({ readOnly, lowStockOnly }: { readOnly: boolean; lowStockOnly: boolean }) {
  const { toast, user } = useStore();
  const qc = useQueryClient();
  const [search, setSearch] = useState('');
  const [form, setForm] = useState({ name: '', slug: '', brand: '', category: 'mouse', price: '', stock: '', image_url: '', reason: '' });
  const [variantEdits, setVariantEdits] = useState<Record<string, { price: string; stock: string }>>({});
  const canEditPrice = !user?.roles.includes('warehouse') || user.roles.includes('super_admin');

  const q = useQuery({
    queryKey: ['admin-products', search],
    queryFn: async () => unwrapList(await api(`/admin/products${qs({ q: search || undefined, page_size: 50 })}`)).map(normProduct),
  });
  const products = (q.data ?? []).filter((p) => !lowStockOnly || p.stock <= 5);

  const invalidate = () => qc.invalidateQueries({ queryKey: ['admin-products'] });
  const create = useMutation({
    mutationFn: () => api('/admin/products', {
      body: {
        name: form.name, slug: form.slug || undefined, brand: form.brand, category: form.category, category_slug: form.category,
        image_url: form.image_url || undefined, reason: form.reason || undefined,
        variants: [{ name: 'Mặc định', price: Number(form.price) || 0, stock: Number(form.stock) || 0 }],
      },
    }),
    onSuccess: () => { toast('Đã tạo sản phẩm.'); setForm({ name: '', slug: '', brand: '', category: 'mouse', price: '', stock: '', image_url: '', reason: '' }); invalidate(); },
    onError: (e: any) => toast(e.message, 'err'),
  });
  const toggleActive = useMutation({
    mutationFn: (p: any) => api(`/admin/products/${p.id}`, { method: 'PATCH', body: { is_active: !(p.raw.is_active ?? p.raw.active ?? true), active: !(p.raw.is_active ?? p.raw.active ?? true) } }),
    onSuccess: () => { toast('Đã cập nhật trạng thái hiển thị.'); invalidate(); },
    onError: (e: any) => toast(e.message, 'err'),
  });
  const saveVariant = useMutation({
    mutationFn: ({ id, price, stock }: { id: any; price: string; stock: string }) =>
      api(`/admin/variants/${id}`, { method: 'PATCH', body: { ...(canEditPrice && price ? { price: Number(price) } : {}), ...(stock ? { stock: Number(stock), stock_on_hand: Number(stock) } : {}) } }),
    onSuccess: () => { toast('Đã lưu giá/tồn kho.'); invalidate(); },
    onError: (e: any) => toast(e.message, 'err'),
  });

  return (
    <>
      {!readOnly && (
        <form className="admin-card form-grid" onSubmit={(e) => { e.preventDefault(); create.mutate(); }}>
          <h3 className="span2">Tạo sản phẩm mới</h3>
          <label className="field">Tên *<input required value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></label>
          <label className="field">Slug<input value={form.slug} onChange={(e) => setForm({ ...form, slug: e.target.value })} placeholder="Tự sinh nếu để trống" /></label>
          <label className="field">Hãng<input value={form.brand} onChange={(e) => setForm({ ...form, brand: e.target.value })} /></label>
          <label className="field">Danh mục
            <select value={form.category} onChange={(e) => setForm({ ...form, category: e.target.value })}>
              {['mouse', 'keyboard', 'headset', 'monitor', 'chair', 'mousepad'].map((c) => <option key={c} value={c}>{c}</option>)}
            </select>
          </label>
          <label className="field">Giá (VNĐ)<input type="number" min={0} value={form.price} onChange={(e) => setForm({ ...form, price: e.target.value })} /></label>
          <label className="field">Tồn kho<input type="number" min={0} value={form.stock} onChange={(e) => setForm({ ...form, stock: e.target.value })} /></label>
          <label className="field">Ảnh (đường dẫn)<input value={form.image_url} onChange={(e) => setForm({ ...form, image_url: e.target.value })} placeholder="/images/mouse-1.jpg" /></label>
          <label className="field">Lý do chọn (1 dòng)<input value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} /></label>
          <button className="btn btn-lime span2" disabled={create.isPending}>{create.isPending ? 'Đang tạo…' : 'Tạo sản phẩm'}</button>
        </form>
      )}
      <div className="admin-toolbar">
        <input placeholder="Tìm sản phẩm…" aria-label="Tìm sản phẩm quản trị" value={search} onChange={(e) => setSearch(e.target.value)} />
        {lowStockOnly && <span className="badge badge-flash">Đang lọc sắp hết hàng (≤5)</span>}
        {!canEditPrice && <span className="muted small">Vai trò warehouse: chỉ sửa tồn kho, không sửa giá.</span>}
      </div>
      {q.isLoading ? <p className="muted">Đang tải…</p> : q.isError ? <ErrorState message={(q.error as Error).message} onRetry={() => q.refetch()} /> :
        products.length === 0 ? <EmptyState title="Không có sản phẩm khớp" /> : (
          <div className="table-scroll"><table className="admin-table">
            <thead><tr><th>Sản phẩm</th><th>Danh mục</th><th>Giá / Tồn kho theo phiên bản</th><th>Hiển thị</th></tr></thead>
            <tbody>
              {products.map((p) => (
                <tr key={String(p.id)}>
                  <td><div className="cell-product">{p.imageUrl && <img src={p.imageUrl} alt="" />}<span><strong>{p.name}</strong><small>{p.brand} · /{p.slug}</small></span></div></td>
                  <td>{p.categoryName}</td>
                  <td>
                    {(p.variants.length ? p.variants : [{ id: '', name: 'Mặc định', price: p.price, stock: p.stock, raw: {} }]).map((v) => {
                      const key = String(v.id);
                      const edit = variantEdits[key] ?? { price: '', stock: '' };
                      return (
                        <div key={key} className="variant-edit">
                          <span>{v.name}: {fmtVND(v.price)} · còn {v.stock}</span>
                          {!readOnly && v.id !== '' && (
                            <>
                              {canEditPrice && <input type="number" min={0} placeholder="Giá mới" aria-label={`Giá mới cho ${v.name}`} value={edit.price}
                                onChange={(e) => setVariantEdits({ ...variantEdits, [key]: { ...edit, price: e.target.value } })} />}
                              <input type="number" min={0} placeholder="Tồn kho" aria-label={`Tồn kho cho ${v.name}`} value={edit.stock}
                                onChange={(e) => setVariantEdits({ ...variantEdits, [key]: { ...edit, stock: e.target.value } })} />
                              <button className="btn btn-dark btn-sm" disabled={saveVariant.isPending || (!edit.price && !edit.stock)}
                                onClick={() => saveVariant.mutate({ id: v.id, price: edit.price, stock: edit.stock })}>Lưu</button>
                            </>
                          )}
                        </div>
                      );
                    })}
                  </td>
                  <td>{!readOnly && (
                    <button className="btn btn-ghost btn-sm" onClick={() => toggleActive.mutate(p)}>
                      {(p.raw.is_active ?? p.raw.active ?? true) ? 'Ẩn khỏi shop' : 'Hiện lại'}
                    </button>)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table></div>
        )}
    </>
  );
}

function OrdersAdmin({ readOnly, statusFilter }: { readOnly: boolean; statusFilter: string }) {
  const { toast } = useStore();
  const qc = useQueryClient();
  const [status, setStatus] = useState(statusFilter);
  const [edits, setEdits] = useState<Record<string, { status: string; reason: string }>>({});
  const q = useQuery({
    queryKey: ['admin-orders', status],
    queryFn: async () => unwrapList(await api(`/admin/orders${qs({ status: status || undefined, page_size: 50 })}`)).map(normOrder),
  });
  const change = useMutation({
    mutationFn: ({ code, status: s, reason }: { code: string; status: string; reason: string }) =>
      api(`/admin/orders/${encodeURIComponent(code)}/status`, { method: 'PATCH', body: { status: s, reason } }),
    onSuccess: () => { toast('Đã đổi trạng thái đơn.'); qc.invalidateQueries({ queryKey: ['admin-orders'] }); },
    onError: (e: any) => toast(e.message, 'err'),
  });
  return (
    <>
      <div className="admin-toolbar">
        <label>Lọc trạng thái
          <select value={status} onChange={(e) => setStatus(e.target.value)}>
            <option value="">Tất cả</option>
            {ORDER_STATUSES.map((s) => <option key={s} value={s}>{orderStatusLabel(s)}</option>)}
          </select>
        </label>
      </div>
      {q.isLoading ? <p className="muted">Đang tải…</p> : q.isError ? <ErrorState message={(q.error as Error).message} onRetry={() => q.refetch()} /> :
        !q.data?.length ? <EmptyState title="Không có đơn nào ở trạng thái này" /> : (
          <div className="table-scroll"><table className="admin-table">
            <thead><tr><th>Mã đơn</th><th>Khách</th><th>Tổng</th><th>Trạng thái</th><th>Đổi trạng thái kèm lý do</th></tr></thead>
            <tbody>
              {q.data.map((o) => {
                const edit = edits[o.code] ?? { status: o.status, reason: '' };
                return (
                  <tr key={o.code}>
                    <td><strong>{o.code}</strong><small className="block">{o.createdAt ? fmtDate(o.createdAt) : ''} · {o.items.length} món</small></td>
                    <td>{o.customerName || '—'}<small className="block">{o.phone}</small></td>
                    <td>{fmtVND(o.total)}</td>
                    <td><span className={`status-pill st-${o.status}`}>{orderStatusLabel(o.status)}</span></td>
                    <td>{!readOnly && (
                      <div className="variant-edit">
                        <select aria-label={`Trạng thái mới cho đơn ${o.code}`} value={edit.status}
                          onChange={(e) => setEdits({ ...edits, [o.code]: { ...edit, status: e.target.value } })}>
                          {ORDER_STATUSES.map((s) => <option key={s} value={s}>{orderStatusLabel(s)}</option>)}
                        </select>
                        <input placeholder="Lý do (bắt buộc khi hủy)" aria-label={`Lý do đổi trạng thái đơn ${o.code}`} value={edit.reason}
                          onChange={(e) => setEdits({ ...edits, [o.code]: { ...edit, reason: e.target.value } })} />
                        <button className="btn btn-dark btn-sm" disabled={change.isPending || edit.status === o.status}
                          onClick={() => change.mutate({ code: o.code, status: edit.status, reason: edit.reason })}>Cập nhật</button>
                      </div>)}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table></div>
        )}
    </>
  );
}

function VouchersAdmin({ readOnly }: { readOnly: boolean }) {
  const { toast } = useStore(); const qc = useQueryClient();
  const [form, setForm] = useState({ code: '', description: '', discount_percent: '', discount_amount: '', min_order: '', usage_limit: '' });
  const q = useQuery({ queryKey: ['admin-vouchers'], queryFn: async () => unwrapList(await api('/admin/vouchers')).map(normVoucher) });
  const create = useMutation({
    mutationFn: () => api('/admin/vouchers', {
      body: {
        code: form.code.toUpperCase(), description: form.description || undefined,
        discount_percent: form.discount_percent ? Number(form.discount_percent) : undefined,
        discount_amount: form.discount_amount ? Number(form.discount_amount) : undefined,
        min_order: form.min_order ? Number(form.min_order) : undefined,
        usage_limit: form.usage_limit ? Number(form.usage_limit) : undefined,
      },
    }),
    onSuccess: () => { toast('Đã tạo voucher.'); qc.invalidateQueries({ queryKey: ['admin-vouchers'] }); },
    onError: (e: any) => toast(e.message, 'err'),
  });
  const toggle = useMutation({
    mutationFn: (v: any) => api(`/admin/vouchers/${v.raw.id ?? v.code}`, { method: 'PATCH', body: { is_active: !(v.raw.is_active ?? v.raw.active ?? true) } }),
    onSuccess: () => { toast('Đã cập nhật voucher.'); qc.invalidateQueries({ queryKey: ['admin-vouchers'] }); },
    onError: (e: any) => toast(e.message, 'err'),
  });
  return (
    <>
      {!readOnly && (
        <form className="admin-card form-grid" onSubmit={(e) => { e.preventDefault(); create.mutate(); }}>
          <h3 className="span2">Tạo voucher</h3>
          <label className="field">Mã *<input required value={form.code} onChange={(e) => setForm({ ...form, code: e.target.value })} placeholder="GEAR10" /></label>
          <label className="field">Mô tả<input value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} /></label>
          <label className="field">Giảm %<input type="number" min={0} max={100} value={form.discount_percent} onChange={(e) => setForm({ ...form, discount_percent: e.target.value })} /></label>
          <label className="field">Hoặc giảm tiền (VNĐ)<input type="number" min={0} value={form.discount_amount} onChange={(e) => setForm({ ...form, discount_amount: e.target.value })} /></label>
          <label className="field">Đơn tối thiểu<input type="number" min={0} value={form.min_order} onChange={(e) => setForm({ ...form, min_order: e.target.value })} /></label>
          <label className="field">Giới hạn lượt<input type="number" min={0} value={form.usage_limit} onChange={(e) => setForm({ ...form, usage_limit: e.target.value })} /></label>
          <button className="btn btn-lime span2" disabled={create.isPending}>Tạo voucher</button>
        </form>
      )}
      {q.isLoading ? <p className="muted">Đang tải…</p> : q.isError ? <ErrorState message={(q.error as Error).message} onRetry={() => q.refetch()} /> :
        !q.data?.length ? <EmptyState title="Chưa có voucher nào" /> : (
          <div className="table-scroll"><table className="admin-table">
            <thead><tr><th>Mã</th><th>Ưu đãi</th><th>Điều kiện</th><th>Còn lượt</th><th /></tr></thead>
            <tbody>{q.data.map((v) => (
              <tr key={v.code}><td><strong>{v.code}</strong><small className="block">{v.description}</small></td>
                <td>{v.discountPercent ? `${v.discountPercent}%` : v.discountAmount ? fmtVND(v.discountAmount) : '—'}</td>
                <td>{v.minOrder ? `Đơn từ ${fmtVND(v.minOrder)}` : 'Không điều kiện'}{v.expiresAt ? ` · hết hạn ${fmtDate(v.expiresAt)}` : ''}</td>
                <td>{v.remaining ?? '—'}</td>
                <td>{!readOnly && <button className="btn btn-ghost btn-sm" onClick={() => toggle.mutate(v)}>{(v.raw.is_active ?? v.raw.active ?? true) ? 'Tắt' : 'Bật'}</button>}</td></tr>
            ))}</tbody>
          </table></div>
        )}
    </>
  );
}

function FlashAdmin({ readOnly }: { readOnly: boolean }) {
  const { toast } = useStore(); const qc = useQueryClient();
  const [form, setForm] = useState({ name: '', starts_at: '', ends_at: '', variant_id: '', sale_price: '', quota: '' });
  const q = useQuery({ queryKey: ['admin-flash'], queryFn: async () => unwrapList(await api('/admin/flash-sales')) });
  const create = useMutation({
    mutationFn: () => api('/admin/flash-sales', {
      body: {
        name: form.name || undefined,
        starts_at: form.starts_at ? new Date(form.starts_at).toISOString() : undefined,
        ends_at: form.ends_at ? new Date(form.ends_at).toISOString() : undefined,
        items: [{ variant_id: Number(form.variant_id) || form.variant_id, sale_price: Number(form.sale_price), quota: Number(form.quota) || undefined }],
      },
    }),
    onSuccess: () => { toast('Đã tạo flash sale.'); qc.invalidateQueries({ queryKey: ['admin-flash'] }); },
    onError: (e: any) => toast(e.message, 'err'),
  });
  return (
    <>
      {!readOnly && (
        <form className="admin-card form-grid" onSubmit={(e) => { e.preventDefault(); create.mutate(); }}>
          <h3 className="span2">Tạo flash sale</h3>
          <label className="field">Tên đợt<input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="Sale cuối tuần" /></label>
          <label className="field">ID phiên bản (variant) *<input required value={form.variant_id} onChange={(e) => setForm({ ...form, variant_id: e.target.value })} /></label>
          <label className="field">Bắt đầu<input type="datetime-local" value={form.starts_at} onChange={(e) => setForm({ ...form, starts_at: e.target.value })} /></label>
          <label className="field">Kết thúc<input type="datetime-local" value={form.ends_at} onChange={(e) => setForm({ ...form, ends_at: e.target.value })} /></label>
          <label className="field">Giá sale (VNĐ) *<input required type="number" min={0} value={form.sale_price} onChange={(e) => setForm({ ...form, sale_price: e.target.value })} /></label>
          <label className="field">Quota suất sale<input type="number" min={0} value={form.quota} onChange={(e) => setForm({ ...form, quota: e.target.value })} /></label>
          <button className="btn btn-lime span2" disabled={create.isPending}>Tạo flash sale</button>
        </form>
      )}
      {q.isLoading ? <p className="muted">Đang tải…</p> : q.isError ? <ErrorState message={(q.error as Error).message} onRetry={() => q.refetch()} /> :
        !q.data?.length ? <EmptyState title="Chưa có đợt flash sale nào" /> : (
          <div className="table-scroll"><table className="admin-table">
            <thead><tr><th>Đợt sale</th><th>Khung giờ</th><th>Đã bán / quota</th><th>Trạng thái</th></tr></thead>
            <tbody>{q.data.map((f: any, i: number) => (
              <tr key={f.id ?? i}><td><strong>{f.name || `Flash sale #${f.id ?? i + 1}`}</strong></td>
                <td>{fmtDate(f.starts_at || f.start_at)} → {fmtDate(f.ends_at || f.end_at)}</td>
                <td>{f.sold ?? f.sold_count ?? '—'}{f.quota != null ? ` / ${f.quota}` : ''}</td>
                <td>{f.status || ((f.is_active ?? f.active ?? true) ? 'Đang bật' : 'Đã tắt')}</td></tr>
            ))}</tbody>
          </table></div>
        )}
    </>
  );
}

function ReviewsAdmin({ readOnly, statusFilter }: { readOnly: boolean; statusFilter: string }) {
  const { toast } = useStore(); const qc = useQueryClient();
  const [status, setStatus] = useState(statusFilter || 'pending');
  const [reasons, setReasons] = useState<Record<string, string>>({});
  const q = useQuery({
    queryKey: ['admin-reviews', status],
    queryFn: async () => unwrapList(await api(`/admin/reviews${qs({ status: status || undefined })}`)).map(normReview),
  });
  const moderate = useMutation({
    mutationFn: ({ id, s }: { id: any; s: string }) => api(`/admin/reviews/${id}`, { method: 'PATCH', body: { status: s, reason: reasons[String(id)] || undefined } }),
    onSuccess: () => { toast('Đã cập nhật review.'); qc.invalidateQueries({ queryKey: ['admin-reviews'] }); },
    onError: (e: any) => toast(e.message, 'err'),
  });
  return (
    <>
      <div className="admin-toolbar"><label>Lọc
        <select value={status} onChange={(e) => setStatus(e.target.value)}>
          <option value="pending">Chờ duyệt</option><option value="approved">Đã duyệt</option>
          <option value="rejected">Đã ẩn/từ chối</option><option value="">Tất cả</option>
        </select></label>
      </div>
      {q.isLoading ? <p className="muted">Đang tải…</p> : q.isError ? <ErrorState message={(q.error as Error).message} onRetry={() => q.refetch()} /> :
        !q.data?.length ? <EmptyState title="Không có review nào ở mục này" /> : (
          <div className="review-list">{q.data.map((r) => (
            <article key={String(r.id)} className="review-card">
              <div className="row-between"><strong>{r.author}</strong><span className="muted">{r.productName} · {fmtDate(r.createdAt)} · {r.rating}★ · {r.status}</span></div>
              {r.title && <h3>{r.title}</h3>}<p>{r.content}</p>
              {!readOnly && (
                <div className="variant-edit">
                  <input placeholder="Lý do (khi ẩn)" aria-label="Lý do ẩn review" value={reasons[String(r.id)] || ''}
                    onChange={(e) => setReasons({ ...reasons, [String(r.id)]: e.target.value })} />
                  <button className="btn btn-lime btn-sm" disabled={moderate.isPending} onClick={() => moderate.mutate({ id: r.id, s: 'approved' })}>Duyệt hiện</button>
                  <button className="btn btn-ghost btn-sm" disabled={moderate.isPending} onClick={() => moderate.mutate({ id: r.id, s: 'rejected' })}>Ẩn</button>
                </div>
              )}
            </article>
          ))}</div>
        )}
    </>
  );
}

function UsersAdmin({ readOnly }: { readOnly: boolean }) {
  const { toast } = useStore(); const qc = useQueryClient();
  const q = useQuery({ queryKey: ['admin-users'], queryFn: async () => unwrapList(await api('/admin/users')).map(normUser) });
  const setRoles = useMutation({
    mutationFn: ({ id, roles }: { id: any; roles: string[] }) => api(`/admin/users/${id}/roles`, { method: 'PATCH', body: { roles } }),
    onSuccess: () => { toast('Đã cập nhật vai trò.'); qc.invalidateQueries({ queryKey: ['admin-users'] }); },
    onError: (e: any) => toast(e.message, 'err'),
  });
  if (q.isLoading) return <p className="muted">Đang tải…</p>;
  if (q.isError) return <ErrorState message={(q.error as Error).message} onRetry={() => q.refetch()} />;
  if (!q.data?.length) return <EmptyState title="Chưa có người dùng" />;
  return (
    <div className="table-scroll"><table className="admin-table">
      <thead><tr><th>Người dùng</th><th>Email</th><th>Vai trò</th></tr></thead>
      <tbody>{q.data.map((u) => (
        <tr key={String(u.id)}><td><strong>{u.name}</strong></td><td>{u.email}</td>
          <td><div className="chip-wrap">{ALL_ROLES.map((r) => {
            const on = u.roles.includes(r);
            return <button key={r} className={`chip-btn ${on ? 'on' : ''}`} disabled={readOnly || setRoles.isPending} aria-pressed={on}
              onClick={() => setRoles.mutate({ id: u.id, roles: on ? u.roles.filter((x) => x !== r) : [...u.roles, r] })}>{r}</button>;
          })}</div></td></tr>
      ))}</tbody>
    </table></div>
  );
}

function AuditAdmin() {
  const q = useQuery({ queryKey: ['admin-audit'], queryFn: async () => unwrapList(await api('/admin/audit-logs?page_size=50')) });
  if (q.isLoading) return <p className="muted">Đang tải…</p>;
  if (q.isError) return <ErrorState message={(q.error as Error).message} onRetry={() => q.refetch()} />;
  if (!q.data?.length) return <EmptyState title="Chưa có nhật ký kiểm toán" hint="Mọi thao tác admin nhạy cảm sẽ được ghi tại đây và không sửa được." />;
  return (
    <div className="table-scroll"><table className="admin-table">
      <thead><tr><th>Thời gian</th><th>Người thực hiện</th><th>Hành động</th><th>Chi tiết</th></tr></thead>
      <tbody>{q.data.map((l: any, i: number) => (
        <tr key={l.id ?? i}><td>{fmtDate(l.created_at || l.at)}</td>
          <td>{l.actor_name || l.actor || l.user_email || l.user_id || '—'}</td>
          <td><strong>{l.action || l.event || '—'}</strong></td>
          <td className="audit-detail">{l.reason || l.details || l.description || (l.before || l.after ? `${JSON.stringify(l.before ?? '')} → ${JSON.stringify(l.after ?? '')}` : '—')}</td></tr>
      ))}</tbody>
    </table></div>
  );
}

function ReportsAdmin() {
  const { toast } = useStore();
  const [busy, setBusy] = useState('');
  const q = useQuery({ queryKey: ['admin-report'], retry: false, queryFn: async () => unwrapObj(await api('/admin/reports/summary')) });
  const download = async (path: string, filename: string) => {
    setBusy(filename);
    try {
      const blob = await apiBlob(path);
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a'); a.href = url; a.download = filename; a.click();
      URL.revokeObjectURL(url);
      toast(`Đã xuất ${filename}.`);
    } catch (e: any) { toast(e.message, 'err'); } finally { setBusy(''); }
  };
  const d = q.data ?? {};
  const rows = Object.entries(d).filter(([, v]) => typeof v === 'number' || typeof v === 'string');
  return (
    <>
      <div className="row-gap">
        <button className="btn btn-lime" disabled={Boolean(busy)} onClick={() => download('/admin/reports/orders.csv', 'gearforge-orders.csv')}>
          {busy === 'gearforge-orders.csv' ? 'Đang xuất…' : 'Xuất CSV đơn hàng'}
        </button>
        <button className="btn btn-dark" disabled={Boolean(busy)} onClick={() => download('/admin/reports/revenue.csv', 'gearforge-revenue.csv')}>
          {busy === 'gearforge-revenue.csv' ? 'Đang xuất…' : 'Xuất CSV doanh thu'}
        </button>
      </div>
      {q.isLoading ? <p className="muted">Đang tải báo cáo…</p> : q.isError ? (
        <ErrorState message={(q.error as Error).message} onRetry={() => q.refetch()} />
      ) : rows.length ? (
        <div className="kpi-grid">{rows.slice(0, 12).map(([k, v]) => (
          <div key={k} className="kpi static"><span>{k.replace(/_/g, ' ')}</span>
            <strong>{typeof v === 'number' && v >= 100000 ? fmtVND(v) : String(v)}</strong></div>
        ))}</div>
      ) : <EmptyState title="Chưa có số liệu báo cáo" hint="Khi có đơn hàng đầu tiên, doanh thu và số đơn sẽ hiện tại đây." />}
    </>
  );
}

export default function AdminPage() {
  const { user, userLoading } = useStore();
  const [params, setParams] = useSearchParams();
  const navigate = useNavigate();
  const tab = params.get('tab') || 'dashboard';
  const visibleTabs = useMemo(
    () => TABS.filter((t) => user && t.roles.some((r) => user.roles.includes(r))),
    [user],
  );
  const readOnly = Boolean(user && user.roles.includes('auditor') && !user.roles.some((r) => r !== 'auditor'));

  if (userLoading) return <div className="page-light"><div className="wrap"><p className="muted">Đang kiểm tra quyền…</p></div></div>;
  if (!user) {
    return <div className="page-light"><div className="wrap narrow">
      <EmptyState title="Khu vực quản trị" hint="Đăng nhập bằng tài khoản admin/staff để tiếp tục. Tài khoản demo nằm ngay trong trang đăng nhập."
        action={<button className="btn btn-lime" onClick={() => navigate('/login', { state: { from: '/admin' } })}>Đăng nhập</button>} />
    </div></div>;
  }
  if (!isAdminUser(user)) {
    return <div className="page-light"><div className="wrap narrow">
      <EmptyState title="Tài khoản của bạn không có quyền quản trị" hint="Quyền được kiểm tra ở máy chủ cho mọi thao tác — ẩn menu chỉ là lớp giao diện."
        action={<Link className="btn btn-lime" to="/">Về trang chủ</Link>} />
    </div></div>;
  }

  return (
    <div className="page-light admin-page"><div className="wrap">
      <div className="row-between wrap-gap">
        <div><h1>Quản trị GearForge</h1><p className="muted">{user.name} · {user.roles.join(', ')}{readOnly ? ' · chỉ đọc' : ''}</p></div>
        <Link to="/" className="btn btn-ghost">Xem cửa hàng</Link>
      </div>
      <nav className="admin-tabs" aria-label="Mục quản trị">
        {visibleTabs.map((t) => (
          <button key={t.key} className={tab === t.key ? 'on' : ''} aria-current={tab === t.key ? 'page' : undefined}
            onClick={() => setParams({ tab: t.key })}>{t.label}</button>
        ))}
      </nav>
      {tab === 'dashboard' && <Dashboard />}
      {tab === 'products' && <ProductsAdmin readOnly={readOnly} lowStockOnly={params.get('low_stock') === 'true'} />}
      {tab === 'orders' && <OrdersAdmin readOnly={readOnly} statusFilter={params.get('status') || ''} />}
      {tab === 'vouchers' && <VouchersAdmin readOnly={readOnly} />}
      {tab === 'flash' && <FlashAdmin readOnly={readOnly} />}
      {tab === 'reviews' && <ReviewsAdmin readOnly={readOnly} statusFilter={params.get('status') || ''} />}
      {tab === 'users' && <UsersAdmin readOnly={readOnly} />}
      {tab === 'audit' && <AuditAdmin />}
      {tab === 'reports' && <ReportsAdmin />}
    </div></div>
  );
}
