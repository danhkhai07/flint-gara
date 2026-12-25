// The repair plan for the owner and the manager: days across, hours down, each job a block. Behind the blocks every hour is shaded by how many
// vehicles are being repaired in it, so busy and quiet hours show before anything is read.
import { useEffect, useState, type CSSProperties } from 'react';
import { Icon } from '../../kit/icons';
import { Thumb } from '../../kit/motion';
import { PageHead, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import type { PlanBlock, PlanDay } from '../../shared/types.gen';
import { plan } from './api';
import { useFresh, useOpen } from './bits';
import { BookingSheet } from './Bookings';
import { JobSheet } from './JobSheet';
import { dayName, LOADS } from './labels';

const ROW = 56; // height of one hour
const add = (day: string, n: number) => new Date(Date.parse(day + 'T00:00:00Z') + n * 864e5).toISOString().slice(0, 10);
const weekday = (day: string) => (new Date(day + 'T00:00:00Z').getUTCDay() + 6) % 7; // Monday first
const NAMES = ['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN']; const LONG = ['Thứ Hai', 'Thứ Ba', 'Thứ Tư', 'Thứ Năm', 'Thứ Sáu', 'Thứ Bảy', 'Chủ nhật'];
const short = (day: string) => `${Number(day.slice(8))}/${Number(day.slice(5, 7))}`;
const clock = (h: number) => `${Math.floor(h)}:${String(Math.round(h % 1 * 60)).padStart(2, '0')}`;
const local = () => { const d = new Date(); return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`; };
const useWidth = (query: string) => { const [is, setIs] = useState(() => window.matchMedia(query).matches); useEffect(() => { const m = window.matchMedia(query); const fn = () => setIs(m.matches); m.addEventListener('change', fn); return () => m.removeEventListener('change', fn); }, []); return is; };

// Blocks that overlap stand side by side. Where there is no room for all of them the last lane says how many more there are.
interface Placed extends PlanBlock { lane: number; cols: number }
interface Rest { rest: number; lane: number; cols: number; start: number; end: number }
function lay(blocks: PlanBlock[], most: number) {
  const out: (Placed | Rest)[] = []; let group: (PlanBlock & { lane: number })[] = []; let until = -1;
  const close = () => {
    const lanes = Math.max(0, ...group.map((b) => b.lane + 1)); const hidden = lanes > most ? group.filter((b) => b.lane >= most - 1) : []; const cols = Math.min(lanes, most);
    out.push(...group.filter((b) => !hidden.includes(b)).map((b) => ({ ...b, cols }))); if (hidden.length) out.push({ rest: hidden.length, lane: most - 1, cols, start: Math.min(...hidden.map((b) => b.start)), end: Math.max(...hidden.map((b) => b.end)) }); group = [];
  };
  for (const b of blocks) { const ends = Math.max(b.end, b.start + .5); if (b.start >= until) { close(); until = -1; } let lane = 0; while (group.some((x) => x.lane === lane && Math.max(x.end, x.start + .5) > b.start)) lane += 1; group.push({ ...b, lane }); until = Math.max(until, ends); }
  close(); return out;
}
// Two hours in a row with the most and the fewest vehicles, over the days that had any work.
function peaks(days: PlanDay[], open: number) {
  const used = days.filter((d) => d.jobs); if (!used.length) return null; const at = (list: number[] | undefined, i: number) => list?.[i] ?? 0; const total = (days[0]?.hours ?? []).map((_, i) => used.reduce((n, d) => n + at(d.hours, i), 0)); const pairs = total.slice(1).map((n, i) => ({ load: n + at(total, i), hour: open + i })); if (pairs.length < 2) return null;
  const top = pairs.reduce((a, b) => b.load > a.load ? b : a); const low = pairs.reduce((a, b) => b.load <= a.load ? b : a); return top.load === low.load ? null : { top: top.hour, low: low.hour };
}

export default function Plan({ config, toast }: PageProps) {
  const [id, open] = useOpen('/lich-xuong'); const narrow = useWidth('(max-width: 820px)'); const tight = useWidth('(max-width: 1240px)'); const [mode, setMode] = useState<'week' | 'day'>('week'); const [day, setDay] = useState(local);
  const monday = add(day, -weekday(day)); const { data, error, reload } = useApi(plan(monday)); const one = narrow || mode === 'day'; useFresh(reload);
  const count = (d: PlanDay) => d.jobs ? `${d.jobs} xe` : d.closed ? 'nghỉ' : 'trống'; const ahead = data?.ahead;
  const show = (d: string) => { setDay(d); setMode('day'); };
  const days = data?.days ?? []; const shown = one ? days.filter((d) => d.day === day) : days; const top = Math.max(1, ...days.flatMap((d) => d.hours)); const peak = data && peaks(shown, data.open); const hours = data ? Array.from({ length: data.close - data.open }, (_, i) => data.open + i) : [];
  const used = data?.kinds.filter((k) => shown.some((d) => d.blocks.some((b) => b.kind === k))) ?? []; const other = shown.some((d) => d.blocks.some((b) => !b.kind)); const tone = (kind: string) => { const i = data?.kinds.indexOf(kind) ?? -1; return i < 0 ? 'w-none' : 'w-' + i % 10; };
  return <><PageHead title="Lịch xưởng" sub={one ? `${LONG[weekday(day)]}, ${short(day)}` : `Tuần ${short(monday)} đến ${short(add(monday, 6))}`}>
      <div className="plan-move"><button type="button" className="icon-btn" aria-label={one ? 'Ngày trước' : 'Tuần trước'} onClick={() => setDay(add(day, one ? -1 : -7))}><Icon name="back" /></button><button type="button" className="button" disabled={day === local()} onClick={() => setDay(local())}>Hôm nay</button><button type="button" className="icon-btn" aria-label={one ? 'Ngày sau' : 'Tuần sau'} onClick={() => setDay(add(day, one ? 1 : 7))}><Icon name="next" /></button></div>
      {!narrow && <div className="switch" role="group" aria-label="Kiểu xem">{([['week', 'Tuần'], ['day', 'Ngày']] as const).map(([k, l]) => <button key={k} type="button" aria-pressed={mode === k} onClick={() => setMode(k)}>{l}</button>)}<Thumb /></div>}</PageHead>
    {error && <p className="form-error">{error}</p>}{!data && !error && <div className="plan" data-wait />}
    {data && ahead && <><button type="button" className="plan-ahead" onClick={() => show(ahead.day)}><span className={'load ' + ahead.load}>{ahead.closed ? 'nghỉ' : LOADS[ahead.load]}</span><span><b>Ngày mai, {dayName(ahead.day)}</b>{ahead.jobs ? <>: {ahead.jobs} xe{ahead.booked > 0 && `, trong đó ${ahead.booked} xe hẹn trước`}. Rảnh nhất {ahead.calm}:00 đến {Math.min(ahead.calm + 2, data.close)}:00.</> : ahead.closed ? ': gara nghỉ.' : ': chưa có xe nào.'}</span><Icon name="next" size={16} /></button>
      <div className="plan-say">{peak ? <><p><i className="full" />Đông nhất <b>{peak.top}:00 đến {peak.top + 2}:00</b></p><p><i />Vắng nhất <b>{peak.low}:00 đến {peak.low + 2}:00</b></p></> : <p className="muted">{shown.some((d) => d.jobs) ? 'Xe chia đều trong ngày.' : one ? 'Chưa có xe nào trong ngày này.' : 'Chưa có xe nào trong tuần này.'}</p>}
      {(used.length > 0 || other || shown.some((d) => d.booked)) && <ul className="plan-key" aria-label="Loại việc">{used.map((k) => <li key={k} className={tone(k)}><i />{k}</li>)}{other && <li className="w-none"><i />Chưa rõ việc</li>}{shown.some((d) => d.booked) && <li className="w-none hatch"><i />Hẹn trước, xe chưa tới</li>}</ul>}</div>
    {one && <div className="plan-days">{days.map((d) => <button key={d.day} type="button" aria-pressed={d.day === day} className={d.day === data.now.day ? 'today-is' : ''} onClick={() => setDay(d.day)}><span>{NAMES[weekday(d.day)]}</span><b>{Number(d.day.slice(8))}</b><span className="mini" aria-hidden="true">{d.hours.map((n, i) => <i key={i} style={{ height: `${n / top * 100}%` }} />)}</span><small>{count(d)}</small></button>)}<Thumb /></div>}
    <div className={'plan' + (one ? ' one' : '')} style={{ '--row': ROW + 'px', '--days': shown.length } as CSSProperties}>
      {!one && <div className="plan-head"><span />{shown.map((d) => <button key={d.day} type="button" className={d.day === data.now.day ? 'today-is' : ''} onClick={() => show(d.day)}><span>{NAMES[weekday(d.day)]}</span><b>{Number(d.day.slice(8))}</b><small>{count(d)}{d.jobs > 0 && <span className={'load ' + d.load}>{LOADS[d.load]}</span>}</small></button>)}</div>}
      <div className="plan-body"><div className="plan-hours" aria-hidden="true">{hours.map((h) => <span key={h}>{h}:00</span>)}</div>
        {shown.map((d) => <div key={d.day} className={'plan-day' + (d.closed ? ' closed' : '')} role="group" aria-label={`${LONG[weekday(d.day)]} ${short(d.day)}, ${d.jobs} xe`}>
          {hours.map((h, i) => <span key={h} className="plan-hour" style={{ '--load': (d.hours[i] ?? 0) / top } as CSSProperties} title={`${h}:00 đến ${h + 1}:00: ${d.hours[i]} xe`} />)}
          {lay(d.blocks, one ? (narrow ? 4 : 8) : tight ? 2 : 3).map((b) => { const box = { top: (b.start - data.open) * ROW + 1, height: Math.max(.5, b.end - b.start) * ROW - 3, left: `calc(${b.lane / b.cols * 100}% + 3px)`, width: `calc(${100 / b.cols}% - 5px)` };
            return 'rest' in b ? <button key="rest" type="button" className="plan-rest" style={box} onClick={() => show(d.day)} aria-label={`Xem thêm ${b.rest} xe`}>+{b.rest}</button>
              : <button key={b.id} type="button" className={`plan-job ${tone(b.kind)}${b.guess ? ' guess' : ''}${b.booking && ' hatch ' + b.booking}${['ready', 'delivered'].includes(b.stage) ? ' done' : ''}`} style={box} onClick={() => open(b.booking ? 'hen-' + b.id : b.id)} title={`${b.booking && (b.booking === 'waiting' ? 'Hẹn trước, chờ xác nhận: ' : 'Hẹn trước: ')}${b.plate} ${b.vehicle_name}, ${clock(b.start)} đến ${clock(b.end)}${b.work.length ? '\n' + b.work.join(', ') : ''}`}>
                <b><i>{b.plate.slice(0, b.plate.lastIndexOf('-') + 1)}</i>{b.plate.slice(b.plate.lastIndexOf('-') + 1)}</b><span>{clock(b.start)}{b.more ? ' (tiếp)' : ''}{one && !narrow && ` đến ${clock(b.end)}`}</span><span>{b.work[0] ?? (b.booking ? 'Chưa rõ việc' : 'Chưa kiểm tra xe')}{b.work.length > 1 && ` +${b.work.length - 1}`}</span>{one && <span>{b.booking ? `${b.customer_name}, ${b.booking === 'waiting' ? 'chờ xác nhận' : 'hẹn trước'}` : [b.technician, b.bay].filter(Boolean).join(', ') || 'Chưa giao thợ'}</span>}</button>; })}
          {d.day === data.now.day && data.now.hour >= data.open && data.now.hour <= data.close && <span className="plan-now" style={{ top: (data.now.hour - data.open) * ROW }} />}</div>)}</div></div></>}
    {id.startsWith('hen-') && <BookingSheet key={id} id={id.slice(4)} config={config} toast={toast} onChanged={reload} onClose={() => open('')} />}
    {id && !id.startsWith('hen-') && <JobSheet key={id} id={id} config={config} toast={toast} onChanged={reload} onClose={() => open('')} />}</>;
}
