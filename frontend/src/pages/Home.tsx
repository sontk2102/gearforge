import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api, qs } from '../shared/api';
import { CATEGORY_LABELS, fmtVND, normCategory, normFlashSale, normProduct, unwrapList } from '../shared/lib';
import type { Category } from '../shared/types';
import { EmptyState, ErrorState, I, Icon, Price, ProductCard, SkeletonGrid, useCountdown } from '../shared/ui';

const NEEDS = [
  { key: 'fps', title: 'Chơi FPS', desc: 'Chuột nhẹ, cảm biến chuẩn, màn hình tần số quét cao.', to: '/catalog?category=mouse&q=fps', tag: '01' },
  { key: 'moba', title: 'Chơi MOBA', desc: 'Phím phản hồi nhanh, chuột nhiều nút phụ vừa tay.', to: '/catalog?category=keyboard&q=moba', tag: '02' },
  { key: 'work', title: 'Làm việc + chơi', desc: 'Gõ êm ban ngày, chơi game buổi tối, không mỏi cổ tay.', to: '/catalog?q=làm việc', tag: '03' },
  { key: 'small', title: 'Bàn nhỏ', desc: 'Phím 65–75%, lót chuột gọn, tối ưu từng centimet.', to: '/catalog?category=keyboard&spec.layout=75%25', tag: '04' },
  { key: 'budget', title: 'Theo ngân sách', desc: 'Dưới 500k, dưới 1 triệu… lọc theo đúng số tiền bạn có.', to: '/catalog?max_price=1000000&sort=price_asc', tag: '05' },
  { key: 'setup', title: 'Build cả setup', desc: 'Trả lời 3 bước ngắn, nhận combo kèm lý do chọn từng món.', to: '/setup', tag: '06' },
];

export default function Home() {
  const flashQ = useQuery({ queryKey: ['flash-current'], retry: false, queryFn: async () => normFlashSale(await api('/flash-sales/current')) });
  const bestQ = useQuery({
    queryKey: ['home-best'], retry: 1,
    queryFn: async () => unwrapList(await api(`/products${qs({ sort: 'best_selling', page_size: 8 })}`)).map(normProduct),
  });
  const catQ = useQuery({
    queryKey: ['categories'], staleTime: 5 * 60_000,
    queryFn: async () => unwrapList(await api('/categories')).map(normCategory),
  });
  const flash = flashQ.data;
  const countdown = useCountdown(flash?.endsAt);
  const categories: Category[] = catQ.data?.length ? catQ.data : Object.entries(CATEGORY_LABELS).map(([slug, name]) => ({ slug, name, raw: {} }));

  return (
    <div className="home">
      <section className="hero wrap">
        <div className="hero-copy">
          <p className="eyebrow"><span className="eyebrow-line" /> Xưởng gear cho người chơi thật</p>
          <h1>Tìm đúng món gear<br />trong <span className="hl">vài chục giây</span>,<br />không lạc giữa thông số.</h1>
          <p className="hero-sub">Đã biết món cần mua? Gõ vào ô tìm kiếm phía trên. Chưa biết chọn gì? Đi theo nhu cầu bên dưới — mỗi sản phẩm đều ghi rõ hợp với ai, giá cuối và còn bao nhiêu hàng.</p>
          <div className="row-gap">
            <Link to="/setup" className="btn btn-lime btn-lg">Build setup của tôi <Icon d={I.arrowR} size={18} /></Link>
            <Link to="/catalog" className="btn btn-outline-light btn-lg">Xem tất cả sản phẩm</Link>
          </div>
          <ul className="hero-trust">
            <li><Icon d={I.shield} size={17} /> Chính hãng / xách tay ghi rõ</li>
            <li><Icon d={I.truck} size={17} /> Phí giao hiện sớm trong giỏ</li>
            <li><Icon d={I.check} size={17} /> Đổi trả 7 ngày lỗi NSX</li>
          </ul>
        </div>
        <div className="hero-visual" aria-hidden="true">
          <img src="/images/mouse-1.jpg" alt="" onError={(e) => { (e.target as HTMLImageElement).style.display = 'none'; }} />
          <div className="hero-spec-card">
            <span>Đo thật, ghi thật</span>
            <strong>Trọng lượng · Kiểu cầm · Độ ồn</strong>
            <small>Thông số được diễn giải thành lợi ích, không copy nguyên văn của hãng.</small>
          </div>
        </div>
      </section>

      <section className="wrap section-dark">
        <div className="section-head"><h2>Bạn đang cần gì?</h2><p>Sáu lối vào theo tình huống — bấm là tới danh sách đã lọc sẵn.</p></div>
        <div className="need-grid">
          {NEEDS.map((n) => (
            <Link key={n.key} to={n.to} className="need-card">
              <span className="need-tag">{n.tag}</span>
              <h3>{n.title}</h3><p>{n.desc}</p>
              <span className="need-go">Xem gợi ý <Icon d={I.arrowR} size={16} /></span>
            </Link>
          ))}
        </div>
      </section>

      {flash && flash.items.length > 0 && (
        <section className="wrap section-dark" aria-label="Flash sale">
          <div className="flash-head">
            <h2><Icon d={I.zap} size={24} /> Flash sale</h2>
            {flash.endsAt && <p className="flash-count">Kết thúc sau <strong aria-live="off">{countdown}</strong></p>}
            <p className="flash-note">Giá sale theo giờ máy chủ, hết quota là về giá thường. Voucher không áp chồng lên món flash sale.</p>
          </div>
          <div className="flash-grid">
            {flash.items.slice(0, 4).map((f) => (
              <article key={String(f.product.id)} className="flash-card">
                <Link to={`/product/${f.product.slug}`} className="flash-media">
                  {f.product.imageUrl && <img src={f.product.imageUrl} alt={f.product.name} loading="lazy" />}
                </Link>
                <Link className="p-name" to={`/product/${f.product.slug}`}>{f.product.name}</Link>
                <Price value={f.salePrice} compareAt={f.product.compareAtPrice ?? f.product.price} />
                {f.quota != null && (
                  <>
                    <div className="quota-bar" role="progressbar" aria-valuenow={f.sold ?? 0} aria-valuemax={f.quota} aria-label={`Đã bán ${f.sold ?? 0} trên ${f.quota}`}>
                      <span style={{ width: `${Math.min(100, ((f.sold ?? 0) / Math.max(1, f.quota)) * 100)}%` }} />
                    </div>
                    <small>Đã bán {f.sold ?? 0}/{f.quota} suất sale</small>
                  </>
                )}
              </article>
            ))}
          </div>
        </section>
      )}

      <section className="wrap section-dark">
        <div className="section-head row-between">
          <div><h2>Bán chạy nhất</h2><p>Xếp theo số đơn đã giao thật, không phải hàng tồn cần xả.</p></div>
          <Link to="/catalog?sort=best_selling" className="link-arrow">Xem tất cả <Icon d={I.arrowR} size={16} /></Link>
        </div>
        {bestQ.isLoading ? <SkeletonGrid n={4} /> : bestQ.isError ? (
          <ErrorState message={(bestQ.error as Error).message} onRetry={() => bestQ.refetch()} />
        ) : bestQ.data?.length ? (
          <div className="grid-products">{bestQ.data.slice(0, 8).map((p) => <ProductCard key={String(p.id)} p={p} dark />)}</div>
        ) : (
          <EmptyState title="Chưa có sản phẩm bán chạy" hint="Danh mục đang được cập nhật. Bạn vẫn có thể build setup theo ngân sách." action={<Link className="btn btn-lime" to="/setup">Build setup</Link>} />
        )}
      </section>

      <section className="wrap section-dark">
        <div className="section-head"><h2>Danh mục</h2><p>Sáu ngành hàng, lọc theo cách bạn ra quyết định: cân nặng, layout, độ ồn, kích thước…</p></div>
        <div className="cat-grid">
          {categories.map((c) => (
            <Link key={c.slug} to={`/catalog?category=${c.slug}`} className="cat-card">
              <img src={c.imageUrl || `/images/${c.slug}-1.jpg`} alt="" loading="lazy"
                onError={(e) => { (e.target as HTMLImageElement).style.display = 'none'; }} />
              <span className="cat-card-body">
                <strong>{c.name}</strong>
                {c.productCount != null && <small>{c.productCount} sản phẩm</small>}
                <span className="need-go">Lọc theo thông số <Icon d={I.arrowR} size={15} /></span>
              </span>
            </Link>
          ))}
        </div>
        <p className="home-price-note">Mọi giá hiển thị là giá cuối tại thời điểm xem, đã gồm khuyến mãi đang chạy. Tổng tiền chính xác do máy chủ tính lại khi đặt hàng — ví dụ món {fmtVND(890000)} sẽ không “nở” thêm phí ẩn ở bước cuối.</p>
      </section>
    </div>
  );
}
