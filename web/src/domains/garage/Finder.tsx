// One box on every page: a few digits of a plate, a phone number, a part name, or a part code read by a scanner.
import { Fragment, useEffect, useRef, useState } from 'react';
import { Icon } from '../../kit/icons';
import { Drop } from '../../kit/ui';
import { read } from '../../shared/api';
import { fmtMoney, fmtQty } from '../../shared/format';
import { navigate } from '../../shared/router';
import type { Found, FoundCustomer, FoundJob, FoundPart, FoundVehicle } from '../../shared/types.gen';
import { search } from './api';
import { PartTile, Plate } from './drawings';
import { STAGES } from './labels';

const GROUPS = [['jobs', 'Phiếu sửa', '/phieu-sua'], ['vehicles', 'Xe', '/xe'], ['parts', 'Phụ tùng', '/phu-tung'], ['customers', 'Khách', '/khach-hang']] as const;
type Kind = (typeof GROUPS)[number][0];
interface Row { k: Kind; id: string; label: string; to: string }
function Answer({ k, id, found }: { k: Kind; id: string; found: Found }) {
  const one = <T extends { id: string }>(list: T[]) => list.find((r) => r.id === id);
  if (k === 'parts') { const r: FoundPart | undefined = one(found.parts); return r && <><PartTile category={r.category} size={38} /><span><b>{r.name}</b><small>{r.code}{r.shelf && ` · kệ ${r.shelf}`} · còn {fmtQty(r.available)} {r.unit}</small></span><em>{fmtMoney(r.price)}</em></>; }
  if (k === 'customers') { const r: FoundCustomer | undefined = one(found.customers); return r && <span><b>{r.name}</b><small>{r.phone}</small></span>; }
  if (k === 'jobs') { const r: FoundJob | undefined = one(found.jobs); return r && <><Plate plate={r.plate} color={r.plate_color} /><span><b>{r.number}</b><small>{r.vehicle_name}</small></span>{!['delivered', 'cancelled'].includes(r.status) && <em>{STAGES[r.status]}</em>}</>; }
  const r: FoundVehicle | undefined = one(found.vehicles); return r && <><Plate plate={r.plate} color={r.plate_color} /><span><b>{r.name}</b><small>{`${r.customer_name} · ${r.customer_phone}`}</small></span>{r.inside && <em>trong xưởng</em>}</>;
}
export default function Finder({ people }: { people: boolean }) {
  const [q, setQ] = useState(''); const [found, setFound] = useState<Found | null>(null); const [open, setOpen] = useState(false); const [active, setActive] = useState(0); const box = useRef<HTMLDivElement>(null); const asked = useRef(0);
  const input = () => box.current?.querySelector('input');
  const rowsOf = (all: Found | null) => all ? GROUPS.filter(([k]) => k !== 'customers' || people).flatMap(([k, label, to]) => all[k].map((r): Row => ({ k, id: r.id, label, to: `${to}?open=${r.id}` }))) : []; const rows = rowsOf(found);
  const ask = async (text: string) => { const n = ++asked.current; const out = await read(search(text)).catch(() => null); if (n === asked.current && out) { setFound(out); setActive(0); } return out; };
  useEffect(() => { if (q.trim().length < 2) { asked.current += 1; setFound(null); return undefined; } const t = setTimeout(() => ask(q), 120); return () => clearTimeout(t); }, [q]);
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === '/' && !/INPUT|TEXTAREA|SELECT/.test(document.activeElement?.tagName ?? '') && !document.body.classList.contains('modal-open')) { e.preventDefault(); input()?.focus(); } }; const away = (e: MouseEvent) => { if (!box.current?.contains(e.target as Node)) setOpen(false); };
    window.addEventListener('keydown', onKey); document.addEventListener('mousedown', away); return () => { window.removeEventListener('keydown', onKey); document.removeEventListener('mousedown', away); };
  }, []);
  const go = (row: Row | undefined) => { if (!row) return; setOpen(false); setQ(''); setFound(null); input()?.blur(); navigate(row.to); };
  // A scanner types faster than the list can load, so Enter asks again and opens the first answer.
  const enter = async () => { if (rows[active] && open) { go(rows[active]); return; } go(rowsOf(await ask(q))[0]); };
  return <div className="finder" ref={box} role="search"><Icon name="search" size={18} /><input value={q} placeholder="Tìm biển số, SĐT, phụ tùng, số phiếu" aria-label="Tìm nhanh" onFocus={() => setOpen(true)} onChange={(e) => { setQ(e.target.value); setOpen(true); }} onKeyDown={(e) => {
    if (e.key === 'ArrowDown') { e.preventDefault(); setActive((a) => Math.min(a + 1, rows.length - 1)); } if (e.key === 'ArrowUp') { e.preventDefault(); setActive((a) => Math.max(a - 1, 0)); } if (e.key === 'Enter') { e.preventDefault(); void enter(); } if (e.key === 'Escape') { setOpen(false); e.currentTarget.blur(); }
  }} /><kbd>/</kbd>
    {open && found && <Drop className="finder-list">{rows.map((x, i) => <Fragment key={x.k + x.id}>{x.label !== rows[i - 1]?.label && <p>{x.label}</p>}<button type="button" className={i === active ? 'active' : ''} onMouseEnter={() => setActive(i)} onClick={() => go(x)}><Answer k={x.k} id={x.id} found={found} /></button></Fragment>)}{!rows.length && <p className="nothing">Không tìm thấy “{q}”.</p>}</Drop>}</div>;
}
