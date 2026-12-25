// Everything that goes on paper: A4 sheets for the owner of the vehicle, an 80mm slip for the store, labels for the shelves.
import type { ReactNode } from 'react';
import { fmtDate, fmtDateTime, fmtMoney, fmtQty, moneyWords } from '../../shared/format';
import type { App, JobView, LineView } from '../../shared/types.gen';
import { CompanyHead } from '../sales/print';
import { qrPath } from '../sales/transfer';
import { fmtKm, lineAmount, warrantyText } from './labels';

const TITLES = { intake: 'PHIẾU TIẾP NHẬN XE', quote: 'BÁO GIÁ SỬA CHỮA', bill: 'PHIẾU QUYẾT TOÁN SỬA CHỮA' };
export type Paper = keyof typeof TITLES;
export function JobPaper({ kind, job: j, config }: { kind: Paper; job: JobView; config: App }) {
  const lines = kind === 'intake' ? [] : j.lines.filter((l) => l.state === 'approved' || (kind === 'quote' && l.state === 'proposed')); const row = (label: string, value: ReactNode, strong = false) => <div className={strong ? 'strong' : ''}><dt>{label}</dt><dd>{value}</dd></div>;
  const sum = lines.reduce((n, l) => n + lineAmount(l), 0); const discount = Math.min(j.discount, sum); const tax = Math.round((sum - discount) * j.tax_rate / 100); const total = sum - discount + tax;
  return <><CompanyHead config={config} /><div className="print-head"><h2>{TITLES[kind]}</h2><p>Số: {j.number} · Nhận xe {fmtDateTime(j.received_at)}{kind === 'bill' && j.delivered_at && ` · Giao xe ${fmtDateTime(j.delivered_at)}`}</p></div>
    <table className="print-facts"><tbody><tr><td>Biển số: <b className="print-plate">{j.plate}</b></td><td>Xe: <b>{j.vehicle_name}</b>{j.vehicle_color && `, ${j.vehicle_color}`}</td><td>Số km: <b>{fmtKm(j.km) || '…………'}</b></td></tr><tr><td colSpan={2}>Khách: <b>{j.customer_name}</b>{j.customer.address && `, ${j.customer.address}`}</td><td>ĐT: {j.customer_phone}</td></tr>
      {(j.vehicle.vin || j.vehicle.engine_no) && <tr><td colSpan={3}>{j.vehicle.vin && `Số khung: ${j.vehicle.vin}`} {j.vehicle.engine_no && `Số máy: ${j.vehicle.engine_no}`}</td></tr>}</tbody></table>
    {kind === 'intake' ? <><p><b>Yêu cầu của khách:</b> {j.complaint || '…'}</p><p><b>Tình trạng xe khi nhận:</b> {j.condition || '…'}</p>{j.fuel >= 0 && <p><b>Xăng:</b> {j.fuel}/8 bình</p>}<p><b>Vết xước, móp:</b></p><div className="print-box" /><p><b>Đồ để lại trên xe:</b> ……………………………………………………………………</p>{j.promised_at && <p><b>Hẹn giao xe:</b> {fmtDateTime(j.promised_at)}</p>}</>
      : <>{j.diagnosis && <p><b>Chẩn đoán:</b> {j.diagnosis}</p>}<table className="table compact"><thead><tr><th>#</th><th>Hạng mục</th><th>ĐVT</th><th className="num">SL</th><th className="num">Đơn giá</th><th className="num">Thành tiền</th>{kind === 'bill' && <th>Bảo hành</th>}</tr></thead>
        {([['part', 'Phụ tùng'], ['service', 'Công sửa chữa']] as const).map(([k, label]) => { const rows = lines.filter((l) => l.kind === k); return rows.length > 0 && <tbody key={k}><tr className="print-group"><td colSpan={7}>{label}</td></tr>{rows.map((l, i) => <tr key={l.id}><td>{i + 1}</td><td>{l.name}{l.warranty && ' (bảo hành, miễn phí)'}{l.note && <><br /><i>{l.note}</i></>}</td><td>{l.unit}</td><td className="num">{fmtQty(l.qty)}</td><td className="num">{fmtMoney(l.unit_price)}{l.discount_pct > 0 && ` −${fmtQty(l.discount_pct)}%`}</td><td className="num">{fmtMoney(lineAmount(l))}</td>{kind === 'bill' && <td>{warrantyText(l)}</td>}</tr>)}</tbody>; })}</table>
        <dl className="totals">{discount > 0 && row('Giảm giá', '−' + fmtMoney(discount))}{tax > 0 && row(`VAT ${j.tax_rate}%`, fmtMoney(tax))}{row('Tổng cộng', `${fmtMoney(total)} ${config.currency.symbol}`, true)}{kind === 'bill' && j.paid > 0 && row('Đã thu', fmtMoney(j.paid))}{kind === 'bill' && j.remaining > 0 && row('Còn phải thu', fmtMoney(j.remaining))}</dl>
        {config.currency.code === 'VND' && <p>Bằng chữ: <i>{moneyWords(total)}</i></p>}<p>{kind === 'quote' ? config.quoteTerms : config.deliverTerms}</p>{kind === 'bill' && (j.vehicle.next_date || j.vehicle.next_km > 0) && <p><b>Bảo dưỡng lần sau:</b> {[j.vehicle.next_date && fmtDate(j.vehicle.next_date), j.vehicle.next_km > 0 && fmtKm(j.vehicle.next_km)].filter(Boolean).join(' hoặc ')}</p>}</>}
    <div className="signatures"><div>Cố vấn dịch vụ</div><div>{kind === 'bill' ? 'Kỹ thuật viên' : ''}</div><div>{kind === 'quote' ? 'Khách xác nhận' : 'Khách hàng'}</div></div></>;
}
// Walks the store shelf by shelf.
export function PickSlip({ job: j, config }: { job: JobView; config: App }) {
  const lines = j.lines.filter((l) => l.left > 0).sort((a, b) => (a.shelf || '~').localeCompare(b.shelf || '~')); const height = 84 + lines.reduce((n: number, l: LineView) => n + 11 + 4 * Math.floor(l.name.length / 38), 0);
  return <div className="till"><style>{`@media print { @page { size: 80mm ${height}mm; margin: 3mm; } }`}</style><header><b>{config.company.name}</b><h2>PHIẾU LẤY HÀNG</h2><p>{j.number} · {fmtDateTime(new Date().toISOString())}</p><h2>{j.plate}</h2><p>{j.vehicle_name}{j.bay && ` · ${j.bay}`}</p>{j.technician && <p>Giao thợ {j.technician}</p>}</header>
    <ul>{lines.map((l) => <li key={l.id}><div><b>{l.shelf || 'Chưa có kệ'}</b><b>{fmtQty(l.left)} {l.unit}</b></div><p>{l.name}</p><p>{l.code}</p></li>)}</ul><footer>Người nhận ký tên</footer></div>;
}
// 50 × 30 mm labels. The QR holds the part code, so a scanner typing into the search box finds it.
export interface Label { id: string; code: string; name: string; shelf: string }
export function Labels({ parts }: { parts: { part: Label; count: number }[] }) {
  return <div className="labels"><style>{'@media print { @page { size: 50mm 30mm; margin: 0; } }'}</style>{parts.flatMap(({ part: p, count }) => { const qr = qrPath(p.code); return Array.from({ length: count }, (_, i) => <div key={p.id + i}><svg viewBox={`0 0 ${qr.size} ${qr.size}`}><path d={qr.d} /></svg><div><b>{p.name}</b><span>{p.code}</span>{p.shelf && <strong>{p.shelf}</strong>}</div></div>); })}</div>;
}
