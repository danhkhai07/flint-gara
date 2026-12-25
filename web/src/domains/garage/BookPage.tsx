// The page a customer opens from the garage's link, mostly on a phone: what needs doing, which hour, who they are. Afterwards the same
// address with their code shows the booking, where they can move or cancel it.
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { Thumb } from '../../kit/motion';
import { message, useApi } from '../../shared/api';
import { navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { asset, BASE } from '../../shared/site';
import type { BookingDay, BookingPage, MyBooking } from '../../shared/types.gen';
import { Plate } from './drawings';
import { dayName } from './labels';
import { book, cancelMine, freeDays, moveMine, myBooking, myFreeDays } from './public';

interface When { day: string; hour: number }
const KEPT = 'flint-dat-lich';
const kept = () => { try { return localStorage.getItem(KEPT) ?? ''; } catch { return ''; } }; const keep = (code: string) => { try { localStorage.setItem(KEPT, code); } catch { /* private windows may refuse */ } };
const go = (code: string) => { replaceUrl('/dat-lich' + (code && '?ma=' + code)); navigateSoft(); window.scrollTo(0, 0); };
const NAMES = ['CN', 'T2', 'T3', 'T4', 'T5', 'T6', 'T7']; const hh = (h: number) => `${h}:00`;

function Shop({ garage }: { garage: BookingPage }) {
  return <header className="shop">{garage.logo && <img src={asset(garage.logo)} alt="" />}<div><b>{garage.name}</b>{garage.address && <span>{garage.address}</span>}</div>{garage.phone && <a className="button" href={'tel:' + garage.phone.replace(/\s/g, '')}><Icon name="phone" size={17} />{garage.phone}</a>}</header>;
}

/** Days across, and below them the hours of the chosen day. Hours without room stay visible, so that people see the garage is open then. */
function Times({ days, value, from = '', onChange }: { from?: string; days: BookingDay[] | null; value: When | null; onChange: (when: When) => void }) {
  const first = days?.find((d) => d.free)?.day ?? ''; const [picked, setPicked] = useState(from); const day = days?.find((d) => d.day === (picked || value?.day || first)) ?? days?.find((d) => d.day === first);
  if (!days) return <div className="slots-wait" />;
  if (!first) return <p className="notice">Các ngày tới đã kín chỗ. Vui lòng gọi gara để được xếp lịch.</p>;
  const part = (label: string, test: (h: number) => boolean) => { const hours = day?.hours.filter((h) => test(h.hour)) ?? []; return hours.length > 0 && <div className="slots" role="group" aria-label={label}><span>{label}</span><div>{hours.map((h) => <button key={h.hour} type="button" disabled={!h.free} aria-pressed={value?.day === day?.day && value?.hour === h.hour} onClick={() => day && onChange({ day: day.day, hour: h.hour })}>{hh(h.hour)}</button>)}</div></div>; };
  return <><div className="day-strip" role="group" aria-label="Ngày">{days.map((d) => { const at = new Date(d.day + 'T00:00:00Z'); return <button key={d.day} type="button" disabled={!d.free} aria-pressed={d.day === day?.day} aria-label={dayName(d.day)} onClick={() => setPicked(d.day)}><span>{NAMES[at.getUTCDay()]}</span><b>{at.getUTCDate()}</b><small>{d.closed ? 'nghỉ' : d.free ? `th ${at.getUTCMonth() + 1}` : 'kín'}</small></button>; })}<Thumb /></div>
    {day && <p className="day-said">{dayName(day.day)}</p>}{part('Sáng', (h) => h < 12)}{part('Chiều', (h) => h >= 12 && h < 18)}{part('Tối', (h) => h >= 18)}</>;
}

const Step = ({ title, note, children }: { title: string; note?: string; children: ReactNode }) => <section className="panel book-step"><h2>{title}</h2>{note && <p className="muted">{note}</p>}{children}</section>;

function Form({ garage }: { garage: BookingPage }) {
  const [form, setForm] = useState({ type: garage.types[0]?.id ?? '', plate: '', make: '', model: '', kinds: [] as string[], complaint: '', name: '', phone: '', website: '' }); const [when, setWhen] = useState<When | null>(null);
  const [busy, setBusy] = useState(false); const [error, setError] = useState(''); const failure = useRef<HTMLParagraphElement>(null); const time = useRef<HTMLDivElement>(null); const type = garage.types.find((t) => t.id === form.type); const old = kept();
  const { data: days, error: noDays, reload } = useApi(freeDays(form.type, form.kinds)); const set = (part: Partial<typeof form>) => setForm((f) => ({ ...f, ...part })); const make = type?.makes.find((m) => m.name.toLowerCase() === form.make.trim().toLowerCase());
  const still = when && (!days || days.some((d) => d.day === when.day && d.hours.some((h) => h.hour === when.hour && h.free))); // more work may not fit where less work did
  useEffect(() => { if (when && days && !still) setWhen(null); }, [days]); useEffect(() => { if (error) failure.current?.scrollIntoView({ block: 'center', behavior: 'smooth' }); }, [error]);
  async function send(e: FormEvent) {
    e.preventDefault(); if (!when) { setError('Chọn ngày và giờ bạn muốn mang xe tới.'); time.current?.scrollIntoView({ block: 'start', behavior: 'smooth' }); return; } setBusy(true); setError('');
    try { const made = await book({ ...form, ...when }); keep(made.code); go(made.code); } catch (x) { setError(message(x)); reload(); } finally { setBusy(false); }
  }
  return <form className="book-form" onSubmit={send}><div className="book-title"><h1>Đặt lịch sửa xe</h1><p className="muted">Chọn giờ còn trống, tới là có người nhận xe. Không cần tài khoản.</p>{old && <button type="button" className="linkish" onClick={() => go(old)}>Xem lịch bạn đã đặt</button>}</div>
    <Step title="Xe của bạn">{garage.types.length > 1 && <div className="type-pick" role="group" aria-label="Loại xe">{garage.types.map((t) => <button key={t.id} type="button" aria-pressed={form.type === t.id} onClick={() => set({ type: t.id, kinds: [], make: '', model: '' })}><Icon name={t.id === 'bike' ? 'bike' : 'car'} size={24} />{t.label}</button>)}<Thumb /></div>}
      <div className="form-grid three"><label className="field"><span>Biển số</span><input className="plate-input" value={form.plate} required maxLength={20} autoCapitalize="characters" autoComplete="off" placeholder={form.type === 'bike' ? '59X1-234.56' : '51A-123.45'} onChange={(e) => set({ plate: e.target.value.toUpperCase() })} /></label>
        <label className="field"><span>Hãng xe</span><input list="b-makes" value={form.make} maxLength={40} autoComplete="off" onChange={(e) => set({ make: e.target.value })} /><datalist id="b-makes">{type?.makes.map((m) => <option key={m.name} value={m.name} />)}</datalist></label><label className="field"><span>Dòng xe</span><input list="b-models" value={form.model} maxLength={60} autoComplete="off" onChange={(e) => set({ model: e.target.value })} /><datalist id="b-models">{make?.models.map((m) => <option key={m} value={m} />)}</datalist></label></div></Step>
    <Step title="Cần làm gì" note="Chọn một hoặc nhiều mục. Chưa rõ thì bỏ qua, gara xem xe rồi báo giá trước khi làm."><div className="pills" role="group" aria-label="Cần làm gì">{type?.kinds.map((k) => <button key={k} type="button" aria-pressed={form.kinds.includes(k)} onClick={() => set({ kinds: form.kinds.includes(k) ? form.kinds.filter((x) => x !== k) : [...form.kinds, k] })}>{k}</button>)}</div>
      <label className="field"><span>Mô tả thêm</span><textarea rows={2} maxLength={500} value={form.complaint} placeholder="Ví dụ: đạp thắng nghe kêu, đi đường xấu thì rung" onChange={(e) => set({ complaint: e.target.value })} /></label></Step>
    <div ref={time} className="book-anchor"><Step title="Ngày và giờ">{noDays && !days ? <p className="form-error">{noDays}</p> : <Times days={days} value={when} onChange={(w) => { setWhen(w); setError(''); }} />}</Step></div>
    <Step title="Liên hệ"><div className="form-grid"><label className="field"><span>Tên của bạn</span><input value={form.name} required maxLength={100} autoComplete="name" onChange={(e) => set({ name: e.target.value })} /></label><label className="field"><span>Số điện thoại</span><input value={form.phone} required type="tel" inputMode="tel" maxLength={20} autoComplete="tel" onChange={(e) => set({ phone: e.target.value })} /></label></div>
      <label className="trap" aria-hidden="true">Website<input tabIndex={-1} autoComplete="off" value={form.website} onChange={(e) => set({ website: e.target.value })} /></label>{garage.note && <p className="muted small">{garage.note}</p>}</Step>
    {error && <p className="form-error" role="alert" ref={failure}>{error}</p>}
    <div className="book-send"><p>{when ? <><b>{hh(when.hour)}</b> {dayName(when.day)}</> : <span className="muted">Chưa chọn giờ</span>}</p><button className="button primary" disabled={busy}>{busy ? 'Đang gửi…' : 'Đặt lịch'}</button></div></form>;
}

const SAID: Record<MyBooking['status'], [string, string]> = { waiting: ['Đã giữ chỗ cho bạn', 'Gara sẽ gọi hoặc nhắn để xác nhận.'], confirmed: ['Lịch đã được xác nhận', 'Hẹn gặp bạn ở gara.'], arrived: ['Gara đã nhận xe', 'Lịch hẹn này đã xong.'], missed: ['Lịch hẹn đã qua', 'Bạn có thể đặt lại giờ khác.'], cancelled: ['Lịch hẹn đã hủy', 'Bạn có thể đặt lại giờ khác.'] };
function Mine({ code, garage }: { code: string; garage: BookingPage }) {
  const { data, error: missing, reload } = useApi(myBooking(code)); const [moved, setMoved] = useState<MyBooking | null>(null); const [mode, setMode] = useState<'' | 'move' | 'cancel'>(''); const [when, setWhen] = useState<When | null>(null); const [busy, setBusy] = useState(false); const [error, setError] = useState(''); const [copied, setCopied] = useState(false);
  const { data: days } = useApi(mode === 'move' ? myFreeDays(code) : null, [mode]); const b = moved ?? data;
  if (!b) return missing ? <div className="panel book-done"><h1>Không tìm thấy lịch hẹn</h1><p className="muted">Link có thể đã sai hoặc lịch đã bị xóa.</p><button type="button" className="button primary" onClick={() => { keep(''); go(''); }}>Đặt lịch mới</button></div> : <p className="empty">Đang tải…</p>;
  const [title, said] = SAID[b.status]; const gone = b.status === 'cancelled' || b.status === 'missed';
  async function act(run: () => Promise<MyBooking>) { setBusy(true); setError(''); try { setMoved(await run()); setMode(''); setWhen(null); } catch (x) { setError(message(x)); reload(); } finally { setBusy(false); } }
  const link = window.location.origin + BASE + '/dat-lich?ma=' + code;
  return <div className={'panel book-done ' + b.status}><span className="done-mark"><Icon name={gone ? 'close' : 'check'} size={28} /></span><h1>{title}</h1><p className="muted">{b.open || !['waiting', 'confirmed'].includes(b.status) ? said : 'Đã tới giờ hẹn. Cần đổi giờ thì vui lòng gọi gara.'}</p>
    <div className="done-when"><strong>{b.hour}</strong><span>{dayName(b.day)}</span></div>
    <div className="done-car"><Plate plate={b.plate} /><div><b>{b.vehicle}</b><span>{b.kinds.join(', ') || 'Gara xem xe rồi báo giá'}</span>{b.complaint && <span>{b.complaint}</span>}</div></div>
    {error && <p className="form-error" role="alert">{error}</p>}
    {mode === 'move' && <div className="done-move"><h2>Chọn giờ khác</h2><Times days={days} value={when} from={b.day} onChange={setWhen} /><div className="done-actions"><button type="button" className="button" onClick={() => setMode('')}>Giữ giờ cũ</button><button type="button" className="button primary" disabled={busy || !when} onClick={() => when && void act(() => moveMine(code, when))}>{when ? `Đổi sang ${hh(when.hour)}` : 'Đổi giờ'}</button></div></div>}
    {mode === 'cancel' && <div className="done-move"><h2>Hủy lịch hẹn này?</h2><div className="done-actions"><button type="button" className="button" onClick={() => setMode('')}>Giữ lại</button><button type="button" className="button danger" disabled={busy} onClick={() => void act(() => cancelMine(code))}>Hủy lịch hẹn</button></div></div>}
    {!mode && b.open && <><div className="done-actions"><button type="button" className="button" onClick={() => setMode('move')}>Đổi giờ</button><button type="button" className="button danger" onClick={() => setMode('cancel')}>Hủy lịch</button></div>
      <button type="button" className="linkish done-link" onClick={() => void navigator.clipboard.writeText(link).then(() => setCopied(true)).catch(() => setError('Trình duyệt không cho sao chép. Hãy lưu lại địa chỉ trang này.'))}><Icon name={copied ? 'check' : 'link'} size={17} />{copied ? 'Đã chép link' : 'Chép link để xem lại hoặc đổi giờ'}</button></>}
    {!mode && !b.open && garage.on && <button type="button" className="button primary" onClick={() => { keep(''); go(''); }}>Đặt lịch mới</button>}</div>;
}

export default function BookPage({ garage }: { garage: BookingPage }) {
  const code = useParam('ma') ?? '';
  return <div className="book"><Shop garage={garage} /><main>
    {garage.demo && <p className="notice">Trang dùng thử. Lịch đặt ở đây chỉ lưu trong trình duyệt này. <a href={BASE + '/lich-hen'}>Xem phía gara</a></p>}
    {code ? <Mine key={code} code={code} garage={garage} /> : garage.on ? <Form garage={garage} /> : <div className="panel book-done"><h1>Gara chưa nhận đặt lịch qua mạng</h1><p className="muted">Vui lòng gọi {garage.phone || 'gara'} để hẹn giờ.</p></div>}</main></div>;
}
