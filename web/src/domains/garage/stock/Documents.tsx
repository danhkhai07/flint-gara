import { useEffect, useState } from 'react';
import { dateRange, type DateRange, type FilterField } from '../../../kit/filters';
import { Icon } from '../../../kit/icons';
import { byDay, clock, Lead, List, Money, State, type Column } from '../../../kit/list';
import { Drop, Empty, Field, Modal, MoneyInput, PageHead, type PageProps } from '../../../kit/ui';
import { read, useApi } from '../../../shared/api';
import { fmtDate, fmtDateTime, fmtMoney, fmtQty, normalize, qtyStep, toLocalInput } from '../../../shared/format';
import { Link, navigate } from '../../../shared/router';
import { can } from '../../../shared/session';
import type { DocumentRow, DocumentType, PartRow } from '../../../shared/types.gen';
import { cancelDocument, completeDocument, deleteDocument, documents, saveDocument, warehouses as warehouseList } from '../../inventory/api';
import { hasMoney, partyText, type FormDoc, type FormLine as KitLine } from '../../inventory/kit/Documents';
import { DOC_TYPES, reasonLabels, STATUS, statusTone } from '../../inventory/labels';
import { suppliers as supplierList } from '../../purchasing/api';
import { part, parts, stockDocument } from '../api';
import { Failure, useOpen, useWrite } from '../bits';
import { PartTile } from '../drawings';

export function DocumentDetail({ id, config, onClose, onChanged, toast }: PageProps & { id: string; onClose: () => void; onChanged: () => void }) {
  const { data: doc, error, reload } = useApi(stockDocument(id)); const [busy, err, run] = useWrite(toast);
  const reasons = reasonLabels(config);
  async function act(action: 'delete' | 'complete' | 'cancel', ask = '') {
    if (ask && !window.confirm(ask)) return;
    if (action === 'delete') { if (await run(() => deleteDocument(id), 'Đã xóa phiếu tạm.')) { onChanged(); onClose(); } return; }
    const ok = await run(() => action === 'complete' ? completeDocument(id) : cancelDocument(id), action === 'complete' ? 'Đã hoàn thành phiếu, tồn kho đã cập nhật.' : 'Đã hủy phiếu, tồn kho đã hoàn lại.');
    if (ok) { reload(); onChanged(); }
  }
  const t = DOC_TYPES[doc?.type ?? 'receipt'];
  return <Modal wide title={doc ? `${t.label} ${doc.number}` : 'Đang tải…'} onClose={onClose}
    footer={doc && <>
      <button className="button" onClick={() => window.print()}>In phiếu</button>
      {doc.status === 'draft' && can('stock') && <>
        <button className="button danger" disabled={busy} onClick={() => void act('delete', 'Xóa phiếu tạm này?')}>Xóa</button>
        <button className="button" onClick={() => navigate(`${t.path}/${doc.id}/sua`)}>Sửa</button>
        <button className="button primary" disabled={busy} onClick={() => void act('complete')}>Hoàn thành</button></>}
      {doc.status === 'completed' && can('stock') && <button className="button danger" disabled={busy}
        onClick={() => void act('cancel', `Hủy ${doc.number}? Tồn kho sẽ được hoàn lại như trước khi lập phiếu.${doc.job ? ` Phiếu sửa ${doc.job.number} trở về chưa xuất phần phụ tùng này.` : ''}`)}>Hủy phiếu</button>}
    </>}>
    {error && <p className="form-error">{error}</p>}
    {doc && <div className="printable">
      <div className="print-only print-head"><b>{config.brand.name}</b><h2>{t.label.toUpperCase()}</h2><p>Số: {doc.number} · Ngày {fmtDate(doc.occurred_at)}</p></div>
      <dl className="facts">
        <div><dt>Trạng thái</dt><dd><State tone={statusTone[doc.status]}>{STATUS[doc.status]}</State></dd></div>
        <div><dt>Thời gian</dt><dd>{fmtDateTime(doc.occurred_at)}</dd></div>
        <div><dt>{doc.type === 'transfer' ? 'Từ kho' : config.labels.warehouse}</dt><dd>{doc.warehouse_name}</dd></div>
        {doc.type === 'transfer' && <div><dt>Đến kho</dt><dd>{doc.to_warehouse_name}</dd></div>}
        {doc.supplier_name && <div><dt>{config.labels.supplier}</dt><dd><Link to={'/nha-cung-cap?open=' + doc.supplier_id}>{doc.supplier_code} · {doc.supplier_name}</Link></dd></div>}
        {doc.type === 'issue' && <div><dt>Lý do</dt><dd>{reasons[doc.reason]}</dd></div>}
        {doc.job && <div><dt>{config.labels.job}</dt><dd><Link to={'/phieu-sua?open=' + doc.job.id}>{doc.job.number}, <span className="tel">{doc.job.plate}</span></Link></dd></div>}
        {doc.ref && !doc.job && <div><dt>Số chứng từ gốc</dt><dd>{doc.ref}</dd></div>}
        {doc.note && <div className="wide"><dt>Ghi chú</dt><dd>{doc.note}</dd></div>}
      </dl>
      <div className="list-scroll"><table className="table compact fold detail">
        <thead><tr><th>#</th><th>Mã</th><th>Tên</th><th>ĐVT</th>
          {doc.type === 'count' ? <><th className="num">Tồn sổ sách</th><th className="num">Thực tế</th><th className="num">Chênh lệch</th></>
            : <th className="num">Số lượng</th>}
          {can('cost') && <><th className="num">{hasMoney(doc.type) ? 'Đơn giá' : 'Giá vốn'}</th><th className="num">Thành tiền</th></>}</tr></thead>
        <tbody>{doc.lines.map((l, i) => <tr key={l.id}><td className="muted desk">{i + 1}</td><td className="at-low"><b>{l.code}</b>{l.shelf && <small>kệ {l.shelf}</small>}</td><td className="at-main">{l.name}</td><td className="desk">{l.unit}</td>
          {doc.type === 'count' ? <><td className="num desk">{l.book_qty == null ? <span className="muted">{fmtQty(l.stock)}*</span> : fmtQty(l.book_qty)}</td>
            <td className="num desk">{fmtQty(l.actual_qty)}</td>
            <td className={'num at-side ' + (l.qty > 0 ? 'text-green' : l.qty < 0 ? 'text-danger' : '')}>{l.book_qty == null ? '—' : (l.qty > 0 ? '+' : '') + fmtQty(l.qty)}</td></>
            : <td className="num at-side">{fmtQty(l.qty)}<span className="phone"> {l.unit}</span></td>}
          {can('cost') && <><td className="num desk">{fmtMoney(l.unit_cost)}</td><td className="num at-end">{fmtMoney(Math.round(l.qty * l.unit_cost))}</td></>}</tr>)}</tbody>
      </table></div>
      {doc.type === 'count' && doc.status === 'draft' && <p className="muted small">* Tồn hiện tại, chênh lệch được chốt khi hoàn thành phiếu.</p>}
      <dl className="totals">
        {doc.type === 'receipt' && <><div><dt>Tổng tiền hàng</dt><dd>{fmtMoney(doc.subtotal)}</dd></div>
          <div><dt>Chiết khấu</dt><dd>{fmtMoney(doc.discount)}</dd></div></>}
        {(hasMoney(doc.type) || can('cost')) && <div className="strong"><dt>{doc.type === 'count' ? 'Giá trị chênh lệch' : hasMoney(doc.type) ? 'Cần trả' : 'Giá trị hàng'}</dt><dd>{fmtMoney(doc.total)}</dd></div>}
        {doc.type === 'receipt' && <div><dt>Đã trả NCC</dt><dd>{fmtMoney(doc.paid)}</dd></div>}
      </dl>
      <div className="print-only signatures"><div>Người lập</div><div>{doc.type === 'receipt' ? 'Người giao' : 'Người nhận'}</div><div>Thủ kho</div></div>
    </div>}
    <Failure>{err}</Failure>
  </Modal>;
}

export function DocumentList({ type, config, toast }: PageProps & { type: DocumentType }) {
  const t = DOC_TYPES[type];
  const [open, setOpen] = useOpen(t.path);
  const [q, setQ] = useState('');
  const [f, setF] = useState({ status: '', time: null as DateRange | null, warehouse: '', supplier: '', reason: '' });
  const { data: warehouses } = useApi(warehouseList);
  const { data: suppliers } = useApi(hasMoney(type) ? supplierList : null);
  const [from, to] = dateRange(f.time);
  const fields: FilterField<typeof f>[] = [
    { key: 'time', label: 'Thời gian', type: 'daterange' },
    { key: 'status', label: 'Trạng thái', type: 'segmented', options: [['draft', 'Phiếu tạm'], ['completed', 'Hoàn thành'], ['cancelled', 'Đã hủy']] },
    { key: 'warehouse', label: config.labels.warehouse, type: 'select', options: (warehouses ?? []).map((w) => [w.id, w.name]) },
  ];
  if (hasMoney(type)) fields.push({ key: 'supplier', label: config.labels.supplier, type: 'select', options: (suppliers ?? []).map((s) => [s.id, s.name]) });
  if (type === 'issue') fields.push({ key: 'reason', label: 'Lý do xuất', type: 'select', options: config.issueReasons.map((r) => [r.id, r.label]) });
  const { data, error, reload } = useApi(documents({ type, status: f.status, warehouse: f.warehouse, supplier: f.supplier, reason: f.reason, from, to, q }));
  const reasons = reasonLabels(config);
  const sum = (list: DocumentRow[]) => list.reduce((s, d) => s + (d.status === 'completed' ? d.total : 0), 0);
  const party: Column<DocumentRow> = { key: 'party', title: type === 'transfer' ? 'Từ kho, đến kho' : type === 'issue' ? 'Lý do' : type === 'count' ? config.labels.warehouse : config.labels.supplier, at: 'sub', cell: (d) => <span className="two">{partyText(d, reasons)}{type === 'issue' && d.ref && `, ${d.ref}`}</span> };
  return <>
    <PageHead title={t.short}>{can('stock') && <Link className="button primary" to={t.path + '/moi'}><Icon name="plus" size={17} />Tạo {t.label.toLowerCase()}</Link>}</PageHead>
    <List name="l-doc" rows={data?.map((d) => ({ ...d, dim: d.status === 'cancelled' }))} error={error} onOpen={(d) => setOpen(d.id)} group={byDay(can('cost') && type !== 'count' ? (list: DocumentRow[]) => fmtMoney(sum(list)) : undefined)}
      search={{ q, onQ: setQ, placeholder: 'Tìm số phiếu, ghi chú' + (hasMoney(type) ? ', nhà cung cấp' : ''), values: f, onChange: setF, fields }}
      columns={[{ key: 'no', title: 'Phiếu', at: 'main', width: '30%', cell: (d) => <Lead title={d.number} sub={[clock(d.occurred_at), d.note].filter(Boolean).join(' · ')} /> }, party, type !== 'transfer' && type !== 'count' && { key: 'wh', title: config.labels.warehouse, width: 160, cell: (d) => <span className="quiet">{d.warehouse_name}</span> }, { key: 'n', title: 'Số mã', num: true, width: 90, cell: (d) => d.line_count },
        { key: 'state', title: 'Trạng thái', at: 'side', width: 150, cell: (d) => <State tone={statusTone[d.status]}>{STATUS[d.status]}</State> }, can('cost') && { key: 'total', title: type === 'count' ? 'Chênh lệch' : 'Giá trị', num: true, at: 'end', width: 150, cell: (d) => <Money value={d.total} sub={type === 'receipt' && d.status === 'completed' && d.paid < d.total ? 'nợ ' + fmtMoney(d.total - d.paid) : ''} /> }]}
      foot={data && [`${data.length} phiếu`, can('cost') && ['Đã hoàn thành', fmtMoney(sum(data))]]} none={{ icon: 'truck', title: 'Chưa có phiếu nào', note: type === 'issue' ? 'Phụ tùng xuất cho xe được ghi tự động từ phiếu sửa.' : '', action: can('stock') && <Link className="button primary" to={t.path + '/moi'}>Tạo phiếu đầu tiên</Link> }} />
    {open && <DocumentDetail id={open} config={config} toast={toast} onChanged={reload} onClose={() => setOpen('')} />}
  </>;
}

/** Finds a part by name, code or maker's number. */
function PartPicker({ onPick, warehouse, exclude }: { onPick: (part: PartRow) => void; warehouse: string; exclude: string[] }) {
  const [q, setQ] = useState(''); const [open, setOpen] = useState(false); const [active, setActive] = useState(0); const { data } = useApi(parts({ warehouse }));
  const k = normalize(q.trim()); const items = (data ?? []).filter((i) => !exclude.includes(i.id) && (!k || normalize(`${i.code} ${i.name} ${i.barcode} ${Object.values(i.fields).join(' ')}`).includes(k))).slice(0, 12);
  const pick = (item: PartRow) => { onPick(item); setQ(''); setActive(0); };
  return <div className="picker"><input value={q} placeholder="Tìm phụ tùng theo tên, mã, mã OEM (F3)" aria-label="Thêm phụ tùng vào phiếu" id="item-picker"
    onFocus={() => setOpen(true)} onBlur={() => setTimeout(() => setOpen(false), 150)} onChange={(e) => { setQ(e.target.value); setActive(0); setOpen(true); }}
    onKeyDown={(e) => {
      if (e.key === 'ArrowDown') { e.preventDefault(); setActive((a) => Math.min(a + 1, items.length - 1)); }
      if (e.key === 'ArrowUp') { e.preventDefault(); setActive((a) => Math.max(a - 1, 0)); }
      const item = items[active]; if (e.key === 'Enter' && item) { e.preventDefault(); pick(item); }
    }} />
    {open && items.length > 0 && <Drop as="ul" className="picker-list choices" role="listbox">{items.map((i, at) => <li key={i.id} role="option" aria-selected={at === active} className={at === active ? 'active' : ''} onMouseDown={(e) => { e.preventDefault(); pick(i); }}>
      <span>{i.name}</span><span className="muted">{[i.code, i.shelf, `tồn ${fmtQty(i.qty)} ${i.unit}`, i.cost !== undefined && `vốn ${fmtMoney(i.cost)}`].filter(Boolean).join(' · ')}</span></li>)}</Drop>}</div>;
}

interface FormLine extends Omit<KitLine, 'image'> { category?: string | null }
type Paper = Omit<FormDoc, 'lines'> & { lines: FormLine[] };
export function DocumentForm({ type, id, config, toast }: PageProps & { type: DocumentType; id?: string }) {
  const t = DOC_TYPES[type];
  const { data: warehouses } = useApi(warehouseList);
  const { data: suppliers } = useApi(hasMoney(type) ? supplierList : null);
  const { data: existing } = useApi(id ? stockDocument(id) : null);
  const [doc, setDoc] = useState<Paper | null>(null); const [busy, error, run] = useWrite(toast);
  const active = (warehouses ?? []).filter((w) => w.active);

  useEffect(() => {
    if (id && existing) {
      setDoc({ ...existing, to_warehouse_id: existing.to_warehouse_id ?? '', supplier_id: existing.supplier_id ?? '', occurred_at: toLocalInput(existing.occurred_at),
        lines: existing.lines.map((l) => ({ item_id: l.item_id, code: l.code, name: l.name, unit: l.unit, stock: l.stock, qty: l.qty, unit_cost: l.unit_cost, actual_qty: l.actual_qty, cost: l.current_cost })) });
    } else if (!id && warehouses && !doc) {
      const fromQuery = new URLSearchParams(window.location.search);
      setDoc({ warehouse_id: active[0]?.id ?? '', to_warehouse_id: active[1]?.id ?? '', supplier_id: fromQuery.get('supplier') ?? '',
        reason: config.issueReasons[0]?.id ?? '', note: '', ref: '', discount: 0, paid: 0, occurred_at: toLocalInput(), lines: [] });
      const item = fromQuery.get('item'); if (item) read(part(item)).then((p) => setDoc((d) => !d || d.lines.length ? d : { ...d, lines: [{ item_id: p.id, code: p.code, name: p.name, unit: p.unit, category: p.category, stock: p.on_hand, cost: p.cost, qty: 1, unit_cost: p.cost ?? 0, actual_qty: null }] })).catch(() => undefined);
    }
  }, [existing, warehouses]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === 'F3') { e.preventDefault(); document.getElementById('item-picker')?.focus(); } };
    window.addEventListener('keydown', onKey); return () => window.removeEventListener('keydown', onKey);
  }, []);

  if (!doc) return <p className="muted" data-wait>Đang tải…</p>;
  if (id && doc.status && doc.status !== 'draft') return <p className="form-error">Chỉ sửa được phiếu tạm.</p>;
  const change = (fn: (d: Paper) => Partial<Paper>) => setDoc((d) => d && { ...d, ...fn(d) });
  const set = <K extends keyof Paper>(k: K, v: Paper[K]) => change(() => ({ [k]: v }));
  const setLine = <K extends keyof FormLine>(i: number, k: K, v: FormLine[K]) => change((d) => ({ lines: d.lines.map((l, j) => j === i ? { ...l, [k]: v } : l) }));
  const known = doc.lines.every((l) => l.unit_cost !== undefined); // a draft hides its prices from people who may not see costs
  const worth = hasMoney(type) ? known : can('cost');
  const subtotal = doc.lines.reduce((s, l) => s + Math.round((Number(l.qty) || 0) * (hasMoney(type) ? l.unit_cost : l.cost)), 0);
  const total = subtotal - (type === 'receipt' ? Math.min(doc.discount, subtotal) : 0);

  async function save(complete: boolean) {
    if (!doc) return; const { warehouse_id, to_warehouse_id, supplier_id, reason, note, ref, discount, paid } = doc;
    const out = await run(() => saveDocument(id, { type, warehouse_id, to_warehouse_id, supplier_id, reason, note, ref, discount, paid, complete, occurred_at: new Date(doc.occurred_at).toISOString(),
      lines: doc.lines.map(({ item_id, qty, unit_cost, actual_qty }) => ({ item_id, qty, unit_cost, actual_qty })) }), (d) => complete ? `${d.number} đã hoàn thành, tồn kho đã cập nhật.` : `Đã lưu tạm ${d.number}.`);
    if (out) navigate(t.path + '?open=' + out.id);
  }

  return <>
    <PageHead title={(id ? 'Sửa ' : '') + t.label + (doc.number ? ' ' + doc.number : '')}>
      <Link className="button" to={t.path}>Quay lại</Link>
    </PageHead>
    <div className="form-cols">
      <section className="panel lines-panel">
        <PartPicker warehouse={doc.warehouse_id} exclude={doc.lines.map((l) => l.item_id)} onPick={(item) => change((d) => ({ lines: [...d.lines, {
          item_id: item.id, category: item.category, code: item.code, name: item.name, unit: item.unit, stock: item.qty, cost: item.cost,
          qty: type === 'count' ? 0 : 1, unit_cost: item.cost ?? 0, actual_qty: type === 'count' ? item.qty : null }] }))} />
        {doc.lines.length ? <div className="list-scroll"><table className="table lines fold">
          <thead><tr><th>Phụ tùng</th><th className="num">Tồn kho</th>
            {type === 'count' ? <><th className="num">Thực tế</th><th className="num">Lệch</th></> : <th className="num">Số lượng</th>}
            {hasMoney(type) && <th className="num">Đơn giá</th>}{worth && <th className="num">Thành tiền</th>}<th /></tr></thead>
          <tbody>{doc.lines.map((l, i) => {
            const short = ['issue', 'transfer', 'supplier_return'].includes(type) && Number(l.qty) > l.stock;
            return <tr key={l.item_id}>
              <td className="at-main"><div className="with-tile"><PartTile category={l.category ?? l.name} size={38} /><div className="lead"><b>{l.name}</b><small>{l.code} · {l.unit}</small></div></div></td>
              <td className="num muted at-low"><span className="phone">Tồn </span>{fmtQty(l.stock)}</td>
              {type === 'count' ? <><td className="num at-qty"><input className="num-input" type="number" min="0" step={qtyStep()} value={l.actual_qty ?? ''} aria-label={'Thực tế ' + l.code}
                onChange={(e) => setLine(i, 'actual_qty', e.target.value)} /></td>
                <td className={'num desk ' + (Number(l.actual_qty) > l.stock ? 'text-green' : Number(l.actual_qty) < l.stock ? 'text-danger' : '')}>{fmtQty((Number(l.actual_qty) || 0) - l.stock)}</td></>
                : <td className="num at-qty"><input className={'num-input' + (short ? ' invalid' : '')} type="number" min="0" step={qtyStep()} value={l.qty} aria-label={'Số lượng ' + l.code}
                  onChange={(e) => setLine(i, 'qty', e.target.value)} />{short && <div className="text-danger small">Vượt tồn</div>}</td>}
              {hasMoney(type) && <td className="num at-price"><MoneyInput className="num-input wide" value={l.unit_cost} placeholder={l.unit_cost === undefined ? 'Giữ nguyên' : undefined} aria-label={'Đơn giá ' + l.code} onChange={(v) => setLine(i, 'unit_cost', v)} /></td>}
              {worth && <td className="num at-sum">{type === 'count' ? fmtMoney(Math.round(((Number(l.actual_qty) || 0) - l.stock) * l.cost)) : fmtMoney(Math.round((Number(l.qty) || 0) * (hasMoney(type) ? l.unit_cost : l.cost)))}</td>}
              <td className="at-end"><button className="icon-btn" aria-label={'Bỏ ' + l.code} onClick={() => change((d) => ({ lines: d.lines.filter((_, j) => j !== i) }))}><Icon name="close" /></button></td>
            </tr>;
          })}</tbody></table></div> : <Empty>Tìm và chọn {config.labels.itemShort} ở ô phía trên để thêm vào phiếu.</Empty>}
      </section>
      <aside className="panel form-side stack">
        <Field label="Thời gian"><input type="datetime-local" value={doc.occurred_at} onChange={(e) => set('occurred_at', e.target.value)} /></Field>
        <Field label={type === 'transfer' ? 'Từ kho' : config.labels.warehouse}><select value={doc.warehouse_id} onChange={(e) => set('warehouse_id', e.target.value)}>
          {active.map((w) => <option key={w.id} value={w.id}>{w.name}</option>)}</select></Field>
        {type === 'transfer' && <Field label="Đến kho"><select value={doc.to_warehouse_id} onChange={(e) => set('to_warehouse_id', e.target.value)}>
          {active.filter((w) => w.id !== doc.warehouse_id).map((w) => <option key={w.id} value={w.id}>{w.name}</option>)}</select></Field>}
        {hasMoney(type) && <Field label={config.labels.supplier}><select value={doc.supplier_id} onChange={(e) => set('supplier_id', e.target.value)} required>
          <option value="">Chọn {config.labels.supplier.toLowerCase()}</option>
          {suppliers?.filter((s) => s.active || s.id === doc.supplier_id).map((s) => <option key={s.id} value={s.id}>{s.code} · {s.name}</option>)}</select></Field>}
        {type === 'issue' && <Field label="Lý do xuất"><select value={doc.reason} onChange={(e) => set('reason', e.target.value)}>
          {config.issueReasons.map((r) => <option key={r.id} value={r.id}>{r.label}</option>)}</select></Field>}
        {type !== 'count' && <Field label="Số chứng từ gốc" hint={type === 'receipt' ? 'Số hóa đơn của NCC' : ''}><input value={doc.ref} onChange={(e) => set('ref', e.target.value)} maxLength={80} /></Field>}
        <Field label="Ghi chú"><textarea rows={2} value={doc.note} onChange={(e) => set('note', e.target.value)} maxLength={1000} /></Field>
        <dl className="totals">
          <div><dt>Tổng số lượng</dt><dd>{fmtQty(doc.lines.reduce((s, l) => s + (Number(type === 'count' ? l.actual_qty : l.qty) || 0), 0))}</dd></div>
          {type !== 'count' && worth && <div><dt>{hasMoney(type) ? 'Tổng tiền hàng' : 'Giá trị (giá vốn)'}</dt><dd>{fmtMoney(subtotal)}</dd></div>}
        </dl>
        {type === 'receipt' && <>
          <Field label="Chiết khấu"><MoneyInput value={doc.discount} onChange={(v) => set('discount', v)} /></Field>
          {worth && <dl className="totals"><div className="strong"><dt>Cần trả NCC</dt><dd>{fmtMoney(total)}</dd></div></dl>}
          {can('money') && <Field label="Tiền trả NCC" hint={total > 0 && <button type="button" className="linkish" onClick={() => set('paid', total)}>Trả đủ {fmtMoney(total)}</button>}>
            <MoneyInput value={doc.paid} onChange={(v) => set('paid', v)} /></Field>}
          {total - doc.paid > 0 && <p className="muted small">Ghi nợ NCC: <b>{fmtMoney(total - Math.min(doc.paid, total))}</b></p>}
        </>}
        <Failure>{error}</Failure>
        <div className="side-actions">
          <button className="button" disabled={busy} onClick={() => void save(false)}>Lưu tạm</button>
          <button className="button primary" disabled={busy || !doc.lines.length} onClick={() => void save(true)}>Hoàn thành</button>
        </div>
      </aside>
    </div>
  </>;
}
