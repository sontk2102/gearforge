const BASE = (import.meta.env.VITE_API_URL as string | undefined) || '/api/v1';

export class ApiError extends Error {
  code: string; status: number;
  constructor(message: string, code = 'error', status = 0) { super(message); this.code = code; this.status = status; }
}

export const getToken = () => localStorage.getItem('gf_token') || '';
export const setToken = (t: string) => (t ? localStorage.setItem('gf_token', t) : localStorage.removeItem('gf_token'));
export const getCartToken = () => localStorage.getItem('gf_cart_token') || '';
const setCartToken = (t: string) => { if (t) localStorage.setItem('gf_cart_token', t); };

interface Opts { method?: string; body?: unknown; headers?: Record<string, string>; auth?: boolean }

export async function api<T = any>(path: string, opts: Opts = {}): Promise<T> {
  const headers: Record<string, string> = { ...(opts.headers || {}) };
  if (opts.body !== undefined) headers['Content-Type'] = 'application/json';
  const token = getToken();
  if (token && opts.auth !== false) headers['Authorization'] = `Bearer ${token}`;
  const cartToken = getCartToken();
  if (cartToken) headers['X-Cart-Token'] = cartToken;

  let res: Response;
  try {
    res = await fetch(`${BASE}${path}`, {
      method: opts.method || (opts.body !== undefined ? 'POST' : 'GET'),
      headers,
      body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
    });
  } catch {
    throw new ApiError('Không kết nối được tới máy chủ. Kiểm tra mạng rồi thử lại.', 'network');
  }
  const newCartToken = res.headers.get('X-Cart-Token');
  if (newCartToken) setCartToken(newCartToken);

  const text = await res.text();
  let data: any = null;
  try { data = text ? JSON.parse(text) : null; } catch { data = text; }
  if (data && typeof data === 'object' && data.cart_token) setCartToken(String(data.cart_token));

  if (!res.ok) {
    const err = data?.error;
    throw new ApiError(
      (typeof err === 'object' ? err?.message : err) || data?.message || `Yêu cầu thất bại (${res.status}). Vui lòng thử lại.`,
      (typeof err === 'object' ? err?.code : '') || 'http_error',
      res.status,
    );
  }
  return data as T;
}

export async function apiBlob(path: string): Promise<Blob> {
  const headers: Record<string, string> = {};
  const token = getToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  const res = await fetch(`${BASE}${path}`, { headers });
  if (!res.ok) throw new ApiError(`Không xuất được file (${res.status}).`, 'export_failed', res.status);
  return res.blob();
}

export const qs = (params: Record<string, string | number | boolean | undefined | null>) => {
  const sp = new URLSearchParams();
  Object.entries(params).forEach(([k, v]) => { if (v !== undefined && v !== null && v !== '') sp.set(k, String(v)); });
  const s = sp.toString();
  return s ? `?${s}` : '';
};
