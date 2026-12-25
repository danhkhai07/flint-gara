import { useEffect, useState } from 'react';
import { createPortal } from 'react-dom';
import { fmtDate, fmtDateTime, fmtDay, fmtMoney, fmtQty, moneyWords } from '../../shared/format';
import type { App, DocView, ReturnView, Shipment } from '../../shared/types.gen';
import type { ReactNode } from 'react';
import type { DocKind } from './labels';


type Config = { config: App };
export function CompanyHead({ config }: Config) {
  const c = config.company;
  return <div className="print-company"><div><b>{c.name}</b><br />{c.address}<br />ĐT: {c.phone}{c.taxCode && <> · MST: {c.taxCode}</>}</div>{c.bank && <div>Tài khoản<br />{c.bank}</div>}</div>;
}

// A4 quote / order
export function PrintDoc({ doc: d, kind, config }: { doc: DocView; kind: DocKind } & Config) {
  const row = (label: string, value: ReactNode, strong = false) => <div className={strong ? 'strong' : ''}><dt>{label}</dt><dd>{value}</dd></div>;
  return <div className="print-only"><CompanyHead config={config} />
    <div className="print-head"><h2>{config.labels[kind].toUpperCase()}</h2><p>Số: {d.number} · Ngày {fmtDate(d.occurred_at)}{d.valid_until && ` · Có hiệu lực đến ${fmtDay(d.valid_until)}`}</p></div>
    <p>{config.labels.customer}: <b>{d.customer.name}</b>{d.customer.phone && ` · ĐT: ${d.customer.phone}`}{d.customer.tax_code && ` · MST: ${d.customer.tax_code}`}</p>
    {d.address && <p>{config.salesPages ? 'Địa chỉ giao' : 'Địa chỉ'}: {d.address}</p>}{d.salesperson && <p>Nhân viên bán: {d.salesperson}</p>}{d.note && <p>Ghi chú: {d.note}</p>}
    <table className="table compact"><thead><tr><th>#</th><th>Mã</th><th>Tên</th><th>ĐVT</th><th className="num">SL</th><th className="num">Đơn giá</th><th className="num">CK</th><th className="num">Thành tiền</th></tr></thead>
      <tbody>{d.lines.map((l, i) => <tr key={l.id}><td>{i + 1}</td><td>{l.code}</td><td>{l.name}{l.note && <><br /><i>{l.note}</i></>}</td><td>{l.unit}</td><td className="num">{fmtQty(l.qty)}</td><td className="num">{fmtMoney(l.unit_price)}</td><td className="num">{l.discount_pct ? fmtQty(l.discount_pct) + '%' : ''}</td><td className="num">{fmtMoney(l.amount)}</td></tr>)}</tbody></table>
    <dl className="totals">{row(config.salesPages ? 'Tiền hàng' : 'Cộng', fmtMoney(d.subtotal))}{d.discount > 0 && row('Giảm giá', '−' + fmtMoney(d.discount))}{d.tax_rate > 0 && row(`VAT ${d.tax_rate}%`, fmtMoney(d.tax))}{d.fee > 0 && row(config.labels.fee, fmtMoney(d.fee))}
      {row('Tổng cộng', `${fmtMoney(d.total)} ${config.currency.symbol}`, true)}{d.paid > 0 && row('Đã thu', fmtMoney(d.paid))}{d.paid > 0 && row('Còn phải thu', fmtMoney(d.remaining))}</dl>
    {config.currency.code === 'VND' && <p>Bằng chữ: <i>{moneyWords(d.total)}</i></p>}
    {kind === 'quote' && config.quoteTerms && <p>{config.quoteTerms}</p>}
    <div className="signatures"><div>Người lập</div><div /><div>{kind === 'order' ? 'Khách hàng' : 'Khách xác nhận'}</div></div></div>;
}

// ---------- 80mm slips ----------
// Browsers have no "auto" paper height, so size the slip to its content (long names wrap to a second line).
const slipHeight = (lines: { name: string; note?: string }[], extra = 0) => 88 + extra + lines.reduce((mm, l) => mm + 9 + 4 * Math.floor(l.name.length / 38) + (l.note ? 4 * Math.ceil(l.note.length / 42) : 0), 0);
const row = (label: string, value: ReactNode, strong = false) => <div className={strong ? 'strong' : ''}><span>{label}</span><span>{value}</span></div>;
function Slip({ config, title, number, height, children, footer }: { title: string; number: string; height: number; children: ReactNode; footer: string } & Config) {
  const c = config.company;
  return <div className="till"><style>{`@media print { @page { size: 80mm ${height}mm; margin: 3mm; } }`}</style>
    <header><b>{c.name}</b><p>{c.address}</p><p>ĐT: {c.phone}</p><h2>{title}</h2><p>{number}</p></header>{children}<footer>{footer}</footer></div>;
}
/** What a slip prints: a saved order, or a bill that is still open at the till. */
export interface Bill {
  number: string; occurred_at: string; customer: { name: string } | undefined; salesperson: string; warehouse_name?: string | null; note: string; stage?: string;
  discount: number; tax_rate: number; tax: number; fee: number; total: number; paid: number; remaining?: number; shipments?: Shipment[];
  lines: { item_id: string; code?: string; name: string; unit?: string; qty: number | string; left?: number; unit_price: number; discount_pct: number | string; amount: number; note?: string }[];
}
export interface Cash { given: number; change: number }
// `draft` prints an unpaid bill
export function Till({ doc: d, config, cash, draft }: { doc: Bill; cash?: Cash | null; draft?: boolean } & Config) {
  const ship = d.shipments?.find((h) => h.status !== 'cancelled');
  return <Slip config={config} title={draft ? 'PHIẾU TẠM TÍNH' : d.stage === 'confirmed' ? 'PHIẾU ĐẶT HÀNG' : 'HÓA ĐƠN BÁN HÀNG'} number={`${d.number} · ${fmtDateTime(d.occurred_at)}`} height={slipHeight(d.lines, ship ? 26 : d.note ? 8 : 0)} footer={draft ? 'Phiếu này chưa phải hóa đơn thanh toán.' : 'Cảm ơn quý khách!'}>
    <p>Khách: {d.customer?.name}</p>{d.salesperson && <p>Nhân viên: {d.salesperson}</p>}
    {ship && <p>Giao đến: {ship.recipient}, {ship.phone}, {ship.address}{ship.tracking && ` · Mã ${ship.tracking}`}</p>}
    <ul>{d.lines.map((l) => <li key={l.item_id}><p>{l.name}</p><div><span>{fmtQty(Number(l.qty))} {l.unit} × {fmtMoney(l.unit_price)}{Number(l.discount_pct) ? ` −${fmtQty(Number(l.discount_pct))}%` : ''}</span><span>{fmtMoney(l.amount)}</span></div>{l.note && <p><i>{l.note}</i></p>}</li>)}</ul>
    <section>{d.discount > 0 && row('Giảm giá', '−' + fmtMoney(d.discount))}{d.tax > 0 && row(`VAT ${d.tax_rate}%`, fmtMoney(d.tax))}{d.fee > 0 && row(config.labels.fee, fmtMoney(d.fee))}{row('Tổng cộng', fmtMoney(d.total), true)}
      {cash && cash.given > 0 && row('Khách đưa', fmtMoney(cash.given))}{cash && cash.change > 0 && row('Tiền thối', fmtMoney(cash.change))}{!cash && d.paid > 0 && row('Đã thu', fmtMoney(d.paid))}
      {ship && ship.cod_pending > 0 ? row('Thu hộ (COD)', fmtMoney(ship.cod_pending), true) : !draft && (d.remaining ?? 0) > 0 && row(d.stage === 'confirmed' ? 'Còn phải trả' : 'Còn nợ', fmtMoney(d.remaining))}</section>
    {d.note && <p>Ghi chú: {d.note}</p>}</Slip>;
}
export function PickSlip({ doc: d, config }: { doc: Bill } & Config) {
  return <Slip config={config} title="PHIẾU NHẶT HÀNG" number={`${d.number} · ${fmtDateTime(d.occurred_at)}`} height={slipHeight(d.lines, 14)} footer="Người nhặt ký tên">
    <p>Khách: {d.customer?.name}</p>{d.warehouse_name && <p>{config.labels.warehouse}: {d.warehouse_name}</p>}{d.note && <p>Ghi chú: {d.note}</p>}
    <ul>{d.lines.map((l) => <li key={l.item_id}><div><span>☐ {l.code}</span><b>{fmtQty(Number(l.left ?? l.qty))} {l.unit}</b></div><p>{l.name}</p>{l.note && <p><i>{l.note}</i></p>}</li>)}</ul></Slip>;
}
export function ReturnSlip({ doc: r, config }: { doc: ReturnView } & Config) {
  return <Slip config={config} title="PHIẾU TRẢ HÀNG" number={`${r.number} · ${fmtDateTime(r.occurred_at)}`} height={slipHeight(r.lines, 22)} footer="Khách hàng ký tên">
    <p>Khách: {r.customer_name}</p><p>Từ đơn: {r.order_number}</p><p>Lý do: {r.reason}</p>
    <ul>{r.lines.map((l) => <li key={l.item_id}><p>{l.name}</p><div><span>{fmtQty(l.qty)} {l.unit}</span><span>{fmtMoney(l.amount)}</span></div></li>)}</ul>
    <section>{r.deduction > 0 && row(`Khấu trừ (${r.deduction_note})`, '−' + fmtMoney(r.deduction))}{row('Giá trị trả', fmtMoney(r.total), true)}{r.debt_offset > 0 && row('Trừ vào nợ của đơn', fmtMoney(r.debt_offset))}{r.refunded > 0 && row('Đã hoàn tiền', fmtMoney(r.refunded))}{r.pending > 0 && row('Còn phải hoàn', fmtMoney(r.pending))}</section></Slip>;
}
// const [slip, print] = usePrint(); print(<Till …/>) opens the browser's print dialog with only that slip on paper.
export function usePrint(): [ReactNode, (slip: ReactNode, kind?: string) => void] {
  const [node, setNode] = useState<ReactNode>(null); const [kind, setKind] = useState('');
  useEffect(() => {
    if (!node) return undefined;
    document.body.classList.add('slip-open'); const done = () => setNode(null);
    window.addEventListener('afterprint', done); const t = setTimeout(() => window.print(), 60);
    return () => { clearTimeout(t); window.removeEventListener('afterprint', done); document.body.classList.remove('slip-open'); };
  }, [node]);
  return [node && createPortal(<div className={'slip-root' + (kind && ' ' + kind)}>{node}</div>, document.body), (slip, as = '') => { setKind(as); setNode(slip); }];
}
