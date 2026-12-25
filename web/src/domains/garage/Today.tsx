// The first screen: every vehicle in the workshop, one line each, with quick filters above. Whatever is stuck stands on top, and each line has one button for its next step.
import { useState, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { Thumb, useCards } from '../../kit/motion';
import { PageHead, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import { Link, navigate } from '../../shared/router';
import { can } from '../../shared/session';
import type { JobRow } from '../../shared/types.gen';
import { board, step as send } from './api';
import { Bar, Due, useFresh, useOpen, useWrite } from './bits';
import { ExpectedToday } from './Bookings';
import { Plate, Stage } from './drawings';
import { JobSheet, type JobForms } from './JobSheet';
import { soon, STAGES } from './labels';

const GROUPS = [['stuck', 'Đang kẹt'], ['going', 'Đang làm'], ['ready', 'Xong, chờ khách lấy']] as const;
const groupOf = (j: JobRow) => j.stage === 'ready' ? 'ready' : j.late || ['quote', 'parts'].includes(j.stage) ? 'stuck' : 'going';
const few = (names: string[], n = 2) => names.slice(0, n).join(', ') + (names.length > n ? ` và ${names.length - n} việc khác` : '');
// What the line says under the vehicle: why it is stuck, or what is left to do.
function told(j: JobRow) {
  if (j.stage === 'quote') return `Chờ khách duyệt ${j.proposed} hạng mục, ${fmtMoney(j.proposed_total)}`;
  if (j.stage === 'parts') return 'Thiếu ' + j.short_names.join(', ');
  if (j.stage === 'ready') return j.remaining ? 'Còn phải thu ' + fmtMoney(j.remaining) : 'Đã thu đủ';
  if (j.stage === 'received') return j.complaint || 'Chưa kiểm tra xe';
  return j.work.length ? few(j.work) : 'Đã làm hết các việc';
}
type Action = [label: string, act: () => void];
function Row({ job: j, open, ready, busy }: { job: JobRow; open: (id: string, start?: JobForms) => void; ready: (job: JobRow) => void; busy: boolean }) {
  const step: Action | null = j.stage === 'ready' ? (can('jobs') ? ['Giao xe', () => open(j.id, 'deliver')] : null)
    : j.stage === 'quote' ? (can('jobs') ? ['Khách trả lời', () => open(j.id)] : null)
    : !j.line_count ? (can('jobs') ? ['Lập báo giá', () => navigate(`/phieu-sua/${j.id}/sua`)] : null)
    : j.to_issue > j.short && can('issue') ? ['Xuất phụ tùng', () => open(j.id, 'issue')]
    : j.short ? (can('stock') ? ['Nhập hàng', () => navigate('/can-nhap')] : null)
    : j.status === 'working' && !j.to_issue && can('jobs|work') ? ['Báo xong', () => ready(j)] : null;
  return <li className={'today-row ' + j.stage} data-card={j.id} onClick={() => open(j.id)}>
    <Plate plate={j.plate} color={j.plate_color} />
    <div className="today-car"><button type="button" className="today-open" onClick={(e) => { e.stopPropagation(); open(j.id); }}>{j.vehicle_name}</button><small>{j.customer_name}<span className="today-by">{j.technician || 'Chưa giao thợ'}</span></small></div>
    <div className="today-work"><p className={j.stage === 'parts' ? 'text-danger' : ''} title={told(j)}>{told(j)}</p>{['parts', 'working'].includes(j.stage) && j.approved > 0 && <span className="job-done"><Bar value={j.done} total={j.approved} />{j.done}/{j.approved}</span>}</div>
    <div className="today-who">{j.technician || 'Chưa giao thợ'}<small>{j.bay || STAGES[j.stage]}</small></div>
    <div className="today-due">{j.stage !== 'ready' && (j.promised_at ? <><Due job={j}>{soon(j.promised_at)}</Due>{j.late && <small className="text-danger">trễ hẹn</small>}</> : <span className="muted">Chưa hẹn</span>)}{j.stage === 'ready' && <Stage stage="ready">Xong</Stage>}</div>
    <div className="today-step">{step && <button type="button" className={'button compact' + (groupOf(j) === 'going' ? '' : ' dark')} disabled={busy} onClick={(e) => { e.stopPropagation(); step[1](); }}>{step[0]}</button>}</div>
  </li>;
}
const today = (iso: string) => iso !== '' && new Date(iso).toDateString() === new Date().toDateString();
// Quick filters. One without vehicles is left out, so each one shown leads somewhere.
const QUICK: [key: string, label: string, test: (j: JobRow) => boolean][] = [
  ['', 'Tất cả', () => true], ['stuck', 'Đang kẹt', (j) => groupOf(j) === 'stuck'], ['going', 'Đang làm', (j) => groupOf(j) === 'going'], ['ready', 'Chờ giao', (j) => groupOf(j) === 'ready'],
  ['late', 'Trễ hẹn', (j) => j.late], ['due', 'Hẹn hôm nay', (j) => j.stage !== 'ready' && today(j.promised_at)], ['free', 'Chưa giao thợ', (j) => !j.technician && j.stage !== 'ready']];
type Picked = { quick: string; type: string; by: string };
const NONE: Picked = { quick: '', type: '', by: '' };
let kept = NONE; // stays while other pages are open, and is gone after a reload
export default function Today({ config, toast }: PageProps) {
  const { data, error, reload } = useApi(board); const [id, show] = useOpen('/xuong'); const [on, setOn] = useState(kept); const [form, setForm] = useState<JobForms>(''); const [busy, failed, run] = useWrite(toast); useFresh(reload);
  const pick = (next: Partial<Picked>) => { kept = { ...on, ...next }; setOn(kept); };
  const all = data ?? []; const people = [...new Set([...all.map((j) => j.technician), on.by])].filter(Boolean).sort((a, b) => a.localeCompare(b, 'vi'));
  const some = all.filter((j) => (!on.type || j.vehicle_type === on.type) && (!on.by || j.technician === on.by));
  const quick = QUICK.map(([key, label, test]) => ({ key, label, rows: some.filter(test) })); const jobs = quick.find((x) => x.key === on.quick)?.rows ?? some; const box = useCards<HTMLDivElement>([data, on]);
  const open = (next: string, start: JobForms = '') => { setForm(start); show(next); };
  const ready = async (j: JobRow) => { if (await run(() => send(j.id, 'ready', {}), `${j.plate} đã sửa xong, chờ giao.`)) reload(); };
  return <><PageHead title="Xe hôm nay">
      {config.vehicleTypes.length > 1 && <div className="switch" role="group" aria-label="Loại xe">{[['', 'Tất cả'], ...config.vehicleTypes.map((t) => [t.id, t.label])].map(([k, l]) => <button key={k} type="button" aria-pressed={on.type === k} onClick={() => pick({ type: k ?? '' })}>{l}</button>)}<Thumb /></div>}
      {can('jobs') && <Link className="button primary today-new" to="/phieu-sua/moi"><Icon name="plus" size={17} />Nhận xe</Link>}</PageHead><ExpectedToday />
    {all.length > 0 && <div className="quick" role="group" aria-label="Lọc nhanh">{quick.filter((x) => !x.key || x.rows.length || x.key === on.quick).map((x) => <button key={x.key} type="button" aria-pressed={on.quick === x.key} onClick={() => pick({ quick: on.quick === x.key ? '' : x.key })}>{x.label}<span>{x.rows.length}</span></button>)}
      {people.length > 1 && <select value={on.by} aria-label="Thợ" className={on.by ? 'on' : ''} onChange={(e) => pick({ by: e.target.value })}><option value="">Mọi thợ</option>{people.map((x) => <option key={x}>{x}</option>)}</select>}</div>}
    {(error || failed) && <p className="form-error">{error || failed}</p>}{!data && !error && <div className="today" data-wait />}
    {data && <div className="today" ref={box}>{GROUPS.map(([key, label]) => { const rows = jobs.filter((j) => groupOf(j) === key).sort((a, b) => Number(b.late) - Number(a.late)); return rows.length > 0 && <section key={key} aria-label={label}><h2>{label}<span>{rows.length}</span></h2><ul>{rows.map((j) => <Row key={j.id} job={j} open={open} ready={ready} busy={busy} />)}</ul></section>; }) satisfies ReactNode}
      {!jobs.length && all.length > 0 && <div className="list-none"><b>Không có xe nào khớp</b><button type="button" className="button" onClick={() => pick(NONE)}>Bỏ lọc</button></div>}
      {!all.length && <div className="list-none"><span><Icon name="car" size={26} /></span><b>Xưởng đang trống</b><p>Xe nhận vào sẽ hiện ở đây cho tới khi giao cho khách.</p>{can('jobs') && <Link className="button primary" to="/phieu-sua/moi">Nhận xe</Link>}</div>}</div>}
    {id && <JobSheet key={id} id={id} start={form} config={config} toast={toast} onChanged={reload} onClose={() => open('')} />}</>;
}
