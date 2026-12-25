// Small pieces that several pages of the garage share.
import { useEffect, useState, type FormEvent, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { Field, Modal, MoneyInput, useForm, type PageProps, type Toast } from '../../kit/ui';
import { message, useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import { navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { App, GarageCustomerRow, JobView, MoneyKind, NumberInput } from '../../shared/types.gen';
import { qrPath, transferPayload } from '../sales/transfer';
import { collectDebt, customers, saveCustomer, saveReceipt } from './api';
import { Plate } from './drawings';
import { makesOf } from './labels';

type No = false | null | undefined | 0 | '';
export const Block = ({ title, note, action, children, className = '' }: { title: string; note?: ReactNode; action?: ReactNode; children: ReactNode; className?: string }) => <section className={'block ' + className}><header><h3>{title}</h3>{note && <span className="muted">{note}</span>}{action}</header>{children}</section>;
export const Facts = ({ rows }: { rows: (readonly [label: string, value: ReactNode] | No)[] }) => <dl className="facts">{rows.map((r) => r && r[1] ? <div key={r[0]}><dt>{r[0]}</dt><dd>{r[1]}</dd></div> : null)}</dl>;
export const Phone = ({ value }: { value: string }) => value ? <a className="tel" href={'tel:' + value.replace(/\s/g, '')} onClick={(e) => e.stopPropagation()}>{value}</a> : null;
export const Choice = <K extends string>({ value, options, onChange, label }: { value: K; options: (readonly [value: K, label: string])[]; onChange: (value: K) => void; label: string }) => <div className="pills" role="group" aria-label={label}>{options.map(([k, l]) => <button key={k} type="button" aria-pressed={k === value} onClick={() => onChange(k)}>{l}</button>)}</div>;
export const Car = ({ car, sub }: { car: { plate: string; plate_color: string; name: string }; sub?: ReactNode }) => <div className="car"><Plate plate={car.plate} color={car.plate_color} /><div><b>{car.name}</b>{sub && <small>{sub}</small>}</div></div>;
export const Failure = ({ children }: { children: ReactNode }) => children ? <p className="form-error" role="alert">{children}</p> : null;

/** What is open over a list stands in the address, so that a link or the back button finds it. */
export function useOpen(path: string) {
  const open = useParam('open') ?? ''; const show = (id: string) => { replaceUrl(path + (id ? '?open=' + id : '')); navigateSoft(); };
  return [open, show] as const;
}
/** Customers book while the page is open: it looks again when somebody comes back to it, and every minute. */
export function useFresh(reload: () => void) {
  useEffect(() => {
    const look = () => { if (document.visibilityState === 'visible') reload(); }; const timer = window.setInterval(look, 60_000);
    window.addEventListener('focus', look); window.addEventListener('flint-changed', look); return () => { clearInterval(timer); window.removeEventListener('focus', look); window.removeEventListener('flint-changed', look); };
  }, [reload]);
}
/** Sends one change at a time: what went wrong stands on the page, what went well is said in a toast. The answer is null after a failure. */
export function useWrite(toast: Toast) {
  const [busy, setBusy] = useState(false); const [error, setError] = useState('');
  async function run<T>(fn: () => Promise<T>, said?: string | ((out: T) => string)): Promise<T | null> { setBusy(true); setError(''); try { const out = await fn(); if (said) toast(typeof said === 'function' ? said(out) : said); return out; } catch (e) { setError(message(e)); return null; } finally { setBusy(false); } }
  return [busy, error, run, setError] as const;
}

export function TransferQr({ config, amount, content }: { config: App; amount: number; content: string }) {
  const t = config.transfer; if (!t.bin || !t.account || !amount) return null; const qr = qrPath(transferPayload({ ...t, amount, content }));
  return <figure className="qr"><svg viewBox={`-3 -3 ${qr.size + 6} ${qr.size + 6}`} role="img" aria-label="Mã QR chuyển khoản"><path d={qr.d} /></svg><figcaption>Khách quét để chuyển <b>{fmtMoney(amount)}</b>{t.name}<br />{t.account} · {content}</figcaption></figure>;
}
export interface Paid { amount: number; method: string }
export const payAll = (config: App, amount: number): Paid[] => [{ amount, method: config.paymentMethods[0] ?? '' }];
export const paidSum = (list: Paid[]) => list.reduce((n, p) => n + p.amount, 0);
// One or two ways of paying. The first line follows what is left to pay until someone types into it.
export function Payment({ config, due, value, onChange, content }: { config: App; due: number; value: Paid[]; onChange: (value: Paid[]) => void; content: string }) {
  const total = paidSum(value); const set = (i: number, v: Partial<Paid>) => onChange(value.map((p, j) => j === i ? { ...p, ...v } : p)); const transfer = value.find((p) => p.method === config.transferMethod); const first = value[0]?.method ?? '';
  return <div className="payment">{value.map((p, i) => <div key={i} className="pay-row"><MoneyInput value={p.amount} aria-label="Số tiền" onChange={(amount) => set(i, { amount })} /><Choice label="Hình thức" value={p.method} options={config.paymentMethods.map((m) => [m, m])} onChange={(method) => set(i, { method })} /></div>)}
    <p className="pay-links">{total !== due && due > 0 && <button type="button" className="linkish" onClick={() => onChange([{ method: first, amount: due }])}>Trả đủ {fmtMoney(due)}</button>}
      {value.length < 2 && total > 0 && total < due && <button type="button" className="linkish" onClick={() => onChange([...value, { amount: due - total, method: config.paymentMethods.find((m) => m !== first) ?? first }])}>Trả thêm bằng cách khác</button>}</p>
    {transfer && <TransferQr config={config} amount={transfer.amount} content={content} />}</div>;
}

// A deposit, a payment for a job, or money given back; or an old debt that belongs to no job.
type Payer = { job: JobView; customer?: undefined } | { customer: Pick<GarageCustomerRow, 'id' | 'code' | 'name'>; job?: undefined };
export function MoneyForm({ config, job, customer, kind = 'collect', max, onClose, onSaved, toast }: PageProps & Payer & { kind?: MoneyKind; max: number; onClose: () => void; onSaved: () => void }) {
  const [pay, setPay] = useState(payAll(config, max)); const [note, setNote] = useState(''); const [busy, error, run] = useWrite(toast);
  const refund = kind === 'refund'; const total = paidSum(pay); const deposit = job && ['received', 'working'].includes(job.status); const title = refund ? 'Hoàn tiền cho khách' : customer ? 'Thu nợ' : deposit ? 'Thu tiền đặt cọc' : 'Thu tiền';
  async function save(e: FormEvent) {
    e.preventDefault(); e.stopPropagation();
    const ok = await run(async () => { for (const p of pay.filter((x) => x.amount > 0)) await (customer ? collectDebt(customer.id, { ...p, note }) : saveReceipt({ ...p, note, kind, job_id: job.id })); return true; }, `${refund ? 'Đã hoàn' : 'Đã thu'} ${fmtMoney(total)}.`); if (ok) onSaved();
  }
  return <Modal title={title} onClose={onClose} sub={<span className="muted">{job ? `${job.number} · ${job.plate}` : customer.name}{max > 0 && ` · ${refund ? 'hoàn tối đa' : 'còn phải thu'} ${fmtMoney(max)}`}</span>} footer={<><button className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" form="money-form" disabled={busy || !total}>{refund ? 'Hoàn' : 'Thu'} {fmtMoney(total)}</button></>}>
    <form id="money-form" className="stack" onSubmit={save}><Payment config={config} due={max} value={pay} onChange={setPay} content={job ? `${job.number} ${job.plate}` : `${customer.code} tra no`} />
      <Field label="Ghi chú"><input value={note} maxLength={300} onChange={(e) => setNote(e.target.value)} /></Field><Failure>{error}</Failure></form></Modal>;
}

// Every part of a job that has something to say about time: late is loud, the rest is quiet.
export const Due = ({ job, children }: { job: { late: boolean }; children: ReactNode }) => <span className={'due' + (job.late ? ' late' : '')}><Icon name="clock" size={15} />{children}</span>;
export const Bar = ({ value, total }: { value: number; total: number }) => <span className="bar " role="img" aria-label={`${value} trên ${total}`}><i style={{ width: (total ? Math.min(100, value / total * 100) : 0) + '%' }} /></span>;

// Make and model with suggestions; people may type what is not in the list.
export interface Made { type: string; make?: string; model?: string }
export function MakeModel({ config, value, onChange }: { config: App; value: Made; onChange: (value: { make?: string; model?: string }) => void }) {
  const makes = makesOf(config, value.type); const typed = (value.make ?? '').trim().toLowerCase(); const own = makes.find((m) => m.name.toLowerCase() === typed);
  return <><Field label="Hãng xe"><input list="makes" value={value.make ?? ''} maxLength={40} onChange={(e) => onChange({ make: e.target.value })} /><datalist id="makes">{makes.map((m) => <option key={m.name} value={m.name} />)}</datalist></Field>
    <Field label="Dòng xe"><input list="models" value={value.model ?? ''} maxLength={60} onChange={(e) => onChange({ model: e.target.value })} /><datalist id="models">{own?.models.map((m) => <option key={m} value={m} />)}</datalist></Field></>;
}
const PLATE_COLORS = [['white', 'Trắng'], ['yellow', 'Vàng'], ['blue', 'Xanh'], ['red', 'Đỏ']] as const;
export interface CarValue extends Made { plate: string; plate_color?: string; year?: NumberInput }
export function CarFields({ config, value, onChange }: { config: App; value: CarValue; onChange: (value: Partial<CarValue>) => void }) {
  return <><Field label="Biển số"><input className="plate-input" value={value.plate} required maxLength={20} autoCapitalize="characters" onChange={(e) => onChange({ plate: e.target.value.toUpperCase() })} /></Field>
    <div className="field"><span>Loại xe</span><Choice label="Loại xe" value={value.type} options={config.vehicleTypes.map((t) => [t.id, t.label])} onChange={(type) => onChange({ type })} /></div>
    <MakeModel config={config} value={value} onChange={onChange} />
    <Field label="Đời xe"><input type="number" min="1950" max="2100" value={value.year ?? ''} onChange={(e) => onChange({ year: e.target.value })} /></Field>
    <Field label="Màu biển"><select value={value.plate_color ?? 'white'} onChange={(e) => onChange({ plate_color: e.target.value })}>{PLATE_COLORS.map(([k, l]) => <option key={k} value={k}>{l}</option>)}</select></Field></>;
}

type CustomerFields = Pick<GarageCustomerRow, 'code' | 'name' | 'phone' | 'address' | 'tax_code' | 'note' | 'opening_receivable' | 'active'>;
export function CustomerForm({ customer, onClose, onSaved, toast }: { customer?: CustomerFields & { id: string }; onClose: () => void; onSaved: (id: string) => void; toast: Toast }) {
  const { form, on } = useForm<CustomerFields>(customer ?? { code: '', name: '', phone: '', address: '', tax_code: '', note: '', opening_receivable: 0, active: true }); const [busy, error, run] = useWrite(toast);
  async function save(e: FormEvent) { e.preventDefault(); e.stopPropagation(); const { code, name, phone, address, tax_code, note, opening_receivable, active } = form; const out = await run(() => saveCustomer(customer?.id, { code, name, phone, address, tax_code, note, opening_receivable, active }), 'Đã lưu khách.'); if (out) onSaved(out.id); }
  return <Modal title={customer ? 'Sửa khách' : 'Thêm khách'} onClose={onClose} footer={<><button className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" form="customer-form" disabled={busy}>Lưu</button></>}>
    <form id="customer-form" className="form-grid" onSubmit={save}><Field label="Tên khách"><input value={form.name} onChange={on('name')} required maxLength={200} autoFocus /></Field><Field label="Điện thoại"><input value={form.phone} onChange={on('phone')} maxLength={60} inputMode="tel" /></Field>
      <Field label="Địa chỉ" wide><input value={form.address} onChange={on('address')} maxLength={300} /></Field><Field label="Mã số thuế" hint="Khi khách cần hóa đơn"><input value={form.tax_code} onChange={on('tax_code')} maxLength={40} /></Field>
      <Field label="Nợ đầu kỳ" hint="Nợ có trước khi dùng phần mềm"><MoneyInput value={form.opening_receivable} onChange={on('opening_receivable')} /></Field><Field label="Ghi chú" wide><textarea rows={2} value={form.note} onChange={on('note')} maxLength={1000} /></Field>
      {customer && <label className="check wide"><input type="checkbox" checked={form.active} onChange={on('active')} />Đang giao dịch</label>}<div className="wide"><Failure>{error}</Failure></div></form></Modal>;
}
/** The owner of a vehicle: found by name or phone. The phone number stands under the name. */
export function useCustomers() {
  const { data, reload } = useApi(can('jobs|money|reports') ? customers : null);
  return { options: (data ?? []).filter((c) => c.active).map((c) => ({ id: c.id, label: c.name, sub: [c.phone, c.vehicles.map((v) => v.plate).join(', ')].filter(Boolean).join(' · ') })), reload };
}
