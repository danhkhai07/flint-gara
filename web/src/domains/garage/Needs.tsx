// What to buy today. Vehicles standing still because a part is missing come first, then parts running low.
import { useState, type MouseEvent } from 'react';
import { ago, Lead, List } from '../../kit/list';
import { PageHead, type PageProps } from '../../kit/ui';
import { download, useApi } from '../../shared/api';
import { fmtMoney, fmtQty, qtyStep } from '../../shared/format';
import { Link, navigate } from '../../shared/router';
import { can } from '../../shared/session';
import type { Need } from '../../shared/types.gen';
import { warehouses as warehouseList } from '../inventory/api';
import { suppliers as supplierList } from '../purchasing/api';
import { needs, needsCsv, orderNeeds } from './api';
import { Failure, useWrite } from './bits';
import { PartTile, Plate } from './drawings';

/** What someone decided about one part before the order is made. */
interface Order { on: boolean; qty: number | string; supplier_id: string }
export default function Needs({ toast }: PageProps) {
  const { data, error, reload } = useApi(needs); const { data: suppliers } = useApi(can('stock') ? supplierList : null); const { data: warehouses } = useApi(warehouseList); const [edit, setEdit] = useState<Record<string, Partial<Order>>>({}); const [busy, failed, run] = useWrite(toast); const [wh, setWh] = useState('');
  const of = (n: Need): Order => ({ on: n.jobs.length > 0 || Boolean(n.supplier_id), qty: n.buy, supplier_id: n.supplier_id, ...edit[n.id] }); const set = (id: string, v: Partial<Order>) => setEdit((e) => ({ ...e, [id]: { ...e[id], ...v } })); const rows = data ?? []; const chosen = rows.filter((n) => of(n).on && Number(of(n).qty) > 0); const makers = new Set(chosen.map((n) => of(n).supplier_id).filter(Boolean)); const lost = chosen.filter((n) => !of(n).supplier_id).length;
  async function order() { const out = await run(() => orderNeeds({ warehouse_id: wh, lines: chosen.map((n) => ({ item_id: n.id, qty: Number(of(n).qty), supplier_id: of(n).supplier_id, unit_cost: n.cost })) }), (d) => `Đã lập ${d.length} phiếu nhập tạm.`); if (out) { setEdit({}); reload(); const [one, ...others] = out; navigate('/nhap-hang' + (one && !others.length ? '?open=' + one.id : '')); } }
  const write = can('stock'); const stores = (warehouses ?? []).filter((w) => w.active); const stop = (e: MouseEvent) => e.stopPropagation();
  return <><PageHead title="Cần nhập" sub={data && (rows.length ? `${rows.length} phụ tùng, ${rows.filter((n) => n.jobs.length).length} mã đang có xe chờ` : '')}>{can('stock&cost') && rows.length > 0 && <button className="button" onClick={() => void download(needsCsv, 'can-nhap.csv')}>Xuất Excel</button>}</PageHead><Failure>{failed}</Failure>
    <List name="l-need" rows={data && rows} error={error} columns={[
      write && { key: 'on', title: '', at: 'more', width: 44, cell: (n) => <input type="checkbox" aria-label={'Đặt ' + n.name} checked={of(n).on} onChange={(e) => set(n.id, { on: e.target.checked })} /> },
      { key: 'part', title: 'Phụ tùng', at: 'main', cell: (n) => <div className="with-tile"><PartTile category={n.category} size={42} /><Lead title={<Link to={'/phu-tung?open=' + n.id}>{n.name}</Link>} sub={`${n.code} · ${n.available < 0 ? 'thiếu' : 'còn'} ${fmtQty(Math.abs(n.available))} ${n.unit}${n.min_stock ? `, mức nhắc ${fmtQty(n.min_stock)}` : ''}${n.incoming ? `, đang đặt ${fmtQty(n.incoming)}` : ''}`} /></div> },
      { key: 'jobs', title: 'Xe đang chờ', at: 'side', width: 190, cell: (n) => n.jobs.length ? <span className="plates">{n.jobs.map((j) => <Link key={j.id} to={'/phieu-sua?open=' + j.id} title={`${j.number}, thiếu ${fmtQty(j.short)}`}><Plate plate={j.plate} color={j.plate_color} /></Link>)}</span> : <span className="quiet">Dưới mức nhắc</span> },
      { key: 'from', title: 'Nhà cung cấp', at: 'sub', width: 250, cell: (n) => write ? <select aria-label={'Nhà cung cấp ' + n.name} value={of(n).supplier_id} onClick={stop} onChange={(e) => set(n.id, { supplier_id: e.target.value, on: true })}><option value="">Chọn nhà cung cấp</option>{suppliers?.filter((s) => s.active).map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}</select> : n.supplier_name },
      { key: 'cost', title: 'Giá nhập gần nhất', num: true, width: 150, cell: (n) => n.cost !== undefined && <>{fmtMoney(n.cost)}{n.bought_at && <small>{ago(n.bought_at)}</small>}</> },
      { key: 'qty', title: 'Đặt', num: true, at: 'end', width: 130, cell: (n) => write ? <input className="num-input" type="number" min="0" step={qtyStep()} aria-label={'Số lượng ' + n.name} value={of(n).qty} onChange={(e) => set(n.id, { qty: e.target.value, on: true })} /> : fmtQty(n.buy) },
    ]} none={{ icon: 'check', title: 'Kho đủ hàng', note: 'Không xe nào thiếu phụ tùng và chưa có mã nào xuống dưới mức nhắc nhập.' }} />
    {write && chosen.length > 0 && <div className="save-bar"><span>{chosen.length} mã, {makers.size} nhà cung cấp{can('cost') && <>, khoảng <b>{fmtMoney(chosen.reduce((s, n) => s + Number(of(n).qty) * n.cost, 0))}</b></>}{lost > 0 && <em className="text-danger">. {lost} mã chưa chọn nhà cung cấp</em>}</span>{stores.length > 1 && <select aria-label="Nhập vào kho" value={wh} onChange={(e) => setWh(e.target.value)}>{stores.map((w, i) => <option key={w.id} value={i ? w.id : ''}>{w.name}</option>)}</select>}<button className="button primary" disabled={busy || lost > 0} onClick={() => void order()}>Lập {makers.size || ''} phiếu nhập</button></div>}</>;
}
