// One repair job, opened over whatever page the person was on: what was agreed, what left the store, what is left to pay.
import { useEffect, useState } from 'react';
import { Icon } from '../../kit/icons';
import { Field, Menu, Modal, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtDate, fmtDateTime, fmtMoney, fmtQty, qtyStep, toLocalInput } from '../../shared/format';
import { Link, navigate } from '../../shared/router';
import { can } from '../../shared/session';
import type { App, JobView, LineView } from '../../shared/types.gen';
import { usePrint } from '../sales/print';
import { job as jobView, step, type Steps } from './api';
import { Block, Choice, Facts, Failure, MoneyForm, paidSum, payAll, Payment, Phone, useWrite } from './bits';
import { PartTile, Plate, Stage, WorkTile } from './drawings';
import { digits, dueText, fmtKm, soon, STAGES, time, warrantyText, withOwn } from './labels';
import { JobPaper, PickSlip, type Paper } from './print';

/** The windows that open over a job. */
export type JobForms = '' | 'issue' | 'return' | 'deliver' | 'cancel' | 'collect' | 'refund';
type Act = <K extends keyof Steps>(action: K, data: Steps[K]) => Promise<void>;
interface StepProps { job: JobView; onClose: () => void; act: Act; busy: boolean; error: string }

const STEPS = [['received', 'Tiếp nhận'], ['quote', 'Khách duyệt'], ['working', 'Đang sửa'], ['ready', 'Chờ giao'], ['delivered', 'Đã giao']] as const;
function Progress({ job }: { job: JobView }) {
  if (job.stage === 'cancelled') return <p className="notice red">Phiếu đã hủy{job.reason && `: ${job.reason}`}</p>;
  const at = STEPS.findIndex(([k]) => k === (job.stage === 'parts' ? 'working' : job.stage)); const when = { received: job.received_at, quote: null, working: job.started_at, ready: job.ready_at, delivered: job.delivered_at };
  return <ol className="steps">{STEPS.map(([k, l], i) => { const then = when[k]; return <li key={k} className={i < at || job.stage === 'delivered' ? 'done' : i === at ? 'now ' + job.stage : ''}><b>{k === 'working' && job.stage === 'parts' ? STAGES.parts : l}</b>{i <= at && then && <small>{fmtDate(then).slice(0, 5)} {time(then)}</small>}</li>; })}</ol>;
}
const Fuel = ({ value }: { value: number }) => value < 0 ? null : <span className="fuel" role="img" aria-label={`Xăng ${value} trên 8`}>{Array.from({ length: 8 }, (_, i) => <i key={i} className={i < value ? 'on' : ''} />)}</span>;

type Sign = [tone: string, text: string] | null;
function Line({ line: l, open, onTick, pick, picked }: { line: LineView; open?: boolean; onTick?: ((line: LineView) => void) | null; pick?: ((id: string) => void) | null; picked?: boolean }) {
  const part = l.kind === 'part'; const state: Sign = l.state === 'declined' ? ['quiet', 'Khách chưa làm'] : l.state === 'proposed' ? null : !part ? null : l.left <= 0 ? ['ok', `Đã xuất ${fmtQty(l.issued)}`] : l.short > 0 ? ['bad', `Thiếu ${fmtQty(l.short)} ${l.unit}`] : ['wait', l.issued ? `Đã xuất ${fmtQty(l.issued)}/${fmtQty(l.qty)}` : 'Chờ xuất kho'];
  return <li className={'line ' + l.state}>
    {pick ? <input type="checkbox" checked={picked} aria-label={'Khách đồng ý ' + l.name} onChange={() => pick(l.id)} /> : open && l.state === 'approved' ? <button type="button" className={'tick' + (l.done ? ' on' : '')} aria-pressed={l.done} aria-label={(l.done ? 'Bỏ đánh dấu ' : 'Đã làm xong ') + l.name} disabled={!onTick} onClick={() => onTick?.(l)}><Icon name="check" size={16} /></button> : part ? <PartTile category={l.category ?? l.name} size={34} /> : <WorkTile size={34} />}
    <div><b>{l.name}</b><small>{[l.code, part && l.shelf && `kệ ${l.shelf}`, l.technician, l.note].filter(Boolean).join(' · ')}</small>
      {(state || l.warranty || l.fit === 'no') && <span className="line-tags">{state && <em className={state[0]}>{state[1]}</em>}{l.warranty && <em className="ok">Bảo hành, miễn phí</em>}{l.fit === 'no' && l.state !== 'declined' && <em className="wait">Không ghi cho dòng xe này</em>}</span>}</div>
    <div className="num"><b>{l.warranty ? '0' : fmtMoney(l.amount)}</b><small>{fmtQty(l.qty)} × {fmtMoney(l.unit_price)}{l.discount_pct > 0 && ` −${fmtQty(l.discount_pct)}%`}</small></div></li>;
}

const partOf = (l: LineView) => l.item_id ?? '';
function PartsForm({ job, back, onClose, act, busy, error }: StepProps & { back?: boolean }) {
  const lines = job.lines.filter((l) => l.kind === 'part' && l.state === 'approved' && (back ? l.issued > 0 : l.left > 0)); const [qty, setQty] = useState<Record<string, number | string>>(() => Object.fromEntries(lines.map((l) => [partOf(l), back ? 0 : Math.max(0, Math.min(l.left, l.stock))])));
  const total = lines.filter((l) => Number(qty[partOf(l)]) > 0).length;
  return <Modal title={back ? 'Trả phụ tùng về kho' : 'Xuất phụ tùng cho xe'} onClose={onClose} sub={<span className="muted">{job.plate} · {job.warehouse_name}</span>} footer={<><button className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" disabled={busy || !total} onClick={() => void act(back ? 'return' : 'issue', { lines: lines.map((l) => ({ item_id: partOf(l), qty: Number(qty[partOf(l)]) || 0 })) })}>{back ? 'Nhận lại' : 'Xuất'} {total} mã</button></>}>
    <ul className="lines-list">{lines.map((l) => { const max = back ? l.issued : l.left; const low = !back && Number(qty[partOf(l)]) > l.stock; return <li className="line" key={l.id}><span className="shelf">{l.shelf || '—'}</span><div><b>{l.name}</b><small className={low ? 'text-danger' : ''}>{back ? `Thợ đang giữ ${fmtQty(l.issued)} ${l.unit}` : `Cần ${fmtQty(l.left)}, trong kho ${fmtQty(l.stock)} ${l.unit}`}</small></div>
      <input className="num-input" type="number" min="0" max={max} step={qtyStep()} aria-label={'Số lượng ' + l.name} value={qty[partOf(l)]} onChange={(e) => setQty({ ...qty, [partOf(l)]: e.target.value })} /></li>; })}</ul>
    {!back && lines.some((l) => l.stock < l.left) && <p className="notice">Phần còn thiếu nằm ở <Link to="/can-nhap">danh sách cần nhập</Link>.</p>}<Failure>{error}</Failure></Modal>;
}

const addMonths = (n: number) => { const d = new Date(); const day = d.getDate(); d.setDate(1); d.setMonth(d.getMonth() + n); d.setDate(Math.min(day, new Date(d.getFullYear(), d.getMonth() + 1, 0).getDate())); return toLocalInput(d.toISOString()).slice(0, 10); };
function DeliverForm({ job, config, onClose, act, busy, error }: StepProps & { config: App }) {
  const type = config.vehicleTypes.find((t) => t.id === job.vehicle_type) ; const base = type?.next_km || 5000; const every = type?.next_months || 6; const plans = [1, 2].map((k) => ({ id: String(k), km: base * k, months: every * k }));
  const [pay, setPay] = useState(payAll(config, job.remaining)); const [plan, setPlan] = useState('1'); const [next, setNext] = useState({ km: job.km ? job.km + base : 0, date: addMonths(every) }); const paid = paidSum(pay);
  const choose = (k: string) => { setPlan(k); const p = plans.find((x) => x.id === k); setNext(p ? { km: job.km ? job.km + p.km : 0, date: addMonths(p.months) } : { km: 0, date: '' }); };
  return <Modal title={`Giao xe ${job.plate}`} onClose={onClose} footer={<><button className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" form="deliver-form" disabled={busy || paid > job.remaining}>{paid ? `Thu ${fmtMoney(paid)} và giao xe` : 'Giao xe'}</button></>}>
    <form id="deliver-form" className="stack" onSubmit={(e) => { e.preventDefault(); void act('deliver', { pay: pay.filter((p) => p.amount > 0), next_km: next.km, next_date: next.date }); }}>
      <div className="due-box"><span>{job.paid > 0 ? `Tổng ${fmtMoney(job.total)}, đã cọc ${fmtMoney(job.paid)}` : 'Khách cần trả'}</span><strong>{fmtMoney(job.remaining)}</strong></div>
      {job.remaining > 0 && <Payment config={config} due={job.remaining} value={pay} onChange={setPay} content={`${job.number} ${job.plate}`} />}
      {paid < job.remaining && <p className="notice">Khách còn nợ {fmtMoney(job.remaining - paid)}.</p>}{paid > job.remaining && <p className="notice red">Số tiền lớn hơn số còn phải thu.</p>}
      <Block title="Hẹn bảo dưỡng lần sau"><Choice label="Hẹn bảo dưỡng" value={plan} options={[...plans.map((p) => [p.id, `${fmtKm(p.km)} hoặc ${p.months} tháng`] as const), ['0', 'Không hẹn'] as const]} onChange={choose} />
        {plan !== '0' && <div className="form-grid"><Field label="Ngày"><input type="date" value={next.date} onChange={(e) => setNext({ ...next, date: e.target.value })} /></Field><Field label="Hoặc khi đồng hồ tới"><input inputMode="numeric" value={next.km ? fmtMoney(next.km) : ''} placeholder="Km" onChange={(e) => setNext({ ...next, km: Number(digits(e.target.value)) || 0 })} /></Field></div>}</Block>
      <Failure>{error}</Failure></form></Modal>;
}
function CancelForm({ job, onClose, act, busy, error }: StepProps) {
  const [reason, setReason] = useState(''); const back = job.lines.some((l) => l.issued > 0);
  return <Modal title={`Hủy phiếu ${job.number}`} onClose={onClose} footer={<><button className="button" onClick={onClose}>Giữ lại</button><button className="button danger" disabled={busy || !reason.trim()} onClick={() => void act('cancel', { reason })}>Hủy phiếu</button></>}>
    <div className="stack">{back && <p className="notice">Phụ tùng đã xuất sẽ được nhận lại vào kho.</p>}<Field label="Lý do"><input autoFocus value={reason} maxLength={300} onChange={(e) => setReason(e.target.value)} /></Field><Failure>{error}</Failure></div></Modal>;
}

// What left the store, what came back and what was paid, in the order it happened.
interface PaperLine { id: string; what: string; number: string; occurred_at: string; about: string; cancelled?: boolean; to?: string | false; amount?: number; refund?: boolean }
const papersOf = (j: JobView): PaperLine[] => {
  const goods = (lines: { name: string; qty: number }[]) => lines.map((l) => `${l.name} × ${fmtQty(l.qty)}`).join(', ');
  return [...j.issues.map((d) => ({ id: d.id, what: 'Xuất kho', number: d.number, occurred_at: d.occurred_at, about: goods(d.lines), cancelled: d.status === 'cancelled', to: can('stock|issue') && '/xuat-kho?open=' + d.id })),
    ...j.returns.map((d) => ({ id: d.id, what: 'Trả về kho', number: d.number, occurred_at: d.occurred_at, about: goods(d.lines) })),
    ...j.receipts.map((r) => ({ id: r.id, what: r.kind === 'refund' ? 'Hoàn tiền' : 'Thu tiền', number: r.number, occurred_at: r.occurred_at, about: [r.method, r.note].filter(Boolean).join(' · '), cancelled: r.cancelled, amount: r.amount, refund: r.kind === 'refund' }))].sort((a, b) => a.occurred_at.localeCompare(b.occurred_at));
};
const SAID = { issue: 'Đã xuất phụ tùng, tồn kho đã trừ.', return: 'Đã nhận phụ tùng về kho.', ready: 'Xe đã sửa xong, chờ giao.', deliver: 'Đã giao xe.', cancel: 'Đã hủy phiếu.', start: 'Xe đã vào sửa.', rework: 'Đã chuyển lại đang sửa.', reopen: 'Đã mở lại phiếu.', answer: 'Đã ghi ý kiến của khách.', assign: 'Đã lưu.', tick: '' };
type Next = [label: string, act: () => void];
export function JobSheet({ id, start = '', config, toast, onClose, onChanged }: PageProps & { id: string; start?: JobForms; onClose: () => void; onChanged: () => void }) {
  const { data: j, error: failed, reload } = useApi(jobView(id)); const [form, setForm] = useState(start); const [off, setOff] = useState<string[]>([]); const [busy, error, run, setError] = useWrite(toast); const [slip, print] = usePrint();
  useEffect(() => setError(''), [form]);
  const act: Act = async (action, data) => { const out = await run(() => step(id, action, data), SAID[action]); if (out) { setForm(''); setOff([]); reload(); onChanged(); } };
  const saved = () => { setForm(''); reload(); onChanged(); };
  if (!j) return <Modal sheet title={failed || 'Phiếu sửa chữa'} onClose={onClose} />;
  const open = ['received', 'working'].includes(j.status); const waiting = j.lines.filter((l) => l.state === 'proposed'); const agreed = j.lines.filter((l) => l.state === 'approved'); const no = j.lines.filter((l) => l.state === 'declined'); const yes = waiting.filter((l) => !off.includes(l.id)); const left = agreed.filter((l) => l.left > 0); const stocked = left.filter((l) => l.stock > 0); const held = agreed.some((l) => l.issued > 0);
  const edit = () => navigate(`/phieu-sua/${id}/sua`); const paper = (kind: Paper) => print(<JobPaper kind={kind} job={j} config={config} />, 'paper'); const working = can('jobs|work');
  // One clear next step for the person looking at it; everything else is in the menu.
  const next: Next | null = !open && j.status !== 'ready' ? (j.debt > 0 && can('money') ? ['Thu nợ ' + fmtMoney(j.debt), () => setForm('collect')] : null)
    : j.status === 'ready' ? (can('jobs') ? ['Giao xe và thu tiền', () => setForm('deliver')] : null)
    : waiting.length ? (can('jobs') ? [yes.length ? `Khách đồng ý ${yes.length}/${waiting.length} hạng mục` : 'Khách chưa làm hạng mục nào', () => void act('answer', { accept: yes.map((l) => l.id), decline: waiting.filter((l) => off.includes(l.id)).map((l) => l.id) })] : null)
    : !j.lines.length ? (can('jobs') ? ['Lập báo giá', edit] : null)
    : stocked.length && can('issue') ? [`Xuất ${stocked.length} phụ tùng`, () => setForm('issue')]
    : j.status === 'received' ? (working ? ['Bắt đầu sửa', () => void act('start', {})] : null) : !left.length && working ? ['Báo sửa xong', () => void act('ready', {})] : null;
  const w = j.vehicle; const free = w.warranty.filter((x) => x.job_id !== j.id);
  return <><Modal sheet className="job-sheet" title={`Phiếu ${j.number}`} onClose={onClose} sub={<Stage stage={j.stage}>{STAGES[j.stage]}</Stage>} footer={<>
      <Menu items={[can('jobs') && open && { label: 'Sửa phiếu, thêm hạng mục', onClick: edit }, can('issue') && open && held && { label: 'Trả phụ tùng về kho', onClick: () => setForm('return') }, left.length > 0 && can('issue') && { label: 'In phiếu lấy hàng', onClick: () => print(<PickSlip job={j} config={config} />) }, can('money') && open && { label: 'Thu tiền đặt cọc', onClick: () => setForm('collect') }, can('money') && j.paid > 0 && (open || j.status === 'ready') && { label: 'Hoàn tiền cho khách', onClick: () => setForm('refund') },
        working && j.status === 'ready' && { label: 'Chuyển lại đang sửa', onClick: () => void act('rework', {}) }, j.status === 'delivered' && can('jobs') && { label: 'Mở lại phiếu', onClick: () => void act('reopen', {}) }, (open || j.status === 'ready') && can('jobs') && { label: 'Hủy phiếu', danger: true, onClick: () => setForm('cancel') }]} />
      <Menu label="In" items={[can('jobs') && { label: 'Phiếu tiếp nhận xe', onClick: () => paper('intake') }, can('jobs') && j.lines.length > 0 && { label: 'Báo giá', onClick: () => paper('quote') }, can('jobs|money') && agreed.length > 0 && { label: 'Phiếu quyết toán', onClick: () => paper('bill') }]} />
      {next && <button className="button primary" disabled={busy} onClick={next[1]}>{next[0]}</button>}</>}>
    <div className="job-hero"><Plate big plate={j.plate} color={j.plate_color} type={j.vehicle_type} /><div><Link to={'/xe?open=' + j.vehicle_id}>{j.vehicle_name}{j.vehicle_color && `, ${j.vehicle_color.toLowerCase()}`}</Link><p>{j.customer_name}<small><Phone value={j.customer_phone} /></small></p></div>
      <div className="job-total"><span>{waiting.length && !j.total ? 'Báo giá' : 'Tổng'}</span><strong>{fmtMoney(j.total || j.proposed_total)}</strong>{j.status !== 'cancelled' && j.paid > 0 && <small>{j.remaining ? `còn ${fmtMoney(j.remaining)}` : 'đã thu đủ'}</small>}</div></div>
    <Progress job={j} /><Failure>{!form && error}</Failure>
    {j.customer.receivable - Math.max(0, j.debt) > 0 && can('jobs|money') && <p className="notice">Khách còn nợ {fmtMoney(j.customer.receivable - Math.max(0, j.debt))} từ trước.</p>}
    {open && working && <div className="assign"><Field label="Thợ chính"><select value={j.technician} onChange={(e) => void act('assign', { technician: e.target.value })}><option value="">Chưa giao</option>{withOwn(config.technicians, j.technician).map((t) => <option key={t}>{t}</option>)}</select></Field>
      <Field label="Khoang"><select value={j.bay} onChange={(e) => void act('assign', { bay: e.target.value })}><option value="">Chưa xếp</option>{withOwn(config.bays, j.bay).map((t) => <option key={t}>{t}</option>)}</select></Field>
      {([['planned_at', 'Giờ vào sửa', false], ['promised_at', j.late ? 'Hẹn giao, đã trễ' : 'Hẹn giao', j.late]] as const).map(([k, label, bad]) => <Field key={k} label={label}><input type="datetime-local" className={bad ? 'invalid' : ''} key={j[k]} defaultValue={j[k] ? toLocalInput(j[k]) : ''} onBlur={(e) => { const v = e.target.value ? new Date(e.target.value).toISOString() : ''; if (v !== (j[k] || '')) void act('assign', { [k]: v }); }} /></Field>)}</div>}
    <Facts rows={[['Yêu cầu của khách', j.complaint], ['Chẩn đoán', j.diagnosis], ['Tình trạng xe', j.condition], ['Số km', fmtKm(j.km)], ['Xăng', j.fuel >= 0 && <Fuel value={j.fuel} />], ['Cố vấn', j.adviser], !open && ['Thợ chính', j.technician], !open && ['Hẹn giao', soon(j.promised_at)], ['Ghi chú', j.note]]} />
    {waiting.length > 0 && <Block className="quote" title="Chờ khách duyệt" note={fmtMoney(yes.reduce((n, l) => n + l.amount, 0))}><ul className="lines-list">{waiting.map((l) => <Line key={l.id} line={l} pick={can('jobs') && open ? (x: string) => setOff(off.includes(x) ? off.filter((y) => y !== x) : [...off, x]) : null} picked={!off.includes(l.id)} />)}</ul>{can('jobs') && open && <p className="muted small">Mục bỏ chọn được ghi là khách chưa làm và nhắc lại ở lần sau.</p>}</Block>}
    {(['part', 'service'] as const).map((kind) => { const rows = agreed.filter((l) => l.kind === kind); return rows.length > 0 && <Block key={kind} title={kind === 'part' ? 'Phụ tùng' : 'Công việc'} note={fmtMoney(kind === 'part' ? j.parts : j.labour)}><ul className="lines-list">{rows.map((l) => <Line key={l.id} line={l} open={open && kind === 'service'} onTick={working ? tick : null} />)}</ul></Block>; })}
    {no.length > 0 && <Block title="Khách chưa làm"><ul className="lines-list">{no.map((l) => <Line key={l.id} line={l} />)}</ul></Block>}
    {!j.lines.length && <div className="blank"><p>Chưa có hạng mục nào. Kiểm tra xe rồi lập báo giá.</p></div>}
    {j.total > 0 && <dl className="totals">{(j.discount > 0 || j.tax > 0) && <><div><dt>Phụ tùng và công</dt><dd>{fmtMoney(j.parts + j.labour)}</dd></div>{j.discount > 0 && <div><dt>Giảm giá</dt><dd>−{fmtMoney(j.discount)}</dd></div>}{j.tax > 0 && <div><dt>VAT {j.tax_rate}%</dt><dd>{fmtMoney(j.tax)}</dd></div>}</>}
      <div className="strong"><dt>Tổng cộng</dt><dd>{fmtMoney(j.total)}</dd></div>{j.paid > 0 && <div><dt>{j.status === 'delivered' ? 'Đã thu' : 'Đã đặt cọc'}</dt><dd>{fmtMoney(j.paid)}</dd></div>}{j.remaining > 0 && <div className={j.status === 'delivered' ? 'text-danger' : ''}><dt>{j.status === 'delivered' ? 'Còn nợ' : 'Còn phải thu'}</dt><dd>{fmtMoney(j.remaining)}</dd></div>}
      {j.profit !== undefined && ['ready', 'delivered'].includes(j.stage) && <div className="muted"><dt>Lãi gộp, sau giá vốn {fmtMoney(j.cost)}</dt><dd>{fmtMoney(j.profit)}</dd></div>}</dl>}
    {open && (free.length > 0 || w.advised.length > 0) && <Block title="Từ các lần trước"><ul className="hints">{free.map((x) => <li key={x.id}><Icon name="shield" size={17} /><span>{x.name} còn bảo hành{x.until && ` đến ${fmtDate(x.until)}`}{x.until_km > 0 && `${x.until ? ' hoặc' : ' đến'} ${fmtKm(x.until_km)}`}<small>{x.number}</small></span></li>)}{w.advised.map((x) => <li key={x.id}><Icon name="note" size={17} /><span>Đã khuyên làm: {x.name}<small>{x.number}, {fmtDate(x.delivered_at)}</small></span></li>)}</ul></Block>}
    {(j.issues.length > 0 || j.returns.length > 0 || j.receipts.length > 0) && <Block title="Chứng từ"><ul className="papers">{papersOf(j).map((d) => <li key={d.id} className={d.cancelled ? 'dim' : ''}><div><b>{d.what}</b> {d.to ? <Link to={d.to}>{d.number}</Link> : d.number}<small>{fmtDateTime(d.occurred_at)}{d.cancelled && ' · đã hủy'}{d.about && ` · ${d.about}`}</small></div>{d.amount !== undefined && <span className="num">{d.refund && '−'}{fmtMoney(d.amount)}</span>}</li>)}</ul></Block>}
    {j.status === 'delivered' && <Facts rows={[['Bảo dưỡng tiếp theo', [w.next_date && fmtDate(w.next_date), w.next_km > 0 && fmtKm(w.next_km)].filter(Boolean).join(' hoặc ') + (w.due_in !== null ? `, ${dueText(w.due_in)}` : '')], ['Bảo hành', agreed.filter((l) => warrantyText(l)).map((l) => `${l.name}: ${warrantyText(l)}`).join('. ')]]} />}
  </Modal>
    {form === 'issue' && <PartsForm job={j} onClose={() => setForm('')} act={act} busy={busy} error={error} />}{form === 'return' && <PartsForm back job={j} onClose={() => setForm('')} act={act} busy={busy} error={error} />}
    {form === 'deliver' && <DeliverForm job={j} config={config} onClose={() => setForm('')} act={act} busy={busy} error={error} />}{form === 'cancel' && <CancelForm job={j} onClose={() => setForm('')} act={act} busy={busy} error={error} />}
    {form === 'collect' && <MoneyForm config={config} job={j} max={j.remaining} toast={toast} onClose={() => setForm('')} onSaved={saved} />}{form === 'refund' && <MoneyForm kind="refund" config={config} job={j} max={j.paid} toast={toast} onClose={() => setForm('')} onSaved={saved} />}{slip}</>;
  async function tick(l: LineView) { const out = await run(() => step(id, 'tick', { line: l.id, done: !l.done })); if (out) { reload(); onChanged(); } }
}
