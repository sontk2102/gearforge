import type { AnyObj, Cart, Category, FlashSale, Order, Product, Review, SpecItem, User, Variant, Voucher } from './types';

export const fmtVND = (n?: number | null) =>
  n == null || Number.isNaN(n) ? '—' : new Intl.NumberFormat('vi-VN').format(Math.round(n)) + '₫';

export const fmtDate = (s?: string) => {
  if (!s) return '—';
  const d = new Date(s);
  return Number.isNaN(d.getTime()) ? s : d.toLocaleString('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' });
};

export const CATEGORY_LABELS: Record<string, string> = {
  mouse: 'Chuột', keyboard: 'Bàn phím', headset: 'Tai nghe', monitor: 'Màn hình', chair: 'Ghế gaming', mousepad: 'Lót chuột',
};

export const SPEC_LABELS: Record<string, string> = {
  connection: 'Kết nối', weight_g: 'Trọng lượng (g)', weight: 'Trọng lượng', sensor: 'Cảm biến', dpi: 'DPI tối đa',
  polling_rate: 'Polling rate', battery_hours: 'Pin (giờ)', grip: 'Kiểu cầm', hand_size: 'Kích thước tay', size: 'Kích thước',
  layout: 'Layout', switch: 'Switch', switch_type: 'Loại switch', hot_swap: 'Hot-swap', keycap: 'Keycap', noise: 'Độ ồn',
  driver_mm: 'Driver (mm)', driver: 'Driver', mic: 'Micro', surround: 'Âm thanh vòm', anc: 'Chống ồn chủ động',
  panel: 'Tấm nền', refresh_rate: 'Tần số quét', resolution: 'Độ phân giải', screen_size: 'Kích thước màn', response_time: 'Thời gian phản hồi',
  material: 'Chất liệu', armrest: 'Tay vịn', recline: 'Ngả lưng', max_weight: 'Tải trọng tối đa', surface: 'Bề mặt', thickness_mm: 'Độ dày (mm)',
  rgb: 'RGB', warranty: 'Bảo hành', platform: 'Nền tảng', use_case: 'Nhu cầu', game_type: 'Thể loại game',
};
export const specLabel = (k: string) => SPEC_LABELS[k] || k.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());

export const ORDER_STATUS: Record<string, string> = {
  pending: 'Chờ xác nhận', paid: 'Đã thanh toán (giả lập)', packing: 'Đang đóng gói', shipping: 'Đang giao',
  delivered: 'Đã giao', cancelled: 'Đã hủy', canceled: 'Đã hủy', returned: 'Đã trả hàng', confirmed: 'Đã xác nhận',
};
export const orderStatusLabel = (s: string) => ORDER_STATUS[s] || s;

const num = (...vals: any[]): number | undefined => {
  for (const v of vals) { const n = typeof v === 'string' ? Number(v) : v; if (typeof n === 'number' && !Number.isNaN(n)) return n; }
  return undefined;
};
const str = (...vals: any[]): string => { for (const v of vals) if (typeof v === 'string' && v.trim()) return v; return ''; };
const arr = (v: any): any[] => (Array.isArray(v) ? v : v == null ? [] : [v]);
const strArr = (v: any): string[] => arr(v).map((x) => (typeof x === 'string' ? x : str(x?.label, x?.name, x?.text))).filter(Boolean);

export function unwrapList(data: any): any[] {
  if (Array.isArray(data)) return data;
  if (!data || typeof data !== 'object') return [];
  for (const k of ['items', 'data', 'products', 'results', 'orders', 'reviews', 'categories', 'vouchers', 'users', 'logs', 'audit_logs', 'flash_sales'])
    if (Array.isArray(data[k])) return data[k];
  return [];
}
export function unwrapObj(data: any): AnyObj {
  if (!data || typeof data !== 'object') return {};
  if (data.data && typeof data.data === 'object' && !Array.isArray(data.data)) return { ...data, ...data.data };
  return data;
}
export const totalOf = (data: any, fallback: number) => num(data?.total, data?.total_count, data?.count, data?.pagination?.total) ?? fallback;

function normSpecs(raw: AnyObj): SpecItem[] {
  const out: SpecItem[] = [];
  const push = (key: string, value: any, label?: string, explanation?: string) => {
    if (value == null || value === '') return;
    const v = typeof value === 'boolean' ? (value ? 'Có' : 'Không') : Array.isArray(value) ? value.join(', ') : String(value);
    if (!out.some((s) => s.key === key)) out.push({ key, label: label || specLabel(key), value: v, explanation });
  };
  const specs = raw.specs ?? raw.specifications ?? raw.spec_values ?? raw.attributes;
  if (Array.isArray(specs)) specs.forEach((s: any) => push(str(s.key, s.code, s.name), s.value ?? s.value_text, s.label || s.name, s.explanation || s.description));
  else if (specs && typeof specs === 'object') Object.entries(specs).forEach(([k, v]: any) => push(k, v?.value ?? v, v?.label, v?.explanation));
  return out;
}

export function normVariant(v: AnyObj): Variant {
  const onHand = num(v.stock_on_hand, v.on_hand);
  const reserved = num(v.stock_reserved, v.reserved) ?? 0;
  return {
    id: v.id ?? v.variant_id ?? v.sku ?? '',
    sku: v.sku,
    name: str(v.name, v.variant_name, v.label, [v.color, v.size, v.switch_type].filter(Boolean).join(' · '), v.sku, 'Mặc định'),
    price: num(v.price, v.sale_price, v.current_price) ?? 0,
    compareAtPrice: num(v.compare_at_price, v.original_price, v.list_price),
    stock: num(v.available_stock, v.stock_available, v.stock, v.quantity, onHand != null ? onHand - reserved : undefined) ?? 0,
    attributes: v.attributes,
    raw: v,
  };
}

export function normProduct(p0: AnyObj): Product {
  const p = unwrapObj(p0?.product && typeof p0.product === 'object' ? { ...p0, ...p0.product } : p0);
  const variants = arr(p.variants).map(normVariant);
  const catSlug = str(p.category_slug, p.category?.slug, typeof p.category === 'string' ? p.category : '', p.category_code);
  const price = num(p.price, p.sale_price, p.current_price, p.min_price, variants[0]?.price) ?? 0;
  const stock = num(p.stock, p.available_stock, p.total_stock, variants.length ? variants.reduce((a, v) => a + v.stock, 0) : undefined) ?? 0;
  const badges = strArr(p.badges);
  const flashPrice = num(p.flash_sale_price, p0?.sale_price, p0?.flash_price);
  if (p.is_flash_sale || flashPrice) badges.unshift('Flash sale');
  if (p.is_best_seller || p.best_seller) badges.push('Bán chạy');
  if (p.is_new) badges.push('Mới');
  return {
    id: p.id ?? p.product_id ?? p.slug ?? '',
    slug: str(p.slug, String(p.id ?? '')),
    name: str(p.name, p.title, 'Sản phẩm'),
    brand: str(p.brand?.name, p.brand, p.brand_name),
    categorySlug: catSlug,
    categoryName: str(p.category?.name, p.category_name, CATEGORY_LABELS[catSlug]),
    imageUrl: str(p.image_url, p.image, p.thumbnail_url, p.thumbnail, arr(p.images)[0]?.url, arr(p.images)[0]),
    price: flashPrice ?? price,
    compareAtPrice: num(p.compare_at_price, p.original_price, p.list_price, flashPrice ? price : undefined),
    salePrice: flashPrice,
    rating: num(p.rating, p.avg_rating, p.average_rating) ?? 0,
    reviewCount: num(p.review_count, p.reviews_count, p.rating_count) ?? 0,
    stock,
    reason: str(p.reason, p.tagline, p.short_description, p.highlight, p.summary),
    description: str(p.description, p.long_description),
    badges: [...new Set(badges)].slice(0, 2),
    variants,
    specs: normSpecs(p),
    suitableFor: strArr(p.suitable_for ?? p.good_for ?? p.fit_for),
    notSuitableFor: strArr(p.not_suitable_for ?? p.not_good_for ?? p.not_fit_for),
    inBox: strArr(p.in_box ?? p.box_contents ?? p.accessories),
    warrantyMonths: num(p.warranty_months, p.warranty?.months),
    authenticity: str(p.authenticity, p.origin_type, p.is_genuine === true ? 'Chính hãng' : p.is_genuine === false ? 'Xách tay' : '', p.warranty_type),
    deliveryEstimate: str(p.delivery_estimate, p.estimated_delivery, p.shipping_estimate),
    soldCount: num(p.sold_count, p.sold, p.sales_count),
    isFlashSale: Boolean(p.is_flash_sale || flashPrice),
    raw: p,
  };
}

export const normCategory = (c: AnyObj): Category => ({
  id: c.id, slug: str(c.slug, c.code, String(c.id ?? '')), name: str(c.name, CATEGORY_LABELS[str(c.slug)]),
  imageUrl: str(c.image_url, c.image), productCount: num(c.product_count, c.count), raw: c,
});

export function normCart(data: any): Cart {
  const o = unwrapObj(data);
  const list = unwrapList(o.items ? o : data);
  const items = list.map((i: AnyObj) => {
    const prod = i.product ? normProduct(i) : null;
    return {
      variantId: i.variant_id ?? i.variant?.id ?? i.id ?? '',
      productId: i.product_id ?? prod?.id,
      slug: str(i.slug, prod?.slug),
      name: str(i.product_name, i.name, prod?.name, 'Sản phẩm'),
      variantName: str(i.variant_name, i.variant?.name, i.sku),
      imageUrl: str(i.image_url, prod?.imageUrl),
      price: num(i.price, i.unit_price, i.sale_price, prod?.price) ?? 0,
      quantity: num(i.quantity, i.qty) ?? 1,
      stock: num(i.stock, i.available_stock),
      isFlashSale: Boolean(i.is_flash_sale || i.flash_sale_price),
      raw: i,
    };
  });
  const subtotal = num(o.subtotal, o.items_total) ?? items.reduce((a, i) => a + i.price * i.quantity, 0);
  return { items, subtotal, shippingFee: num(o.shipping_fee, o.delivery_fee), discount: num(o.discount, o.discount_amount, o.voucher_discount), total: num(o.total, o.grand_total), raw: o };
}

export function normUser(u0: AnyObj): User {
  const u = unwrapObj(u0?.user ?? u0);
  const roles = strArr(u.roles ?? u.role_names ?? (u.role ? [u.role] : []));
  return { id: u.id, name: str(u.name, u.full_name, u.email), email: str(u.email), phone: str(u.phone), roles, raw: u };
}

export function normOrder(o0: AnyObj): Order {
  const o = unwrapObj(o0?.order ?? o0);
  return {
    code: str(o.code, o.order_code, o.id != null ? String(o.id) : ''),
    status: str(o.status, 'pending'),
    total: num(o.total, o.grand_total, o.total_amount) ?? 0,
    subtotal: num(o.subtotal, o.items_total), shippingFee: num(o.shipping_fee), discount: num(o.discount, o.discount_amount),
    paymentMethod: str(o.payment_method), paymentStatus: str(o.payment_status),
    customerName: str(o.customer_name, o.name, o.recipient_name, o.shipping_address?.name),
    phone: str(o.phone, o.customer_phone, o.shipping_address?.phone),
    email: str(o.email, o.customer_email),
    address: str(o.address, o.shipping_address?.address, typeof o.shipping_address === 'string' ? o.shipping_address : ''),
    voucherCode: str(o.voucher_code), createdAt: str(o.created_at, o.placed_at),
    items: arr(o.items ?? o.order_items).map((i: AnyObj) => ({
      productId: i.product_id ?? i.product?.id, slug: str(i.slug, i.product?.slug),
      name: str(i.product_name, i.name, i.product?.name, 'Sản phẩm'), variantName: str(i.variant_name, i.variant?.name, i.sku),
      imageUrl: str(i.image_url, i.product?.image_url), price: num(i.price, i.unit_price) ?? 0, quantity: num(i.quantity, i.qty) ?? 1, raw: i,
    })),
    timeline: arr(o.timeline ?? o.status_history ?? o.events).map((t: AnyObj) => ({
      status: str(t.status, t.to_status), label: str(t.label, ORDER_STATUS[str(t.status, t.to_status)], t.status),
      note: str(t.note, t.reason, t.description), createdAt: str(t.created_at, t.at), raw: t,
    })),
    canCancel: typeof o.can_cancel === 'boolean' ? o.can_cancel : ['pending', 'paid', 'packing'].includes(str(o.status)),
    raw: o,
  };
}

export const normReview = (r: AnyObj): Review => ({
  id: r.id ?? '', author: str(r.author_name, r.user_name, r.name, r.user?.name, 'Khách đã mua'),
  rating: num(r.rating, r.stars) ?? 0, title: str(r.title), content: str(r.content, r.body, r.comment),
  createdAt: str(r.created_at), status: str(r.status), productName: str(r.product_name, r.product?.name), raw: r,
});

export function normFlashSale(data: any): FlashSale | null {
  const o = unwrapObj(data);
  const sale = o.flash_sale && typeof o.flash_sale === 'object' ? { ...o.flash_sale, items: o.items ?? o.flash_sale.items } : o;
  const items = unwrapList(sale).map((i: AnyObj) => {
    const product = normProduct(i);
    return { product, salePrice: num(i.sale_price, i.flash_price, product.salePrice, product.price) ?? product.price, quota: num(i.quota, i.quantity_limit, i.stock_limit), sold: num(i.sold, i.sold_count, i.claimed), raw: i };
  });
  if (!items.length && !sale.ends_at && !sale.end_at) return null;
  return { id: sale.id, name: str(sale.name, 'Flash sale'), startsAt: str(sale.starts_at, sale.start_at), endsAt: str(sale.ends_at, sale.end_at, sale.endsAt), items, raw: sale };
}

export const normVoucher = (v: AnyObj): Voucher => ({
  code: str(v.code), description: str(v.description, v.name), discountAmount: num(v.discount_amount, v.amount, v.value),
  discountPercent: num(v.discount_percent, v.percent), minOrder: num(v.min_order, v.min_subtotal),
  expiresAt: str(v.expires_at, v.end_at), remaining: num(v.remaining, v.remaining_uses, v.usage_left),
  applicable: typeof v.applicable === 'boolean' ? v.applicable : typeof v.eligible === 'boolean' ? v.eligible : undefined,
  reason: str(v.reason, v.ineligible_reason, v.message), raw: v,
});

export const deliveryText = (p: Product) =>
  p.deliveryEstimate || (p.stock > 0 ? 'Giao dự kiến 1–3 ngày' : 'Hết hàng — để lại wishlist để nhận tin khi có hàng');
export const stockText = (stock: number) => (stock <= 0 ? 'Hết hàng' : stock <= 5 ? `Còn ${stock} — sắp hết` : `Còn ${stock}`);
