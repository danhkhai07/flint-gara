import { useState, type FormEvent } from 'react';
import { dateRange, type DateRange } from '../../../kit/filters';
import { Icon } from '../../../kit/icons';
import { ago, Lead, List, Money, State } from '../../../kit/list';
import { Empty, Field, Modal, MoneyInput, PageHead, Tabs, type PageProps } from '../../../kit/ui';
import { useApi } from '../../../shared/api';
import { fmtDate, fmtMoney, normalize } from '../../../shared/format';
import { Link, navigate } from '../../../shared/router';
import { can } from '../../../shared/session';
import type { PaymentView, SupplierView } from '../../../shared/types.gen';
import { DOC_TYPES, STATUS, statusTone } from '../../inventory/labels';
import { cancelPayment, paySupplier, supplier, suppliers } from '../../purchasing/api';
import { SupplierForm } from '../../purchasing/kit/Suppliers';
import { Failure, Phone, useOpen, useWrite } from '../bits';

function SupplierDetail({ id, config, onClose, onEdit, onChanged, toast }: PageProps & { id: string; onClose: () => void; onEdit: (supplier: SupplierView) => void; onChanged: () => void }) {
  const { data: s, error, reload } = useApi(supplier(id));
  const [tab, setTab] = useState<'docs' | 'pay'>('docs');
  const [pay, setPay] = useState({ amount: 0, method: config.paymentMethods[0] ?? '', note: '' });
  const [, err, run] = useWrite(toast);
  async function addPayment(e: FormEvent) {
    e.preventDefault(); if (await run(() => paySupplier(id, pay), 'Đã ghi nhận thanh toán.')) { setPay({ ...pay, amount: 0, note: '' }); reload(); onChanged(); }
  }
  async function cancel(p: PaymentView) {
    if (!window.confirm(`Hủy khoản trả ${fmtMoney(p.amount)}? Nợ cần trả sẽ tăng lại.`)) return;
    if (await run(() => cancelPayment(id, p.id), 'Đã hủy khoản trả.')) { reload(); onChanged(); }
  }
  return <Modal wide title={s ? `${s.code} · ${s.name}` : 'Đang tải…'} onClose={onClose}
    footer={s && can('stock') && <><button className="button" onClick={() => onEdit(s)}>Sửa thông tin</button>
      <button className="button" onClick={() => navigate('/tra-hang-nhap/moi?supplier=' + s.id)}>Trả hàng</button>
      <button className="button primary" onClick={() => navigate('/nhap-hang/moi?supplier=' + s.id)}>Nhập hàng</button></>}>
    {error && <p className="form-error">{error}</p>}
    {s && <>
      <div className="gauge"><div className={s.payable > 0 ? 'bad' : ''}><span>Nợ cần trả</span><strong>{fmtMoney(s.payable)}</strong></div><div><span>Tổng đã nhập</span><strong>{fmtMoney(s.purchased)}</strong></div><div><span>Giao dịch gần nhất</span><strong>{fmtDate(s.last_activity) || '—'}</strong></div></div>
      <dl className="facts">
        <div><dt>Liên hệ</dt><dd>{s.contact || '—'}</dd></div><div><dt>Điện thoại</dt><dd>{s.phone ? <a href={'tel:' + s.phone.replace(/\s/g, '')}>{s.phone}</a> : '—'}</dd></div>
        <div><dt>Mã số thuế</dt><dd>{s.tax_code || '—'}</dd></div><div><dt>Địa chỉ</dt><dd>{s.address || '—'}</dd></div>
      </dl>
      <Tabs label="Phần xem" value={tab} onChange={setTab} tabs={[['docs', 'Lịch sử nhập, trả'], ['pay', 'Thanh toán']]} />
      {tab === 'docs' ? (s.documents.length ? <div className="list-scroll"><table className="table compact fold detail">
        <thead><tr><th>Số phiếu</th><th>Loại</th><th>Thời gian</th><th className="num">Giá trị</th><th>Trạng thái</th></tr></thead>
        <tbody>{s.documents.map((d) => <tr key={d.id}><td className="at-main"><Link to={DOC_TYPES[d.type].path + '?open=' + d.id}>{d.number}</Link></td><td className="at-sub">{DOC_TYPES[d.type].short}</td>
          <td className="at-low">{fmtDate(d.occurred_at)}</td><td className="num at-end">{fmtMoney(d.total)}</td><td className="at-side"><State tone={statusTone[d.status]}>{STATUS[d.status]}</State></td></tr>)}</tbody>
      </table></div> : <Empty>Chưa có giao dịch.</Empty>) : <>
        {can('stock&money') && <form className="pay-form" onSubmit={addPayment}>
          <Field label="Số tiền trả"><MoneyInput value={pay.amount} onChange={(v) => setPay({ ...pay, amount: v })} /></Field>
          <Field label="Hình thức"><select value={pay.method} onChange={(e) => setPay({ ...pay, method: e.target.value })}>
            {config.paymentMethods.map((m) => <option key={m}>{m}</option>)}</select></Field>
          <Field label="Ghi chú"><input value={pay.note} onChange={(e) => setPay({ ...pay, note: e.target.value })} maxLength={300} /></Field>
          <button className="button primary" disabled={!pay.amount}>Ghi nhận</button>
          {s.payable > 0 && <button type="button" className="linkish" onClick={() => setPay({ ...pay, amount: s.payable })}>Trả hết {fmtMoney(s.payable)}</button>}
        </form>}
        <Failure>{err}</Failure>
        {s.payments.length ? <table className="table compact fold detail"><thead><tr><th>Thời gian</th><th>Hình thức</th><th>Nội dung</th><th className="num">Số tiền</th></tr></thead>
          <tbody>{s.payments.map((p) => <tr key={p.id}><td className="at-low">{fmtDate(p.occurred_at)}</td><td className="at-main">{p.method}</td><td className="at-sub">{p.note}{!p.document_id && can('stock&cancel') && <> <button type="button" className="linkish" onClick={() => void cancel(p)}>Hủy</button></>}</td><td className="num at-end">{fmtMoney(p.amount)}</td></tr>)}</tbody></table>
          : <Empty>Chưa có thanh toán.</Empty>}
      </>}
    </>}
  </Modal>;
}

const areaOf = (s: SupplierView) => (s.address.split(',').at(-1) ?? '').trim();
export default function Suppliers({ config, toast }: PageProps) {
  const [open, setOpen] = useOpen('/nha-cung-cap');
  const { data, error, reload } = useApi(suppliers);
  const [q, setQ] = useState('');
  const [f, setF] = useState({ debt: '', active: '', activity: null as DateRange | null, area: '' });
  const [editing, setEditing] = useState<SupplierView | 'new' | null>(null);
  const [from, to] = dateRange(f.activity);
  const areas = [...new Set((data ?? []).map(areaOf).filter(Boolean))].sort();
  const rows = (data ?? []).filter((s) => (!f.debt || (f.debt === 'yes' ? s.payable > 0 : s.payable <= 0))
    && (!f.active || String(s.active) === f.active) && (!f.area || areaOf(s) === f.area)
    && (!from || (s.last_activity && s.last_activity >= from)) && (!to || (s.last_activity && s.last_activity < to))
    && normalize(`${s.code} ${s.name} ${s.phone} ${s.tax_code}`).includes(normalize(q)));
  return <>
    <PageHead title={config.labels.supplier}>{can('stock') && <button className="button primary" onClick={() => setEditing('new')}><Icon name="plus" size={17} />Thêm {config.labels.supplier.toLowerCase()}</button>}</PageHead>
    <List name="l-supplier" rows={data && rows.map((s) => ({ ...s, dim: !s.active }))} error={error} onOpen={(s) => setOpen(s.id)} search={{ q, onQ: setQ, placeholder: 'Tìm mã, tên, SĐT, MST', values: f, onChange: setF, fields: [
      { key: 'debt', label: 'Công nợ', type: 'segmented', options: [['yes', 'Còn nợ'], ['no', 'Hết nợ']] }, { key: 'activity', label: 'Giao dịch gần nhất', type: 'daterange' }, { key: 'active', label: 'Trạng thái', type: 'segmented', options: [['true', 'Đang giao dịch'], ['false', 'Ngừng']] }, { key: 'area', label: 'Khu vực', type: 'select', options: areas.map((a) => [a, a]) }] }}
      columns={[{ key: 'who', title: config.labels.supplier, at: 'main', width: '36%', cell: (s) => <Lead title={s.name} sub={s.code} /> }, { key: 'phone', title: 'Điện thoại', at: 'sub', cell: (s) => <Phone value={s.phone} /> }, { key: 'last', title: 'Gần nhất', at: 'side', width: 150, cell: (s) => <span className="quiet">{ago(s.last_activity)}</span> }, { key: 'bought', title: 'Đã nhập', num: true, width: 150, cell: (s) => <Money quiet value={s.purchased} /> }, { key: 'debt', title: 'Nợ cần trả', num: true, at: 'end', width: 150, cell: (s) => s.payable > 0 ? <b className="text-danger">{fmtMoney(s.payable)}</b> : <span className="muted">0</span> }]}
      foot={data && [`${rows.length} nhà cung cấp`, ['Tổng nợ cần trả', fmtMoney(rows.reduce((t, s) => t + Math.max(0, s.payable), 0))]]} none={{ icon: 'truck', title: 'Chưa có nhà cung cấp nào', note: 'Thêm nơi hay mua phụ tùng để theo dõi giá nhập và công nợ.' }} />
    {open && <SupplierDetail id={open} config={config} toast={toast} onChanged={reload}
      onClose={() => setOpen('')}
      onEdit={(s) => { setOpen(''); setEditing(s); }} />}
    {editing && <SupplierForm supplier={editing === 'new' ? null : editing} config={config} onClose={() => setEditing(null)}
      onSaved={() => { setEditing(null); reload(); toast('Đã lưu nhà cung cấp.'); }} />}
  </>;
}
