import { useMemo, useState } from 'react';
import { useApi, message } from '../../shared/api';
import { normalize } from '../../shared/format';
import { Modal, Field } from '../../kit/ui';
import { parseText, readSheet } from './sheet';
import type { App } from '../../shared/types.gen';
import { importRows } from './api';
import type { Imported, ImportKind } from './api';
import type { Cell, Sheet } from './sheet';
import { warehouses as warehouseList } from '../inventory/api';

// [key, label, other headings people use]
type ImportField = [key: string, label: string, ...other: string[]];
/** What the sheets of one line of business hold, and what the pages call them. */
interface Sheets { fields: Record<ImportKind, ImportField[]>; title: (kind: ImportKind, noun: string) => string; file: Record<ImportKind, string>; enough: string[] }
const SHOP: Sheets = { title: (_, noun) => `Nhập ${noun} từ Excel`, file: { items: 'mau-hang-hoa.csv', customers: 'mau-khach-hang.csv' }, enough: ['phone'], fields: {
  items: [['code', 'Mã hàng', 'ma', 'sku', 'ma san pham', 'code'], ['name', 'Tên hàng', 'ten', 'ten san pham', 'name'], ['unit', 'Đơn vị tính', 'dvt', 'don vi', 'unit'], ['category', 'Nhóm hàng', 'nhom', 'danh muc', 'loai', 'category'], ['barcode', 'Mã vạch', 'barcode'],
    ['price', 'Giá bán', 'gia', 'don gia', 'price'], ['cost', 'Giá vốn', 'gia nhap', 'cost'], ['qty', 'Tồn đầu', 'ton', 'ton kho', 'so luong', 'sl'], ['min_stock', 'Định mức tồn', 'ton toi thieu'], ['note', 'Ghi chú', 'mo ta']],
  customers: [['code', 'Mã khách', 'ma', 'ma khach hang', 'code'], ['name', 'Tên khách', 'ten', 'ten khach hang', 'khach hang', 'name'], ['phone', 'Điện thoại', 'sdt', 'so dien thoai', 'dien thoai', 'phone'], ['address', 'Địa chỉ', 'address'], ['group', 'Nhóm khách', 'nhom', 'loai khach'],
    ['opening_receivable', 'Nợ đầu kỳ', 'no', 'cong no', 'no hien tai'], ['credit_limit', 'Hạn mức nợ', 'han muc'], ['term_days', 'Số ngày được nợ', 'so ngay no'], ['email', 'Email'], ['tax_code', 'Mã số thuế', 'mst'], ['contact', 'Người liên hệ', 'lien he'], ['note', 'Ghi chú']],
} };
const GARAGE: Sheets = { title: (kind) => kind === 'items' ? 'Nhập phụ tùng từ Excel' : 'Nhập xe và khách từ Excel', file: { items: 'mau-phu-tung.csv', customers: 'mau-xe-va-khach.csv' }, enough: ['phone', 'plate'], fields: {
  items: [['code', 'Mã phụ tùng', 'ma', 'ma hang', 'sku', 'code'], ['name', 'Tên phụ tùng', 'ten', 'ten hang', 'name'], ['unit', 'Đơn vị tính', 'dvt', 'don vi', 'unit'], ['category', 'Nhóm', 'nhom hang', 'danh muc', 'loai', 'category'], ['shelf', 'Vị trí kệ', 'ke', 'vi tri', 'shelf'], ['barcode', 'Mã vạch', 'barcode'],
    ['price', 'Giá bán', 'gia', 'don gia', 'price'], ['cost', 'Giá vốn', 'gia nhap', 'cost'], ['qty', 'Tồn đầu', 'ton', 'ton kho', 'so luong', 'sl'], ['min_stock', 'Định mức tồn', 'ton toi thieu'], ['warranty_months', 'Bảo hành (tháng)', 'bao hanh'], ['warranty_km', 'Bảo hành (km)'], ['note', 'Ghi chú', 'mo ta']],
  customers: [['plate', 'Biển số', 'bien so xe', 'bks', 'plate'], ['name', 'Tên khách', 'ten', 'ten khach hang', 'khach hang', 'chu xe', 'name'], ['phone', 'Điện thoại', 'sdt', 'so dien thoai', 'phone'], ['type', 'Loại xe', 'loai'], ['make', 'Hãng xe', 'hang'], ['model', 'Dòng xe', 'dong', 'model', 'ten xe'], ['year', 'Đời xe', 'nam san xuat', 'doi', 'nam'], ['color', 'Màu xe', 'mau'], ['vin', 'Số khung', 'vin'], ['engine_no', 'Số máy'],
    ['address', 'Địa chỉ', 'address'], ['opening_receivable', 'Nợ đầu kỳ', 'no', 'cong no'], ['tax_code', 'Mã số thuế', 'mst'], ['code', 'Mã khách', 'ma khach hang'], ['note', 'Ghi chú']],
} };
const plain = (v: Cell | undefined) => normalize(String(v ?? '')).replace(/[^a-z0-9 ]/g, ' ').replace(/\s+/g, ' ').trim();
function guess(head: Cell[], fields: ImportField[]) { const used = new Set<string>(); return head.map((h) => { const t = plain(h); const hit = !t ? undefined : fields.find(([k, label, ...other]) => !used.has(k) && [plain(label), ...other].includes(t)); if (hit) used.add(hit[0]); return hit?.[0] ?? ''; }); }

export default function Import({ kind, config, onClose, onDone }: { kind: ImportKind; config: App; onClose: () => void; onDone: (text: string) => void }) {
  const sheets = config.modules.includes('gara') ? GARAGE : SHOP; const debts = ['opening_receivable', 'credit_limit', 'term_days']; const fields: ImportField[] = [...sheets.fields[kind].filter(([k]) => config.salesPages || !debts.includes(k)), ...(kind === 'items' ? config.itemFields.map((f): ImportField => [f.id, f.label]) : [])]; const noun = kind === 'items' ? config.labels.itemShort : 'khách';
  const [sheet, setSheet] = useState<Sheet | null>(null); const [columns, setColumns] = useState<string[]>([]); const [text, setText] = useState(''); const [check, setCheck] = useState<Imported | null>(null); const [error, setError] = useState(''); const [busy, setBusy] = useState(false); const [wh, setWh] = useState('');
  const { data: warehouses } = useApi(kind === 'items' ? warehouseList : null);
  function take(rows: Sheet) { const [head] = rows; if (!head || rows.length < 2) { setError('Cần một dòng tiêu đề và ít nhất một dòng dữ liệu.'); return; } setError(''); setCheck(null); setSheet(rows); setColumns(guess(head, fields)); }
  const rows = useMemo(() => sheet?.slice(1).map((r): Record<string, Cell> => Object.fromEntries(columns.map((k, i) => [k, r[i] ?? ''] as const).filter(([k]) => k))) ?? [], [sheet, columns]); const head = sheet?.[0] ?? [];
  const send = async (extra: { dry?: boolean; skip_errors?: boolean }) => { setBusy(true); setError(''); try { return await importRows(kind, { rows, warehouse_id: wh, ...extra }); } catch (e) { setError(message(e)); return null; } finally { setBusy(false); } };
  const good = check ? check.created + check.updated : 0; const nameless = !columns.includes('name') && !(kind === 'customers' && sheets.enough.some((k) => columns.includes(k)));
  async function template() { const url = URL.createObjectURL(new Blob(['﻿' + fields.map(([, l]) => l).join(',') + '\n'], { type: 'text/csv' })); const a = Object.assign(document.createElement('a'), { href: url, download: sheets.file[kind] }); a.click(); URL.revokeObjectURL(url); }
  return <Modal wide title={sheets.title(kind, noun)} onClose={onClose} footer={sheet && <><button className="button" onClick={() => { setSheet(null); setCheck(null); }}>Chọn file khác</button>
    {check ? <button className="button primary" disabled={busy || !good} onClick={async () => { const out = await send({ skip_errors: true }); if (out) onDone(`Đã nhập ${out.created} ${noun} mới, cập nhật ${out.updated}.`); }}>{check.errors.length ? `Bỏ ${check.errors.length} dòng lỗi, nhập ${good} dòng` : `Nhập ${good} dòng`}</button>
      : <button className="button primary" disabled={busy || nameless} onClick={async () => setCheck(await send({ dry: true }))}>{busy ? 'Đang kiểm tra…' : 'Kiểm tra'}</button>}</>}>
    {!sheet ? <div className="import-start">
      <label className="drop" onDragOver={(e) => e.preventDefault()} onDrop={(e) => { e.preventDefault(); const f = e.dataTransfer.files[0]; if (f) readSheet(f).then(take).catch((x: unknown) => setError(message(x))); }}><b>Chọn file Excel hoặc CSV</b><span className="muted">hoặc kéo file vào đây</span><input type="file" className="sr-only" accept=".xlsx,.csv,.txt,.tsv" onChange={(e) => { const f = e.target.files?.[0]; e.target.value = ''; if (f) readSheet(f).then(take).catch((x: unknown) => setError(message(x))); }} /></label>
      <Field label="Hoặc copy các ô trong Excel rồi dán vào đây"><textarea rows={5} value={text} onChange={(e) => { setText(e.target.value); const r = parseText(e.target.value); if (r.length > 1) take(r); }} /></Field>
      <button type="button" className="linkish" onClick={template}>Tải file mẫu</button></div>
      : check ? <div className="import-result"><p>{[check.created && `${check.created} ${noun} mới`, check.updated && `${check.updated} ${noun} đã có sẽ được cập nhật`, check.stocked && `${check.stocked} mã có tồn đầu, ghi vào ${check.warehouse}`].filter(Boolean).join(', ') || 'Không có dòng nào nhập được'}.</p>
        {check.kept_stock > 0 && <p className="notice">{check.kept_stock} mã đã có phát sinh kho nên giữ nguyên tồn hiện tại. Muốn sửa tồn thì dùng phiếu kiểm kho.</p>}
        {check.errors.length > 0 && <table className="table compact"><thead><tr><th>Dòng</th><th>Nội dung</th><th>Lỗi</th></tr></thead><tbody>{check.errors.slice(0, 100).map((e) => <tr key={e.row}><td>{e.row + 2}</td><td>{rows[e.row]?.name || rows[e.row]?.code}</td><td className="text-danger">{e.message}</td></tr>)}</tbody></table>}
        <button type="button" className="linkish" onClick={() => setCheck(null)}>Xem lại các cột</button></div>
      : <>{kind === 'items' && columns.includes('qty') && warehouses && warehouses.length > 1 && <Field label="Ghi tồn đầu vào"><select value={wh} onChange={(e) => setWh(e.target.value)}>{warehouses.filter((w) => w.active).map((w) => <option key={w.id} value={w.id}>{w.name}</option>)}</select></Field>}
        <p className="muted">{rows.length.toLocaleString('vi-VN')} dòng. Kiểm tra tên cột đã khớp chưa, cột không cần thì để trống.</p>{nameless && <p className="notice">Chọn cột chứa tên.</p>}
        <div className="table-wrap"><table className="table compact import-table"><thead><tr>{head.map((h, i) => <th key={i}><select aria-label={`Cột ${h || i + 1}`} value={columns[i] ?? ''} onChange={(e) => setColumns(head.map((_, j) => j === i ? e.target.value : columns[j] === e.target.value ? '' : columns[j] ?? ''))}><option value="">Bỏ qua</option>{fields.map(([k, l]) => <option key={k} value={k}>{l}</option>)}</select><small>{h}</small></th>)}</tr></thead>
          <tbody>{sheet.slice(1, 9).map((r, i) => <tr key={i}>{head.map((_, j) => <td key={j} className={columns[j] ? '' : 'muted'}>{r[j]?.toLocaleString('vi-VN')}</td>)}</tr>)}</tbody></table></div></>}
    {error && <p className="form-error" role="alert">{error}</p>}</Modal>;
}
