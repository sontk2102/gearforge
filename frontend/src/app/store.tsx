import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api, getToken, setToken } from '../shared/api';
import { normCart, normUser, unwrapList } from '../shared/lib';
import type { Cart, Product, User } from '../shared/types';

interface Toast { id: number; text: string; kind: 'ok' | 'err' }
interface Store {
  user: User | null; userLoading: boolean;
  login: (email: string, password: string) => Promise<User>;
  register: (name: string, email: string, phone: string, password: string) => Promise<User>;
  logout: () => void;
  cart: Cart; cartLoading: boolean; cartError: boolean; refetchCart: () => void;
  addToCart: (variantId: number | string, quantity?: number) => Promise<void>;
  updateCartItem: (variantId: number | string, quantity: number) => Promise<void>;
  removeCartItem: (variantId: number | string) => Promise<void>;
  cartCount: number;
  compare: Product[]; toggleCompare: (p: Product) => void; clearCompare: () => void; inCompare: (id: number | string) => boolean;
  wishlistIds: Set<string>; toggleWishlist: (p: Product) => Promise<void>;
  toast: (text: string, kind?: 'ok' | 'err') => void; toasts: Toast[];
}
const Ctx = createContext<Store | null>(null);
export const useStore = () => { const s = useContext(Ctx); if (!s) throw new Error('store missing'); return s; };

const loadCompare = (): Product[] => { try { return JSON.parse(localStorage.getItem('gf_compare') || '[]'); } catch { return []; } };

export function StoreProvider({ children }: { children: ReactNode }) {
  const qc = useQueryClient();
  const [toasts, setToasts] = useState<Toast[]>([]);
  const [compare, setCompare] = useState<Product[]>(loadCompare);
  const [localWishlist, setLocalWishlist] = useState<string[]>(() => { try { return JSON.parse(localStorage.getItem('gf_wishlist') || '[]'); } catch { return []; } });
  const toastId = useRef(0);

  const toast = useCallback((text: string, kind: 'ok' | 'err' = 'ok') => {
    const id = ++toastId.current;
    setToasts((t) => [...t.slice(-2), { id, text, kind }]);
    setTimeout(() => setToasts((t) => t.filter((x) => x.id !== id)), 3600);
  }, []);

  const meQ = useQuery({
    queryKey: ['me'], enabled: Boolean(getToken()), retry: false,
    queryFn: async () => normUser(await api('/auth/me')),
  });
  const user = getToken() ? meQ.data ?? null : null;

  const cartQ = useQuery({ queryKey: ['cart'], queryFn: async () => normCart(await api('/cart/items')) });
  const cart: Cart = cartQ.data ?? { items: [], subtotal: 0, raw: {} };

  const wishlistQ = useQuery({
    queryKey: ['wishlist'], enabled: Boolean(user), retry: false,
    queryFn: async () => unwrapList(await api('/wishlist')).map((w: any) => String(w.product_id ?? w.product?.id ?? w.id)),
  });
  const wishlistIds = useMemo(
    () => new Set(user && wishlistQ.data ? wishlistQ.data : localWishlist),
    [user, wishlistQ.data, localWishlist],
  );

  useEffect(() => { localStorage.setItem('gf_compare', JSON.stringify(compare)); }, [compare]);
  useEffect(() => { localStorage.setItem('gf_wishlist', JSON.stringify(localWishlist)); }, [localWishlist]);

  const afterAuth = async (data: any): Promise<User> => {
    const token = data?.token || data?.access_token || data?.data?.token || data?.data?.access_token;
    if (token) setToken(String(token));
    const u = normUser(data);
    qc.setQueryData(['me'], u);
    await qc.invalidateQueries({ queryKey: ['cart'] });
    await qc.invalidateQueries({ queryKey: ['wishlist'] });
    return u;
  };

  const store: Store = {
    user, userLoading: meQ.isLoading,
    login: async (email, password) => afterAuth(await api('/auth/login', { body: { email, password }, auth: false })),
    register: async (name, email, phone, password) => afterAuth(await api('/auth/register', { body: { name, email, phone, password }, auth: false })),
    logout: () => { setToken(''); qc.setQueryData(['me'], null); qc.invalidateQueries(); toast('Đã đăng xuất.'); },
    cart, cartLoading: cartQ.isLoading, cartError: cartQ.isError, refetchCart: () => cartQ.refetch(),
    addToCart: async (variantId, quantity = 1) => {
      await api('/cart/items', { body: { variant_id: variantId, quantity } });
      await qc.invalidateQueries({ queryKey: ['cart'] });
      toast('Đã thêm vào giỏ.');
    },
    updateCartItem: async (variantId, quantity) => {
      await api(`/cart/items/${variantId}`, { method: 'PATCH', body: { quantity } });
      await qc.invalidateQueries({ queryKey: ['cart'] });
    },
    removeCartItem: async (variantId) => {
      await api(`/cart/items/${variantId}`, { method: 'DELETE' });
      await qc.invalidateQueries({ queryKey: ['cart'] });
    },
    wishlistIds,
    cartCount: cart.items.reduce((a, i) => a + i.quantity, 0),
    compare,
    toggleCompare: (p) => setCompare((cur) => {
      if (cur.some((x) => String(x.id) === String(p.id))) return cur.filter((x) => String(x.id) !== String(p.id));
      if (cur.length >= 3) { toast('So sánh tối đa 3 sản phẩm. Bỏ một món trước đã.', 'err'); return cur; }
      if (cur.length && cur[0].categorySlug && p.categorySlug && cur[0].categorySlug !== p.categorySlug) {
        toast('Chỉ so sánh được sản phẩm cùng danh mục.', 'err'); return cur;
      }
      toast(`Đã thêm “${p.name}” vào so sánh.`);
      return [...cur, p];
    }),
    clearCompare: () => setCompare([]),
    inCompare: (id) => compare.some((x) => String(x.id) === String(id)),
    toggleWishlist: async (p) => {
      const id = String(p.id);
      const has = wishlistIds.has(id);
      if (user) {
        if (has) await api(`/wishlist/${p.id}`, { method: 'DELETE' });
        else await api(`/wishlist/${p.id}`, { method: 'POST', body: {} });
        await qc.invalidateQueries({ queryKey: ['wishlist'] });
      } else {
        setLocalWishlist((cur) => (has ? cur.filter((x) => x !== id) : [...cur, id]));
      }
      toast(has ? 'Đã bỏ khỏi danh sách mua sau.' : 'Đã lưu vào mua sau.');
    },
    toast, toasts,
  };
  return <Ctx.Provider value={store}>{children}</Ctx.Provider>;
}

export const isAdminUser = (u: User | null) =>
  Boolean(u && u.roles.some((r) => ['super_admin', 'admin', 'staff', 'catalog', 'order_ops', 'warehouse', 'marketing', 'auditor'].includes(r)));
