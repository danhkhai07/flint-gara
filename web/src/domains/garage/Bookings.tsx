// Vehicles that still have to come: who booked, for what, and whether the garage has answered. One button on each line takes the next step.
import { useState, type FormEvent } from 'react';
import { Icon } from '../../kit/icons';
import { useCards } from '../../kit/motion';
import { Field, Menu, Modal, PageHead, type PageProps, type Toast } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtDateTime, fmtQty, toLocalInput } from '../../shared/format';
import { Link, navigate } from '../../shared/router';
import { can } from '../../shared/session';
import { BASE } from '../../shared/site';
import type { BookingRow } from '../../shared/types.gen';
import { qrPath } from '../sales/transfer';
import { booking, bookings, bookingStep, cancelBooking, receiveBooking, saveBooking, services as serviceList } from './api';
import { Choice, Facts, Failure, MakeModel, Phone, useFresh, useOpen, useWrite } from './bits';
import { Plate } from './drawings';
import { BOOKINGS, dayName, firstType, time } from './labels';

const PAGE = '/dat-lich';
const linkTo = (code = '') => window.location.origin + BASE + PAGE + (code && '?ma=' + code);
const expected = (b: BookingRow) => b.status === 'waiting' || b.status === 'confirmed';
const wish = (b: BookingRow) => [b.kinds.join(', '), b.complaint].filter(Boolean).join('. ') || 'Chưa nói cần làm gì';
const spaced = (phone: string) => phone.replace(/^(\d{4})(\d{3})(\d{3,4})$/, '$1 $2 $3');
const next = (day: string) => new Date(Date.parse(day + 'T00:00:00Z') + 864e5).toISOString().slice(0, 10);
async function copy(text: string, toast: Toast, said: string) { try { await navigator.clipboard.writeText(text); toast(said); } catch { toast('Trình duyệt không cho sao chép. Hãy chép tay link này.', 'error'); } }

function useSteps(toast: Toast, done: () => void) {
  const [busy, error, run] = useWrite(toast); const then = async (p: Promise<unknown>) => { if (await p) done(); };
  return { busy, error,
    confirm: (b: BookingRow) => then(run(() => bookingStep(b.id, 'confirm'), `Đã xác nhận lịch của ${b.plate}.`)),
    miss: (b: BookingRow) => then(run(() => bookingStep(b.id, 'miss'), `Đã ghi ${b.plate} không tới.`)),
    cancel: (b: BookingRow, reason: string) => then(run(() => cancelBooking(b.id, { reason }), `Đã hủy lịch của ${b.plate}.`)),
    receive: async (b: BookingRow) => { const job = await run(() => receiveBooking(b.id), `Đã nhận xe ${b.plate}.`); if (job) navigate(`/phieu-sua/${job.id}/sua`); } };
}

export function BookingForm({ old, config, toast, onClose, onSaved }: PageProps & { old?: BookingRow; onClose: () => void; onSaved: () => void }) {
  const { data: services } = useApi(serviceList); const [busy, error, run] = useWrite(toast);
  const [form, setForm] = useState(() => ({ name: old?.name ?? '', phone: old?.phone ?? '', plate: old?.plate ?? '', type: old?.type ?? firstType(config), make: old?.make ?? '', model: old?.model ?? '', kinds: old?.kinds ?? [], complaint: old?.complaint ?? '', starts_at: old ? toLocalInput(old.starts_at) : '', hours: old ? String(old.hours) : '', note: old?.note ?? '' }));
  const set = (part: Partial<typeof form>) => setForm((f) => ({ ...f, ...part })); const kinds = [...new Set((services ?? []).filter((s) => s.active && s.category && (!s.vehicle_type || s.vehicle_type === form.type)).map((s) => s.category))];
  const pick = (k: string) => set({ kinds: form.kinds.includes(k) ? form.kinds.filter((x) => x !== k) : [...form.kinds, k], hours: '' });
  async function submit(e: FormEvent) { e.preventDefault(); const out = await run(() => saveBooking(old?.id, { ...form, kinds: form.kinds.filter((k) => kinds.includes(k)), starts_at: new Date(form.starts_at).toISOString() }), old ? 'Đã lưu lịch hẹn.' : `Đã hẹn xe ${form.plate}.`); if (out) onSaved(); }
  return <Modal title={old ? 'Sửa lịch hẹn' : 'Thêm lịch hẹn'} onClose={onClose} footer={<><button className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" form="booking-form" disabled={busy}>Lưu</button></>}>
    <form id="booking-form" className="form-grid" onSubmit={submit}><Field label="Tên khách"><input value={form.name} required autoFocus maxLength={100} onChange={(e) => set({ name: e.target.value })} /></Field><Field label="Điện thoại"><input value={form.phone} required inputMode="tel" maxLength={20} onChange={(e) => set({ phone: e.target.value })} /></Field>
      <Field label="Biển số"><input className="plate-input" value={form.plate} required maxLength={20} autoCapitalize="characters" onChange={(e) => set({ plate: e.target.value.toUpperCase() })} /></Field><div className="field"><span>Loại xe</span><Choice label="Loại xe" value={form.type} options={config.vehicleTypes.map((t) => [t.id, t.label])} onChange={(type) => set({ type, make: '', model: '' })} /></div>
      <MakeModel config={config} value={form} onChange={set} />
      <Field label="Giờ hẹn"><input type="datetime-local" value={form.starts_at} required onChange={(e) => set({ starts_at: e.target.value })} /></Field><Field label="Số giờ làm" hint="Để trống thì tính theo việc cần làm"><input type="number" min="0.5" max="40" step="0.5" value={form.hours} onChange={(e) => set({ hours: e.target.value })} /></Field>
      <div className="field wide"><span>Cần làm gì</span><div className="pills" role="group" aria-label="Cần làm gì">{kinds.map((k) => <button key={k} type="button" aria-pressed={form.kinds.includes(k)} onClick={() => pick(k)}>{k}</button>)}</div></div>
      <Field label="Khách mô tả" wide><textarea rows={2} maxLength={500} value={form.complaint} onChange={(e) => set({ complaint: e.target.value })} /></Field><Field label="Ghi chú của gara" hint="Khách không thấy" wide><input value={form.note} maxLength={500} onChange={(e) => set({ note: e.target.value })} /></Field>
      <div className="wide"><Failure>{error}</Failure></div></form></Modal>;
}

export function BookingSheet({ id, config, toast, onClose, onChanged }: PageProps & { id: string; onClose: () => void; onChanged: () => void }) {
  const { data: b, error, reload } = useApi(booking(id)); const [ask, setAsk] = useState<'' | 'edit' | 'cancel'>(''); const [reason, setReason] = useState('');
  const changed = () => { setAsk(''); reload(); onChanged(); }; const steps = useSteps(toast, changed);
  if (!b) return <Modal sheet title="Lịch hẹn" onClose={onClose}>{error ? <p className="form-error">{error}</p> : <p className="empty">Đang tải…</p>}</Modal>;
  const live = expected(b); const mine = can('jobs');
  return <Modal sheet title="Lịch hẹn" className="booking-sheet" sub={<span className={'book-state ' + b.status}>{BOOKINGS[b.status]}</span>} onClose={onClose} footer={mine && b.status !== 'arrived' ? <>
      <Menu items={[live && { label: 'Sửa lịch hẹn', onClick: () => setAsk('edit') }, live && { label: 'Sao chép link cho khách', onClick: () => void copy(linkTo(b.code), toast, 'Đã chép link. Khách mở để xem, đổi giờ hoặc hủy.') }, live && { label: 'Khách không tới', onClick: () => void steps.miss(b) }, live && { label: 'Hủy lịch hẹn', danger: true, onClick: () => setAsk('cancel') }]} />
      {b.status === 'waiting' && <button className="button" disabled={steps.busy} onClick={() => void steps.confirm(b)}>Xác nhận</button>}
      {live ? <button className="button primary" disabled={steps.busy} onClick={() => void steps.receive(b)}>Xe đã tới, nhận xe</button> : <button className="button primary" disabled={steps.busy} onClick={() => void steps.confirm(b)}>Mở lại lịch hẹn</button>}</> : undefined}>
    <div className="job-hero"><Plate plate={b.plate} color={b.plate_color} type={b.type} big /><div><span className="hero-name">{b.vehicle_name}</span><p>{b.name}</p><p><Phone value={spaced(b.phone)} /></p></div></div>
    <div className={'book-when' + (b.overdue ? ' late' : '')}><strong>{time(b.starts_at)}</strong><span>{dayName(b.day)}<small>Dự kiến làm {fmtQty(b.hours)} giờ{b.overdue && ', đã quá giờ hẹn'}</small></span></div>
    <Facts rows={[['Cần làm', b.kinds.join(', ')], ['Khách mô tả', b.complaint], ['Ghi chú của gara', b.note], ['Lý do hủy', b.reason], ['Người đặt', `${b.source === 'link' ? 'Khách tự đặt qua link' : 'Gara ghi'}, ${fmtDateTime(b.created_at)}`]]} />
    {live && <p className="notice">{b.vehicle_id ? <>Xe đã có trong máy, đứng tên {b.owner}. <Link to={'/xe?open=' + b.vehicle_id}>Xem lịch sử xe</Link></> : 'Xe chưa có trong máy. Khi nhận xe, phần mềm tự thêm khách và xe.'}</p>}
    {b.job_id && <p className="notice">Lịch này đã thành phiếu sửa. <Link to={'/phieu-sua?open=' + b.job_id}>Xem phiếu</Link></p>}<Failure>{steps.error}</Failure>
    {ask === 'edit' && <BookingForm old={b} config={config} toast={toast} onClose={() => setAsk('')} onSaved={changed} />}
    {ask === 'cancel' && <Modal title="Hủy lịch hẹn" onClose={() => setAsk('')} footer={<><button className="button" onClick={() => setAsk('')}>Giữ lại</button><button className="button danger" disabled={steps.busy} onClick={() => void steps.cancel(b, reason)}>Hủy lịch hẹn</button></>}><Field label="Lý do" hint="Có thể để trống"><input value={reason} autoFocus maxLength={300} onChange={(e) => setReason(e.target.value)} /></Field></Modal>}</Modal>;
}

function ShareLink({ config, toast, onClose }: PageProps & { onClose: () => void }) {
  const link = linkTo(); const qr = qrPath(link);
  return <Modal title="Link đặt lịch cho khách" onClose={onClose} footer={<><a className="button" href={link} target="_blank" rel="noreferrer">Mở xem thử</a><button className="button primary" onClick={() => void copy(link, toast, 'Đã chép link đặt lịch.')}><Icon name="link" size={17} />Sao chép link</button></>}>
    <div className="stack"><div className="qr"><svg viewBox={`-3 -3 ${qr.size + 6} ${qr.size + 6}`} role="img" aria-label="Mã QR mở trang đặt lịch"><path d={qr.d} /></svg><p>Gửi link này qua Zalo, Facebook, hoặc in mã QR đặt ở quầy. Khách tự chọn việc và giờ còn trống, không cần tài khoản.</p></div><input readOnly value={link} aria-label="Link đặt lịch" onFocus={(e) => e.target.select()} />
      {!config.booking.on && <p className="notice red">Trang này đang tắt, khách mở sẽ thấy lời mời gọi điện.{can('settings') && <> <Link to="/cau-hinh">Bật trong Cấu hình</Link></>}</p>}{config.demo.local && <p className="notice">Đây là bản demo: lịch đặt chỉ lưu trong trình duyệt này, chưa gửi được từ máy khác. Khi cài cho gara thì khách đặt ở đâu cũng tới.</p>}</div></Modal>;
}

function Row({ b, today, open, steps }: { b: BookingRow; today: string; open: (id: string) => void; steps: ReturnType<typeof useSteps> }) {
  const step = !can('jobs') || !expected(b) || (b.status === 'confirmed' && b.day > today) ? null : b.status === 'waiting' ? <button type="button" className="button compact dark" disabled={steps.busy} onClick={(e) => { e.stopPropagation(); void steps.confirm(b); }}>Xác nhận</button> : <button type="button" className="button compact" disabled={steps.busy} onClick={(e) => { e.stopPropagation(); void steps.receive(b); }}>Xe đã tới</button>;
  return <li className={'today-row book-row ' + b.status} data-card={b.id} onClick={() => open(b.id)}>
    <strong className={'book-time' + (b.overdue ? ' text-danger' : '')}>{time(b.starts_at)}</strong><Plate plate={b.plate} color={b.plate_color} />
    <div className="today-car"><button type="button" className="today-open" onClick={(e) => { e.stopPropagation(); open(b.id); }}>{b.vehicle_name}</button><small>{b.vehicle_id ? 'Khách cũ' : 'Khách mới'}{b.source === 'link' && ', tự đặt'}</small></div>
    <div className="today-work"><p title={wish(b)}>{wish(b)}</p></div><div className="today-who">{b.name}<small><Phone value={spaced(b.phone)} /></small></div><div className="today-step">{step ?? <span className={'book-state ' + b.status}>{BOOKINGS[b.status]}</span>}</div></li>;
}

type Show = '' | 'waiting' | 'today' | 'tomorrow' | 'closed';
export default function Bookings({ config, toast }: PageProps) {
  const { data, error, reload } = useApi(bookings); const [id, open] = useOpen('/lich-hen'); const [show, setShow] = useState<Show>(''); const [box, setBox] = useState<'' | 'new' | 'link'>(''); const steps = useSteps(toast, reload); useFresh(reload);
  const all = data?.rows ?? []; const live = all.filter(expected); const today = data?.today ?? ''; const tomorrow = today && next(today); const cards = useCards<HTMLDivElement>([data, show]);
  const quick: [Show, string, BookingRow[]][] = [['', 'Tất cả', live], ['waiting', 'Chờ xác nhận', live.filter((b) => b.status === 'waiting')], ['today', 'Hôm nay', live.filter((b) => b.day === today)], ['tomorrow', 'Ngày mai', live.filter((b) => b.day === tomorrow)], ['closed', 'Đã đóng', all.filter((b) => !expected(b))]];
  const rows = quick.find(([k]) => k === show)?.[2] ?? live; const late = rows.filter((b) => b.overdue); const days = [...new Set(rows.filter((b) => !b.overdue).map((b) => b.day))];
  const groups: [string, BookingRow[]][] = [...(late.length ? [['Quá giờ hẹn, chưa thấy xe', late] as [string, BookingRow[]]] : []), ...days.map((d): [string, BookingRow[]] => [(d === today ? 'Hôm nay, ' : d === tomorrow ? 'Ngày mai, ' : '') + dayName(d), rows.filter((b) => b.day === d && !b.overdue)])];
  return <><PageHead title="Lịch hẹn"><button type="button" className="button book-share" onClick={() => setBox('link')}><Icon name="link" size={17} />Link cho khách</button>{can('jobs') && <button type="button" className="button primary" onClick={() => setBox('new')}><Icon name="plus" size={17} />Thêm lịch hẹn</button>}</PageHead>
    {all.length > 0 && <div className="quick" role="group" aria-label="Lọc nhanh">{quick.filter(([k, , list]) => !k || list.length || k === show).map(([k, label, list]) => <button key={k} type="button" aria-pressed={show === k} onClick={() => setShow(show === k ? '' : k)}>{label}<span>{list.length}</span></button>)}</div>}
    {(error || steps.error) && <p className="form-error">{error || steps.error}</p>}{!data && !error && <div className="today" data-wait />}
    {data && <div className="today" ref={cards}>{groups.map(([label, list]) => <section key={label} aria-label={label}><h2>{label}<span>{list.length}</span></h2><ul>{list.map((b) => <Row key={b.id} b={b} today={today} open={open} steps={steps} />)}</ul></section>)}
      {!rows.length && <div className="list-none"><span><Icon name="booking" size={26} /></span><b>Chưa có lịch hẹn nào</b><p>Gửi link cho khách để họ tự chọn giờ, hoặc ghi lịch khi khách gọi tới.</p><button type="button" className="button" onClick={() => setBox('link')}>Lấy link cho khách</button></div>}</div>}
    {id && <BookingSheet key={id} id={id} config={config} toast={toast} onChanged={reload} onClose={() => open('')} />}
    {box === 'new' && <BookingForm config={config} toast={toast} onClose={() => setBox('')} onSaved={() => { setBox(''); reload(); }} />}{box === 'link' && <ShareLink config={config} toast={toast} onClose={() => setBox('')} />}</>;
}

/** One line over the vehicles of today: who is still expected and how many customers wait for an answer. */
export function ExpectedToday() {
  const { data, reload } = useApi(can('jobs|reports') ? bookings : null); useFresh(reload); if (!data) return null;
  const live = data.rows.filter(expected); const today = live.filter((b) => b.day === data.today); const waiting = live.filter((b) => b.status === 'waiting').length; const soonest = today.find((b) => !b.overdue); if (!today.length && !waiting) return null;
  return <Link to="/lich-hen" className="expected"><Icon name="booking" size={18} /><span>{today.length > 0 && <><b>{today.length} xe hẹn hôm nay</b>{soonest && <>, gần nhất {time(soonest.starts_at)} {soonest.plate}</>}</>}{today.length > 0 && waiting > 0 && '. '}{waiting > 0 && <b>{waiting} lịch chờ xác nhận</b>}</span><Icon name="next" size={16} /></Link>;
}
