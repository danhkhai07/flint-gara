import { useEffect, useState } from 'react';
import { dateRange, type DateRange } from '../../kit/filters';
import { byDay, Lead, List, more } from '../../kit/list';
import { PageHead, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import { Link } from '../../shared/router';
import { can } from '../../shared/session';
import type { MoneyKind, ReceiptRow } from '../../shared/types.gen';
import { cancelReceipt, receipts } from './api';
import { Failure, useWrite } from './bits';
import { Plate } from './drawings';
import { time } from './labels';

export default function Receipts({ config, toast }: PageProps) {
  const [q, setQ] = useState(''); const [kind, setKind] = useState<'' | MoneyKind>(''); const [f, setF] = useState({ time: null as DateRange | null, method: '' }); const [limit, setLimit] = useState(100); const [from, to] = dateRange(f.time); const [busy, failed, run] = useWrite(toast); useEffect(() => setLimit(100), [q, kind, f]);
  const { data, error, reload } = useApi(receipts({ q, kind, from, to, method: f.method, limit }));
  async function cancel(r: ReceiptRow) { if (!window.confirm(`Hủy phiếu ${r.number}, ${fmtMoney(r.amount)}? Công nợ của khách sẽ tính lại.`)) return; if (await run(() => cancelReceipt(r.id), `Đã hủy ${r.number}.`)) reload(); }
  return <><PageHead title="Thu chi" /><Failure>{failed}</Failure><List name="l-receipt" rows={data?.rows.map((r) => ({ ...r, dim: r.cancelled }))} error={error} group={byDay((rows: ReceiptRow[]) => fmtMoney(rows.reduce((s, r) => s + (r.cancelled ? 0 : r.kind === 'refund' ? -r.amount : r.amount), 0)), more(data))} count={data?.count} onMore={() => setLimit(limit + 200)}
    tabs={{ label: 'Loại phiếu', value: kind, onChange: setKind, tabs: [['', 'Tất cả'], ['collect', 'Thu'], ['refund', 'Hoàn']] }} search={{ q, onQ: setQ, placeholder: 'Tìm biển số, khách, số phiếu', values: f, onChange: setF, fields: [{ key: 'time', label: 'Thời gian', type: 'daterange' }, { key: 'method', label: 'Hình thức', type: 'segmented', options: config.paymentMethods.map((m) => [m, m]) }] }}
    columns={[{ key: 'who', title: 'Khách', at: 'main', width: '32%', cell: (r) => <Lead title={r.customer_name} sub={`${r.number} · ${time(r.occurred_at)}`} /> }, { key: 'job', title: 'Phiếu sửa', at: 'sub', cell: (r) => r.job_id ? <Link className="car" to={'/phieu-sua?open=' + r.job_id}><Plate plate={r.plate ?? ''} color={r.plate_color ?? ''} /><span>{r.job_number}</span></Link> : <span className="quiet">Nợ đầu kỳ</span> }, { key: 'note', title: 'Nội dung', width: '18%', cell: (r) => <span className="quiet">{r.note}</span> }, { key: 'method', title: 'Hình thức', at: 'side', width: 140, cell: (r) => r.cancelled ? 'Đã hủy' : r.method }, { key: 'amount', title: 'Số tiền', num: true, at: 'end', width: 140, cell: (r) => <b className={r.cancelled ? 'struck' : r.kind === 'refund' ? 'text-danger' : ''}>{r.kind === 'refund' && '−'}{fmtMoney(r.amount)}</b> },
      can('cancel') && { key: 'x', title: '', width: 80, cell: (r) => !r.cancelled && <button type="button" className="linkish quiet-link" disabled={busy} onClick={() => void cancel(r)}>Hủy</button> }]}
    foot={data && [`${data.count} phiếu`, ['Đã thu', fmtMoney(data.collected)], data.refunded > 0 && ['Đã hoàn', fmtMoney(data.refunded)], ['Thực thu', fmtMoney(data.collected - data.refunded)]]} none={{ icon: 'money', title: 'Chưa có phiếu thu nào', note: 'Tiền cọc và tiền khách trả khi giao xe được ghi ở đây.' }} /></>;
}
