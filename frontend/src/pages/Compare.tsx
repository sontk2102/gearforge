import { useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api } from '../shared/api';
import { normProduct, specLabel, stockText, unwrapList } from '../shared/lib';
import { EmptyState, I, Icon, Price } from '../shared/ui';
import { useStore } from '../app/store';
import type { Product } from '../shared/types';

function verdict(products: Product[]): string[] {
  if (products.length < 2) return [];
  const out: string[] = [];
  const cheapest = [...products].sort((a, b) => a.price - b.price)[0];
  const rated = [...products].sort((a, b) => b.rating - a.rating)[0];
  out.push(`Ngân sách ưu tiên: ${cheapest.name} — rẻ nhất trong nhóm mà vẫn đủ nhu cầu cơ bản.`);
  if (rated.id !== cheapest.id && rated.reviewCount > 0) out.push(`Được khách đã mua đánh giá cao nhất: ${rated.name} (${rated.rating.toFixed(1)}★, ${rated.reviewCount} review).`);
  products.forEach((p) => { if (p.suitableFor[0]) out.push(`${p.name}: hợp nhất khi ${p.suitableFor[0].charAt(0).toLowerCase()}${p.suitableFor[0].slice(1)}`); });
  const inStock = products.filter((p) => p.stock > 0);
  if (inStock.length && inStock.length < products.length) out.push(`Cần gấp: chỉ ${inStock.map((p) => p.name).join(', ')} đang còn hàng.`);
  return out;
}

export default function ComparePage() {
  const { compare, clearCompare, toggleCompare, addToCart, toast } = useStore();
  const [onlyDiff, setOnlyDiff] = useState(true);
  const [busyId, setBusyId] = useState<string>('');

  const ids = compare.map((p) => p.id).join(',');
  const compareQ = useQuery({
    queryKey: ['compare', ids], enabled: compare.length >= 2, retry: false,
    queryFn: async () => unwrapList(await api(`/compare?ids=${encodeURIComponent(ids)}`)).map(normProduct),
  });
  const products = compareQ.data?.length ? compareQ.data : compare;

  const rows = useMemo(() => {
    const keys = [...new Set(products.flatMap((p) => p.specs.map((s) => s.key)))];
    return keys.map((key) => {
      const values = products.map((p) => p.specs.find((s) => s.key === key)?.value ?? '—');
      return { key, label: specLabel(key), values, differs: new Set(values).size > 1 };
    }).filter((r) => !onlyDiff || r.differs);
  }, [products, onlyDiff]);

  if (compare.length < 2) {
    return (
      <div className="page-light"><div className="wrap">
        <h1>So sánh sản phẩm</h1>
        <EmptyState
          title={compare.length === 1 ? `Đã chọn “${compare[0].name}” — chọn thêm 1 món cùng danh mục` : 'Chưa chọn sản phẩm nào để so sánh'}
          hint="Bấm biểu tượng so sánh trên thẻ sản phẩm (tối đa 3 món cùng danh mục). Bảng so sánh chỉ nổi bật điểm khác biệt thật."
          action={<Link className="btn btn-lime" to={compare.length === 1 ? `/catalog?category=${compare[0].categorySlug}` : '/catalog'}>Đi chọn sản phẩm</Link>}
        />
      </div></div>
    );
  }

  return (
    <div className="page-light"><div className="wrap">
      <div className="row-between wrap-gap">
        <div><h1>So sánh {products[0]?.categoryName || 'sản phẩm'}</h1><p className="muted">Kết luận trước, thông số sau — chỉ điểm khác biệt mới đáng cân nhắc.</p></div>
        <div className="row-gap">
          <label className="check-row"><input type="checkbox" checked={onlyDiff} onChange={(e) => setOnlyDiff(e.target.checked)} /> Chỉ hiện khác biệt</label>
          <button className="btn btn-ghost" onClick={clearCompare}>Xóa tất cả</button>
        </div>
      </div>

      <section className="verdict" aria-label="Kết luận so sánh">
        <h2>Kết luận nhanh</h2>
        <ul className="tick-list">{verdict(products).map((v) => <li key={v}><Icon d={I.check} size={16} />{v}</li>)}</ul>
      </section>

      <div className="compare-scroll">
        <table className="compare-table">
          <thead>
            <tr>
              <th scope="col"><span className="sr-only">Tiêu chí</span></th>
              {products.map((p) => (
                <th key={String(p.id)} scope="col">
                  <button className="compare-remove" aria-label={`Bỏ ${p.name} khỏi so sánh`} onClick={() => toggleCompare(p)}><Icon d={I.x} size={15} /></button>
                  <Link to={`/product/${p.slug}`} className="compare-head">
                    {p.imageUrl && <img src={p.imageUrl} alt={p.name} />}
                    <span>{p.brand}</span><strong>{p.name}</strong>
                  </Link>
                  {p.reason && <p className="p-reason">{p.reason}</p>}
                  <Price value={p.price} compareAt={p.compareAtPrice} />
                  <p className="p-stock">{stockText(p.stock)}{p.reviewCount > 0 ? ` · ${p.rating.toFixed(1)}★ (${p.reviewCount})` : ''}</p>
                  <button className="btn btn-lime btn-block" disabled={p.stock <= 0 || busyId === String(p.id)}
                    onClick={async () => {
                      const v = p.variants.find((x) => x.stock > 0) || p.variants[0];
                      if (!v) { toast('Mở trang chi tiết để chọn phiên bản.', 'err'); return; }
                      setBusyId(String(p.id));
                      try { await addToCart(v.id); } catch (e: any) { toast(e.message, 'err'); } finally { setBusyId(''); }
                    }}>
                    {p.stock <= 0 ? 'Hết hàng' : 'Thêm vào giỏ'}
                  </button>
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            <tr><th scope="row">Hợp với ai</th>{products.map((p) => <td key={String(p.id)}>{p.suitableFor.join('; ') || '—'}</td>)}</tr>
            <tr><th scope="row">Bảo hành / nguồn hàng</th>{products.map((p) => <td key={String(p.id)}>{p.warrantyMonths ? `${p.warrantyMonths} tháng` : 'Theo hãng'}{p.authenticity ? ` · ${p.authenticity}` : ''}</td>)}</tr>
            {rows.map((r) => (
              <tr key={r.key} className={r.differs ? 'diff' : ''}>
                <th scope="row">{r.label}</th>
                {r.values.map((v, i) => <td key={i}>{v}</td>)}
              </tr>
            ))}
            {rows.length === 0 && <tr><td colSpan={products.length + 1} className="muted">Các món này giống nhau ở mọi thông số đã chuẩn hóa — hãy quyết định theo giá, bảo hành và cảm giác cầm/gõ.</td></tr>}
          </tbody>
        </table>
      </div>
    </div></div>
  );
}
