import { useState } from 'react';
import { Icon } from '../../kit/icons';
import { ago, List, Money, Person } from '../../kit/list';
import { Modal, PageHead, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtDate, fmtMoney, normalize } from '../../shared/format';
import { Link, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import { customer, customers } from './api';
import { Block, CustomerForm, Facts, MoneyForm, Phone, useOpen } from './bits';
import { Plate, Stage } from './drawings';
import { plateKey, STAGES } from './labels';
import { CarForm } from './Vehicles';

function CustomerSheet({ id, config, toast, onClose, onChanged }: PageProps & { id: string; onClose: () => void; onChanged: () => void }) {
  const { data: c, error, reload } = useApi(customer(id)); const [form, setForm] = useState<'' | 'edit' | 'car' | 'pay'>(''); if (!c) return <Modal sheet title={error || 'Khách hàng'} onClose={onClose} />; const saved = () => { setForm(''); reload(); onChanged(); }; const owing = c.jobs.filter((j) => j.debt > 0);
  return <><Modal sheet title={c.name} onClose={onClose} sub={<span className="muted">{c.code}</span>} footer={<>{can('jobs') && <><button className="button" onClick={() => setForm('edit')}>Sửa</button><button className="button" onClick={() => setForm('car')}>Thêm xe</button></>}{c.receivable > 0 && can('money') && <button className="button primary" onClick={() => setForm('pay')}>Thu nợ</button>}</>}>
    <div className="gauge"><div className={c.receivable > 0 ? 'bad' : ''}><span>Còn nợ</span><strong>{fmtMoney(c.receivable)}</strong></div><div><span>Đã sửa ở gara</span><strong>{fmtMoney(c.billed)}</strong></div><div><span>Số phiếu</span><strong>{c.job_count}</strong></div></div>
    <Facts rows={[['Điện thoại', c.phone && <Phone value={c.phone} />], ['Địa chỉ', c.address], ['Mã số thuế', c.tax_code], ['Đang đặt cọc', c.deposits > 0 && fmtMoney(c.deposits)], ['Nợ đầu kỳ còn lại', c.opening_left > 0 && fmtMoney(c.opening_left)], ['Ghi chú', c.note]]} />
    <Block title="Xe"><ul className="papers">{c.vehicles.map((v) => <li key={v.id}><Link className="car" to={'/xe?open=' + v.id}><Plate plate={v.plate} color={v.plate_color} /><span>{v.name}</span></Link></li>)}</ul>{!c.vehicles.length && <p className="muted">Chưa có xe nào.</p>}</Block>
    {owing.length > 0 && <Block title="Phiếu còn nợ"><ul className="papers">{owing.map((j) => <li key={j.id}><div><Link to={'/phieu-sua?open=' + j.id}><b>{j.number}</b></Link><small>{j.plate} · giao {fmtDate(j.delivered_at)}</small></div><span className="num text-danger">{fmtMoney(j.debt)}</span></li>)}</ul></Block>}
    {c.jobs.length > 0 && <Block title="Phiếu sửa"><ul className="papers">{c.jobs.slice(0, 20).map((j) => <li key={j.id}><div><Link to={'/phieu-sua?open=' + j.id}><b>{j.plate}</b></Link><small>{fmtDate(j.received_at)} · {j.work.slice(0, 2).join(', ') || j.complaint}</small></div>{j.stage !== 'delivered' && <Stage stage={j.stage}>{STAGES[j.stage]}</Stage>}<span className="num">{fmtMoney(j.total)}</span></li>)}</ul></Block>}
    {c.receipts.length > 0 && <Block title="Thu chi"><ul className="papers">{c.receipts.slice(0, 20).map((r) => <li key={r.id} className={r.cancelled ? 'dim' : ''}><div><b>{r.kind === 'refund' ? 'Hoàn tiền' : 'Thu tiền'}</b><small>{r.number} · {fmtDate(r.occurred_at)} · {r.method}{r.cancelled && ' · đã hủy'}</small></div><span className="num">{r.kind === 'refund' && '−'}{fmtMoney(r.amount)}</span></li>)}</ul></Block>}</Modal>
    {form === 'edit' && <CustomerForm customer={c} toast={toast} onClose={() => setForm('')} onSaved={saved} />}{form === 'car' && <CarForm owner={c.id} config={config} toast={toast} onClose={() => setForm('')} onSaved={saved} />}{form === 'pay' && <MoneyForm config={config} customer={c} max={c.receivable} toast={toast} onClose={() => setForm('')} onSaved={saved} />}</>;
}
export default function Customers({ config, toast }: PageProps) {
  const [open, setOpen] = useOpen('/khach-hang'); const asked = useParam('tab'); const { data, error, reload } = useApi(customers); const [q, setQ] = useState(''); const [tab, setTab] = useState<'' | 'debt'>(asked === 'debt' ? 'debt' : ''); const [adding, setAdding] = useState(false);
  const text = normalize(q.trim()); const key = plateKey(q); const base = (data ?? []).filter((c) => !text || normalize(`${c.name} ${c.code} ${c.phone} ${c.phone.replace(/\s/g, '')} ${c.address}`).includes(text) || (key.length > 1 && c.vehicles.some((v) => plateKey(v.plate).includes(key)))); const rows = tab === 'debt' ? base.filter((c) => c.receivable > 0).sort((a, b) => b.receivable - a.receivable) : base;
  return <><PageHead title="Khách hàng">{can('jobs') && <button className="button primary" onClick={() => setAdding(true)}><Icon name="plus" size={17} />Thêm khách</button>}</PageHead>
    <List name="l-customer" rows={data && rows} error={error} onOpen={(c) => setOpen(c.id)} tabs={{ label: 'Công nợ', value: tab, onChange: setTab, tabs: [['', 'Tất cả', data ? base.length : undefined], ['debt', 'Còn nợ', data ? base.filter((c) => c.receivable > 0).length : undefined]] }} search={{ q, onQ: setQ, placeholder: 'Tìm tên, SĐT, biển số', values: {}, onChange: () => {}, fields: [] }}
      columns={[{ key: 'who', title: 'Khách', at: 'main', width: '30%', cell: (c) => <Person name={c.name} sub={c.phone} /> }, { key: 'cars', title: 'Xe', at: 'sub', cell: (c) => <span className="plates">{c.vehicles.slice(0, 3).map((v) => <Plate key={v.id} plate={v.plate} color={v.plate_color} />)}{c.vehicles.length > 3 && <span className="muted">và {c.vehicles.length - 3} xe</span>}</span> }, { key: 'last', title: 'Lần gần nhất', at: 'side', width: 150, cell: (c) => <span className="quiet">{ago(c.last_visit) || 'Chưa vào'}</span> }, { key: 'billed', title: 'Đã sửa', num: true, width: 150, cell: (c) => <Money quiet value={c.billed} sub={`${c.job_count} phiếu`} /> }, { key: 'debt', title: 'Còn nợ', num: true, at: 'end', width: 140, cell: (c) => c.receivable > 0 ? <b className="text-danger">{fmtMoney(c.receivable)}</b> : <span className="muted">0</span> }]}
      foot={data && [`${rows.length} khách`, ['Tổng còn nợ', fmtMoney(rows.reduce((s, c) => s + Math.max(0, c.receivable), 0))]]} none={{ icon: 'users', title: 'Chưa có khách nào', note: 'Khách được lưu cùng xe khi nhận xe lần đầu.' }} />
    {open && <CustomerSheet key={open} id={open} config={config} toast={toast} onChanged={reload} onClose={() => setOpen('')} />}{adding && <CustomerForm toast={toast} onClose={() => setAdding(false)} onSaved={(id) => { setAdding(false); reload(); setOpen(id); }} />}</>;
}
