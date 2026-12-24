import { useMemo, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api } from '../shared/api';
import { CATEGORY_LABELS, fmtVND, normCategory, normProduct, specLabel, totalOf, unwrapList } from '../shared/lib';
import type { Category } from '../shared/types';
import { EmptyState, ErrorState, I, Icon, ProductCard, SkeletonGrid } from '../shared/ui';

const SORTS = [
  { value: '', label: 'Phù hợp nhất' }, { value: 'best_selling', label: 'Bán chạy' },
  { value: 'price_asc', label: 'Giá thấp → cao' }, { value: 'price_desc', label: 'Giá cao → thấp' },
  { value: 'rating', label: 'Đánh giá cao' }, { value: 'newest', label: 'Mới nhất' },
];
const PRICE_RANGES = [
  { label: 'Dưới 500k', min: '', max: '500000' }, { label: '500k – 1 triệu', min: '500000', max: '1000000' },
  { label: '1 – 2 triệu', min: '1000000', max: '2000000' }, { label: 'Trên 2 triệu', min: '2000000', max: '' },
];
// Spec filters that matter per category (decision-first, per Merlin review)
const SPEC_KEYS: Record<string, string[]> = {
  mouse: ['connection', 'grip', 'hand_size', 'weight_g', 'polling_rate'],
  keyboard: ['layout', 'switch_type', 'connection', 'hot_swap', 'noise'],
  headset: ['connection', 'mic', 'anc', 'driver_mm'],
  monitor: ['screen_size', 'refresh_rate', 'resolution', 'panel'],
  chair: ['material', 'armrest', 'recline'],
  mousepad: ['size', 'surface', 'thickness_mm'],
};

export default function Catalog() {
  const [params, setParams] = useSearchParams();
  const [drawer, setDrawer] = useState(false);
  const category = params.get('category') || '';
  const q = params.get('q') || '';
  const sort = params.get('sort') || '';
  const brand = params.get('brand') || '';
  const minPrice = params.get('min_price') || '';
  const maxPrice = params.get('max_price') || '';
  const inStock = params.get('in_stock') === 'true';
  const specFilters = useMemo(() => {
    const out: Record<string, string> = {};
    params.forEach((v, k) => { if (k.startsWith('spec.')) out[k.slice(5)] = v; });
    return out;
  }, [params]);

  const set = (patch: Record<string, string | null>) => {
    const next = new URLSearchParams(params);
    Object.entries(patch).forEach(([k, v]) => (v ? next.set(k, v) : next.delete(k)));
    next.delete('page');
    setParams(next);
  };

  const catQ = useQuery({ queryKey: ['categories'], staleTime: 5 * 60_000, queryFn: async () => unwrapList(await api('/categories')).map(normCategory) });
  const categories: Category[] = catQ.data?.length ? catQ.data : Object.entries(CATEGORY_LABELS).map(([slug, name]) => ({ slug, name, raw: {} }));

  const queryString = params.toString();
  const productsQ = useQuery({
    queryKey: ['products', queryString],
    queryFn: async () => {
      const sp = new URLSearchParams(params);
      if (!sp.has('page_size')) sp.set('page_size', '24');
      const data = await api(`/products?${sp.toString()}`);
      const items = unwrapList(data).map(normProduct);
      return { items, total: totalOf(data, items.length) };
    },
  });

  // Facets: brands + spec options from the category's full list
  const facetQ = useQuery({
    queryKey: ['facets', category], staleTime: 5 * 60_000,
    queryFn: async () => unwrapList(await api(`/products?page_size=100${category ? `&category=${encodeURIComponent(category)}` : ''}`)).map(normProduct),
  });
  const brands = useMemo(() => [...new Set((facetQ.data ?? []).map((p) => p.brand).filter(Boolean))].sort(), [facetQ.data]);
  const specOptions = useMemo(() => {
    const keys = SPEC_KEYS[category] || [...new Set((facetQ.data ?? []).flatMap((p) => p.specs.map((s) => s.key)))].slice(0, 5);
    return keys.map((key) => ({
      key, label: specLabel(key),
      values: [...new Set((facetQ.data ?? []).flatMap((p) => p.specs.filter((s) => s.key === key).map((s) => s.value)))].slice(0, 8),
    })).filter((s) => s.values.length > 1);
  }, [facetQ.data, category]);

  const chips: { label: string; clear: () => void }[] = [];
  if (q) chips.push({ label: `“${q}”`, clear: () => set({ q: null }) });
  if (category) chips.push({ label: CATEGORY_LABELS[category] || category, clear: () => set({ category: null }) });
  if (brand) chips.push({ label: brand, clear: () => set({ brand: null }) });
  if (minPrice || maxPrice) chips.push({ label: `${minPrice ? fmtVND(+minPrice) : '0'} – ${maxPrice ? fmtVND(+maxPrice) : '∞'}`, clear: () => set({ min_price: null, max_price: null }) });
  if (inStock) chips.push({ label: 'Còn hàng', clear: () => set({ in_stock: null }) });
  Object.entries(specFilters).forEach(([k, v]) => chips.push({ label: `${specLabel(k)}: ${v}`, clear: () => set({ [`spec.${k}`]: null }) }));

  const filterPanel = (
    <div className="filters">
      <div className="filter-group">
        <h4>Danh mục</h4>
        <button className={`filter-opt ${!category ? 'on' : ''}`} onClick={() => set({ category: null })}>Tất cả</button>
        {categories.map((c) => (
          <button key={c.slug} className={`filter-opt ${category === c.slug ? 'on' : ''}`}
            onClick={() => { const next = new URLSearchParams(); if (q) next.set('q', q); next.set('category', c.slug); setParams(next); }}>{c.name}</button>
        ))}
      </div>
      {brands.length > 1 && (
        <div className="filter-group"><h4>Hãng</h4>
          {brands.map((b) => <button key={b} className={`filter-opt ${brand === b ? 'on' : ''}`} onClick={() => set({ brand: brand === b ? null : b })}>{b}</button>)}
        </div>
      )}
      <div className="filter-group"><h4>Khoảng giá</h4>
        {PRICE_RANGES.map((r) => (
          <button key={r.label} className={`filter-opt ${minPrice === r.min && maxPrice === r.max ? 'on' : ''}`}
            onClick={() => (minPrice === r.min && maxPrice === r.max ? set({ min_price: null, max_price: null }) : set({ min_price: r.min || null, max_price: r.max || null }))}>{r.label}</button>
        ))}
      </div>
      {specOptions.map((s) => (
        <div className="filter-group" key={s.key}><h4>{s.label}</h4>
          <div className="chip-wrap">
            {s.values.map((v) => (
              <button key={v} className={`chip-btn ${specFilters[s.key] === v ? 'on' : ''}`}
                onClick={() => set({ [`spec.${s.key}`]: specFilters[s.key] === v ? null : v })}>{v}</button>
            ))}
          </div>
        </div>
      ))}
      <div className="filter-group">
        <label className="check-row">
          <input type="checkbox" checked={inStock} onChange={(e) => set({ in_stock: e.target.checked ? 'true' : null })} /> Chỉ hiện còn hàng
        </label>
      </div>
      {chips.length > 0 && <button className="btn btn-ghost btn-block" onClick={() => setParams(new URLSearchParams())}>Xóa tất cả bộ lọc</button>}
    </div>
  );

  const title = q ? `Kết quả cho “${q}”` : category ? (CATEGORY_LABELS[category] || 'Sản phẩm') : 'Tất cả sản phẩm';

  return (
    <div className="page-light">
      <div className="wrap catalog-layout">
        <aside className="catalog-side" aria-label="Bộ lọc">{filterPanel}</aside>
        <section className="catalog-main">
          <div className="catalog-head">
            <div>
              <h1>{title}</h1>
              <p aria-live="polite">{productsQ.isLoading ? 'Đang tải…' : `${productsQ.data?.total ?? 0} sản phẩm`}</p>
            </div>
            <div className="catalog-tools">
              <button className="btn btn-ghost only-mobile-flex" onClick={() => setDrawer(true)}>
                Lọc{chips.length ? ` (${chips.length})` : ''}
              </button>
              <label className="sort-label">Sắp xếp
                <select value={sort} onChange={(e) => set({ sort: e.target.value || null })} aria-label="Sắp xếp sản phẩm">
                  {SORTS.map((s) => <option key={s.value} value={s.value}>{s.label}</option>)}
                </select>
              </label>
            </div>
          </div>

          {chips.length > 0 && (
            <div className="active-chips" aria-label="Bộ lọc đang áp dụng">
              {chips.map((c) => (
                <button key={c.label} className="active-chip" onClick={c.clear} aria-label={`Bỏ lọc ${c.label}`}>{c.label} <Icon d={I.x} size={14} /></button>
              ))}
              <button className="link-btn" onClick={() => setParams(new URLSearchParams())}>Xóa tất cả</button>
            </div>
          )}

          {productsQ.isLoading ? <SkeletonGrid /> : productsQ.isError ? (
            <ErrorState message={(productsQ.error as Error).message} onRetry={() => productsQ.refetch()} />
          ) : productsQ.data?.items.length ? (
            <div className="grid-products">{productsQ.data.items.map((p) => <ProductCard key={String(p.id)} p={p} />)}</div>
          ) : (
            <EmptyState
              title="Không tìm thấy sản phẩm khớp"
              hint="Thử bỏ bớt bộ lọc, hoặc để GearForge gợi ý combo theo ngân sách của bạn."
              action={<div className="row-gap center"><button className="btn btn-dark" onClick={() => setParams(new URLSearchParams())}>Xóa bộ lọc</button><Link className="btn btn-lime" to="/setup">Build setup theo ngân sách</Link></div>}
            />
          )}
        </section>
      </div>

      {drawer && (
        <div className="modal-backdrop" onClick={() => setDrawer(false)}>
          <div className="drawer" role="dialog" aria-modal="true" aria-label="Bộ lọc sản phẩm" onClick={(e) => e.stopPropagation()}>
            <div className="modal-head"><h3>Bộ lọc</h3><button className="icon-btn" aria-label="Đóng bộ lọc" onClick={() => setDrawer(false)}><Icon d={I.x} /></button></div>
            <div className="drawer-body">{filterPanel}</div>
            <button className="btn btn-lime btn-block btn-lg" onClick={() => setDrawer(false)}>
              Xem {productsQ.data?.total ?? 0} sản phẩm
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
