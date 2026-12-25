import { useEffect, useState } from 'react';
import { Drop, Photo } from '../../../kit/ui';
import { useApi } from '../../../shared/api';
import { fmtMoney, fmtQty, normalize } from '../../../shared/format';
import type { Sellable, StockRow } from '../../../shared/types.gen';
import { sellable } from '../../sales/api';
import { stock } from '../api';

// `sale`: shows what is free to sell and its price instead of the stock and its cost. `plain`: only the name and the price, for a shop that keeps no stock here.
type Item = StockRow | Sellable;
export function ItemPicker({ onPick, warehouseId, exclude = [], sale, plain, hint = 'Tìm hàng để thêm vào phiếu' }: { onPick: (item: Item) => void; warehouseId: string; exclude?: string[]; sale?: boolean; plain?: boolean; hint?: string }) {
  const [q, setQ] = useState('');
    const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const { data: all } = useApi<Item[]>(sale ? sellable(warehouseId) : stock({ warehouse: warehouseId }));
  const words = normalize(q.trim());
  const items = (all ?? []).filter((i) => !exclude.includes(i.id) && (!words || normalize(i.code + ' ' + i.name).includes(words))).slice(0, 12);
  useEffect(() => setActive(0), [q, exclude.join()]);
  const pick = (item: Item) => { onPick(item); setQ(''); setOpen(false); };
  return <div className="picker">
    <input value={q} placeholder={hint + (window.matchMedia('(hover: hover)').matches ? ' (F3)' : '')} aria-label="Thêm hàng vào phiếu" id="item-picker"
      onFocus={() => setOpen(true)} onBlur={() => setTimeout(() => setOpen(false), 150)}
      onChange={(e) => { setQ(e.target.value); setOpen(true); }}
      onKeyDown={(e) => {
        if (e.key === 'ArrowDown') { e.preventDefault(); setActive((a) => Math.min(a + 1, items.length - 1)); }
        if (e.key === 'ArrowUp') { e.preventDefault(); setActive((a) => Math.max(a - 1, 0)); }
        const item = items[active]; if (e.key === 'Enter' && item) { e.preventDefault(); pick(item); }
      }} />
    {open && items.length > 0 && <Drop as="ul" className={plain ? 'picker-list' : 'picker-list with-photo'} role="listbox">
      {items.map((i, idx) => <li key={i.id} role="option" aria-selected={idx === active} className={idx === active ? 'active' : ''}
        onMouseDown={(e) => { e.preventDefault(); pick(i); }}>
        {!plain && <Photo item={i} />}<span>{!plain && <b>{i.code}</b>} {i.name}</span>
        {plain ? 'price' in i && <span className="muted"><b>{fmtMoney(i.price)}</b> / {i.unit}</span> : 'available' in i ? <span className="muted">Bán được <b className={i.available <= 0 ? 'text-danger' : ''}>{fmtQty(i.available)}</b> {i.unit} · {fmtMoney(i.price)}</span>
          : <span className="muted">Tồn {fmtQty(i.qty)} {i.unit} · Vốn {fmtMoney(i.cost)}</span>}
      </li>)}
    </Drop>}
  </div>;
}
