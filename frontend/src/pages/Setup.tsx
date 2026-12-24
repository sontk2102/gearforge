import { useMemo, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useMutation } from '@tanstack/react-query';
import { api } from '../shared/api';
import { fmtVND, normProduct, unwrapList, unwrapObj } from '../shared/lib';
import { EmptyState, I, Icon, Price } from '../shared/ui';
import { useStore } from '../app/store';
import type { Product } from '../shared/types';

interface SetupItem { product: Product; reason: string; alternatives: Product[]; selected: boolean; category: string }

const GAMES = [
  { value: 'fps', label: 'FPS', desc: 'Valorant, CS2, Apex…' },
  { value: 'moba', label: 'MOBA', desc: 'LoL, Dota 2…' },
  { value: 'work', label: 'Làm việc + chơi', desc: 'Gõ nhiều, chơi buổi tối' },
  { value: 'mixed', label: 'Chơi đủ thể loại', desc: 'Không cố định một game' },
];
const PLATFORMS = [{ value: 'pc', label: 'PC' }, { value: 'laptop', label: 'Laptop' }, { value: 'console', label: 'Console' }];
const BUDGETS = [2000000, 3500000, 5000000, 8000000, 12000000];
const OWNED = [
  { value: 'mouse', label: 'Chuột' }, { value: 'keyboard', label: 'Bàn phím' }, { value: 'headset', label: 'Tai nghe' },
  { value: 'monitor', label: 'Màn hình' }, { value: 'chair', label: 'Ghế' }, { value: 'mousepad', label: 'Lót chuột' },
];
const PRIORITIES = [
  { value: 'performance', label: 'Hiệu năng thi đấu' }, { value: 'comfort', label: 'Thoải mái lâu dài' },
  { value: 'quiet', label: 'Êm, không ồn' }, { value: 'compact', label: 'Gọn cho bàn nhỏ' }, { value: 'value', label: 'Ngon nhất trong tầm giá' },
];
const STYLES = [
  { value: 'minimal', label: 'Tối giản, ít đèn' }, { value: 'rgb', label: 'RGB nổi bật' },
  { value: 'white', label: 'Trắng sáng' }, { value: 'black', label: 'Đen than chì' },
];

function normSetup(data: any): { items: SetupItem[]; total?: number; warnings: string[] } {
  const o = unwrapObj(data);
  const list = unwrapList(o.items ? o : o.recommendations ? { items: o.recommendations } : data);
  const items = list.map((i: any) => {
    const product = normProduct(i);
    return {
      product,
      reason: String(i.reason || i.why || product.reason || ''),
      alternatives: unwrapList({ items: i.alternatives ?? i.alternative_products ?? [] }).map(normProduct),
      selected: true,
      category: product.categorySlug || String(i.category || ''),
    };
  });
  const warnings = [...(Array.isArray(o.warnings) ? o.warnings : []), ...(o.warning ? [o.warning] : [])].map(String);
  return { items, total: typeof o.total === 'number' ? o.total : undefined, warnings };
}

export default function SetupPage() {
  const { addToCart, toast } = useStore();
  const navigate = useNavigate();
  const [step, setStep] = useState(1);
  const [game, setGame] = useState('');
  const [platform, setPlatform] = useState('pc');
  const [budget, setBudget] = useState(5000000);
  const [owned, setOwned] = useState<string[]>([]);
  const [priorities, setPriorities] = useState<string[]>([]);
  const [style, setStyle] = useState('');
  const [items, setItems] = useState<SetupItem[]>([]);
  const [warnings, setWarnings] = useState<string[]>([]);
  const [adding, setAdding] = useState(false);

  const recommend = useMutation({
    mutationFn: async () => normSetup(await api('/setup-builder/recommend', {
      body: { game_type: game, game, platform, budget, owned_categories: owned, owned, priorities, style: style || undefined },
    })),
    onSuccess: (r) => { setItems(r.items); setWarnings(r.warnings); setStep(4); },
    onError: (e: any) => toast(e.message || 'Chưa tạo được gợi ý. Thử lại nhé.', 'err'),
  });

  const total = useMemo(() => items.filter((i) => i.selected).reduce((a, i) => a + i.product.price, 0), [items]);
  const over = total - budget;

  const toggleIn = (list: string[], set: (v: string[]) => void, v: string) =>
    set(list.includes(v) ? list.filter((x) => x !== v) : [...list, v]);

  const swap = (idx: number, alt: Product) =>
    setItems((cur) => cur.map((it, i) => i === idx
      ? { ...it, product: alt, reason: alt.reason || it.reason, alternatives: [it.product, ...it.alternatives.filter((a) => a.id !== alt.id)] }
      : it));

  const addAll = async () => {
    const chosen = items.filter((i) => i.selected && i.product.stock > 0);
    if (!chosen.length) { toast('Chưa chọn món nào còn hàng để thêm.', 'err'); return; }
    setAdding(true);
    let ok = 0;
    for (const it of chosen) {
      const v = it.product.variants.find((x) => x.stock > 0) || it.product.variants[0];
      if (!v) continue;
      try { await addToCart(v.id); ok++; } catch { /* báo tổng ở cuối */ }
    }
    setAdding(false);
    if (ok) { toast(`Đã thêm ${ok}/${chosen.length} món vào giỏ.`); navigate('/cart'); }
    else toast('Không thêm được món nào — kiểm tra lại tồn kho.', 'err');
  };

  return (
    <div className="setup-page">
      <div className="wrap">
        <p className="eyebrow"><span className="eyebrow-line" /> Build Your Setup</p>
        <h1>Combo đúng nhu cầu, trong ngân sách.</h1>
        <p className="setup-sub">Tối đa 3 bước. Mỗi món đều có lý do chọn, thay được bằng lựa chọn khác, và mua từng phần cũng được — không ép mua cả bộ.</p>

        <ol className="stepper" aria-label="Tiến trình">
          {['Game & nền tảng', 'Ngân sách & ưu tiên', 'Phong cách', 'Kết quả'].map((label, i) => (
            <li key={label} className={step === i + 1 ? 'on' : step > i + 1 ? 'done' : ''} aria-current={step === i + 1 ? 'step' : undefined}>
              <span>{i + 1}</span>{label}
            </li>
          ))}
        </ol>

        {step === 1 && (
          <section className="setup-card">
            <h2>Bạn chơi gì là chính?</h2>
            <div className="option-grid" role="group" aria-label="Thể loại game">
              {GAMES.map((g) => (
                <button key={g.value} className={`option-card ${game === g.value ? 'on' : ''}`} aria-pressed={game === g.value} onClick={() => setGame(g.value)}>
                  <strong>{g.label}</strong><small>{g.desc}</small>
                </button>
              ))}
            </div>
            <h3 className="setup-h3">Nền tảng</h3>
            <div className="chip-wrap">
              {PLATFORMS.map((p) => <button key={p.value} className={`chip-btn dark ${platform === p.value ? 'on' : ''}`} aria-pressed={platform === p.value} onClick={() => setPlatform(p.value)}>{p.label}</button>)}
            </div>
            <div className="row-gap setup-nav">
              <button className="btn btn-lime btn-lg" disabled={!game || recommend.isPending} onClick={() => recommend.mutate()}>
                {recommend.isPending ? 'Đang gợi ý…' : 'Xem gợi ý ngay'}
              </button>
              <button className="btn btn-outline-light btn-lg" disabled={!game} onClick={() => setStep(2)}>Tiếp: ngân sách <Icon d={I.arrowR} size={17} /></button>
            </div>
            {!game && <p className="muted-light">Chọn thể loại game để tiếp tục.</p>}
          </section>
        )}

        {step === 2 && (
          <section className="setup-card">
            <h2>Ngân sách và những gì bạn đã có</h2>
            <span className="field-label light">Ngân sách tối đa: <strong>{fmtVND(budget)}</strong></span>
            <div className="chip-wrap">
              {BUDGETS.map((b) => <button key={b} className={`chip-btn dark ${budget === b ? 'on' : ''}`} aria-pressed={budget === b} onClick={() => setBudget(b)}>{fmtVND(b)}</button>)}
            </div>
            <input className="budget-range" type="range" min={1000000} max={15000000} step={250000} value={budget}
              aria-label="Ngân sách tối đa" onChange={(e) => setBudget(Number(e.target.value))} />
            <h3 className="setup-h3">Đã có sẵn (không cần mua lại)</h3>
            <div className="chip-wrap">
              {OWNED.map((o) => <button key={o.value} className={`chip-btn dark ${owned.includes(o.value) ? 'on' : ''}`} aria-pressed={owned.includes(o.value)} onClick={() => toggleIn(owned, setOwned, o.value)}>{o.label}</button>)}
            </div>
            <h3 className="setup-h3">Ưu tiên của bạn</h3>
            <div className="chip-wrap">
              {PRIORITIES.map((p) => <button key={p.value} className={`chip-btn dark ${priorities.includes(p.value) ? 'on' : ''}`} aria-pressed={priorities.includes(p.value)} onClick={() => toggleIn(priorities, setPriorities, p.value)}>{p.label}</button>)}
            </div>
            <div className="row-gap setup-nav">
              <button className="btn btn-ghost-light" onClick={() => setStep(1)}>Quay lại</button>
              <button className="btn btn-outline-light btn-lg" onClick={() => setStep(3)}>Tiếp: phong cách</button>
              <button className="btn btn-lime btn-lg" disabled={recommend.isPending} onClick={() => recommend.mutate()}>
                {recommend.isPending ? 'Đang gợi ý…' : 'Xem gợi ý luôn'}
              </button>
            </div>
          </section>
        )}

        {step === 3 && (
          <section className="setup-card">
            <h2>Phong cách bàn của bạn <small className="muted-light">(bỏ qua được)</small></h2>
            <div className="option-grid">
              {STYLES.map((s) => (
                <button key={s.value} className={`option-card ${style === s.value ? 'on' : ''}`} aria-pressed={style === s.value}
                  onClick={() => setStyle(style === s.value ? '' : s.value)}><strong>{s.label}</strong></button>
              ))}
            </div>
            <div className="row-gap setup-nav">
              <button className="btn btn-ghost-light" onClick={() => setStep(2)}>Quay lại</button>
              <button className="btn btn-lime btn-lg" disabled={recommend.isPending} onClick={() => recommend.mutate()}>
                {recommend.isPending ? 'Đang gợi ý…' : style ? 'Tạo combo' : 'Bỏ qua, tạo combo luôn'}
              </button>
            </div>
          </section>
        )}

        {step === 4 && (
          <section aria-label="Kết quả gợi ý setup">
            {items.length === 0 ? (
              <div className="setup-card">
                <EmptyState title="Chưa có combo khớp ngân sách này"
                  hint="Thử tăng ngân sách hoặc bỏ bớt thiết bị đã có để hệ thống có thêm lựa chọn."
                  action={<button className="btn btn-lime" onClick={() => setStep(2)}>Chỉnh ngân sách</button>} />
              </div>
            ) : (
              <>
                <div className={`setup-total ${over > 0 ? 'over' : ''}`}>
                  <div>
                    <span>Tổng các món đã chọn</span>
                    <strong>{fmtVND(total)}</strong>
                    <small>{over > 0
                      ? `Vượt ngân sách ${fmtVND(over)} — bỏ chọn món chưa cần, hoặc thay món đắt nhất bằng lựa chọn rẻ hơn bên dưới.`
                      : `Còn dư ${fmtVND(budget - total)} so với ngân sách ${fmtVND(budget)}.`}</small>
                  </div>
                  <button className="btn btn-lime btn-lg" disabled={adding} onClick={addAll}>
                    {adding ? 'Đang thêm…' : 'Thêm tất cả đã chọn vào giỏ'}
                  </button>
                </div>
                {warnings.map((w) => <p key={w} className="setup-warning" role="alert">{w}</p>)}
                <div className="setup-items">
                  {items.map((it, idx) => (
                    <article key={`${it.category}-${it.product.id}`} className={`setup-item ${it.selected ? '' : 'off'}`}>
                      <label className="setup-check">
                        <input type="checkbox" checked={it.selected}
                          onChange={(e) => setItems((cur) => cur.map((x, i) => (i === idx ? { ...x, selected: e.target.checked } : x)))} />
                        <span className="sr-only">Chọn mua {it.product.name}</span>
                      </label>
                      <Link to={`/product/${it.product.slug}`} className="setup-media">
                        {it.product.imageUrl && <img src={it.product.imageUrl} alt={it.product.name} loading="lazy" />}
                      </Link>
                      <div className="setup-item-body">
                        <span className="p-brand">{it.product.categoryName} · {it.product.brand}</span>
                        <Link className="p-name" to={`/product/${it.product.slug}`}>{it.product.name}</Link>
                        {it.reason && <p className="setup-reason"><Icon d={I.check} size={15} /> {it.reason}</p>}
                        <p className="p-stock">{it.product.stock > 0 ? `Còn ${it.product.stock}` : 'Hết hàng — hãy thay món khác'}</p>
                        {it.alternatives.length > 0 && (
                          <div className="alt-row">
                            <span>Thay bằng:</span>
                            {it.alternatives.slice(0, 3).map((alt) => (
                              <button key={String(alt.id)} className="chip-btn dark" onClick={() => swap(idx, alt)}>
                                {alt.name} · {fmtVND(alt.price)}
                              </button>
                            ))}
                          </div>
                        )}
                      </div>
                      <Price value={it.product.price} compareAt={it.product.compareAtPrice} />
                    </article>
                  ))}
                </div>
                <div className="row-gap setup-nav">
                  <button className="btn btn-ghost-light" onClick={() => setStep(1)}>Làm lại từ đầu</button>
                  <Link className="btn btn-outline-light" to="/catalog">Tự chọn từng món</Link>
                </div>
              </>
            )}
          </section>
        )}
      </div>
    </div>
  );
}
