export type AnyObj = Record<string, any>;

export interface Variant {
  id: number | string;
  sku?: string;
  name: string;
  price: number;
  compareAtPrice?: number;
  stock: number;
  attributes?: AnyObj;
  raw: AnyObj;
}

export interface SpecItem { key: string; label: string; value: string; explanation?: string }

export interface Product {
  id: number | string;
  slug: string;
  name: string;
  brand: string;
  categorySlug: string;
  categoryName: string;
  imageUrl: string;
  price: number;
  compareAtPrice?: number;
  salePrice?: number;
  rating: number;
  reviewCount: number;
  stock: number;
  reason: string;
  description: string;
  badges: string[];
  variants: Variant[];
  specs: SpecItem[];
  suitableFor: string[];
  notSuitableFor: string[];
  inBox: string[];
  warrantyMonths?: number;
  authenticity?: string;
  deliveryEstimate?: string;
  soldCount?: number;
  isFlashSale?: boolean;
  raw: AnyObj;
}

export interface Category { id?: number | string; slug: string; name: string; imageUrl?: string; productCount?: number; raw: AnyObj }

export interface CartItem {
  variantId: number | string;
  productId?: number | string;
  slug?: string;
  name: string;
  variantName?: string;
  imageUrl: string;
  price: number;
  quantity: number;
  stock?: number;
  isFlashSale?: boolean;
  raw: AnyObj;
}

export interface Cart {
  items: CartItem[];
  subtotal: number;
  shippingFee?: number;
  discount?: number;
  total?: number;
  raw: AnyObj;
}

export interface User { id?: number | string; name: string; email: string; phone?: string; roles: string[]; raw: AnyObj }

export interface OrderItem { productId?: number | string; slug?: string; name: string; variantName?: string; imageUrl?: string; price: number; quantity: number; raw: AnyObj }
export interface TimelineEvent { status: string; label: string; note?: string; createdAt?: string; raw: AnyObj }
export interface Order {
  code: string; status: string; total: number; subtotal?: number; shippingFee?: number; discount?: number;
  paymentMethod?: string; paymentStatus?: string; customerName?: string; phone?: string; email?: string; address?: string;
  voucherCode?: string; createdAt?: string; items: OrderItem[]; timeline: TimelineEvent[]; canCancel?: boolean; raw: AnyObj;
}

export interface Review { id: number | string; author: string; rating: number; title?: string; content: string; createdAt?: string; status?: string; productName?: string; raw: AnyObj }

export interface FlashItem { product: Product; salePrice: number; quota?: number; sold?: number; raw: AnyObj }
export interface FlashSale { id?: number | string; name?: string; startsAt?: string; endsAt?: string; items: FlashItem[]; raw: AnyObj }

export interface Voucher { code: string; description?: string; discountAmount?: number; discountPercent?: number; minOrder?: number; expiresAt?: string; remaining?: number; applicable?: boolean; reason?: string; raw: AnyObj }
