import { useState } from 'react';
import { useApi, message } from '../../shared/api';
import { fmtDateTime, fmtMoney } from '../../shared/format';
import { PageHead, Modal, Field, Empty, MoneyInput } from '../../kit/ui';
import { List, Person, State, Money } from '../../kit/list';
import type { PageProps } from '../../kit/ui';
import type { App } from '../../shared/types.gen';
import type { ReactNode } from 'react';
import { closeShift, moveCash, myShift, openShift, shifts } from './api';
import type { Shift } from './api';

const Line = ({ label, children, strong }: { label: string; children: ReactNode; strong?: boolean }) => <div className={strong ? 'strong' : ''}><dt>{label}</dt><dd>{children}</dd></div>;
const signed = (n: number) => (n > 0 ? '+' : n < 0 ? '−' : '') + fmtMoney(Math.abs(n));
/** What was counted against what the books say, once the shift is closed. */
const gapOf = (s: Shift) => s.closed_at ? (s.counted_cash ?? 0) - (s.expected_cash ?? 0) : null;
export function ShiftFigures({ s, config }: { s: Shift; config: App }) {
  const cash = config.paymentMethods[0] ?? ''; const difference = gapOf(s) ?? 0;
  return <dl className="totals shift-figures"><Line label="Tiền đầu ca">{fmtMoney(s.opening_cash)}</Line><Line label={`Thu ${cash.toLowerCase()}`}>{signed(s.cash_in)}</Line>{s.cash_out > 0 && <Line label="Hoàn tiền mặt">−{fmtMoney(s.cash_out)}</Line>}
    {s.moves.filter((m) => !m.method).map((m) => <Line key={m.id} label={m.reason}>{signed(m.kind === 'in' ? m.amount : -m.amount)}</Line>)}
    <Line label="Tiền mặt phải có" strong>{fmtMoney(s.expected)}</Line>
    {s.closed_at && <><Line label="Đếm được">{fmtMoney(s.counted_cash)}</Line><Line label="Chênh lệch"><span className={difference < 0 ? 'text-danger' : ''}>{difference ? signed(difference) : 'Khớp'}</span></Line></>}
    {s.methods.filter((m) => m.method !== cash).map((m) => <Line key={m.method} label={m.method + s.moves.filter((x) => x.method === m.method).map((x) => `, gồm ${signed(x.kind === 'in' ? x.amount : -x.amount)} do ${x.reason.charAt(0).toLowerCase()}${x.reason.slice(1)}`).join('')}>{m.amount < 0 ? signed(m.amount) : fmtMoney(m.amount)}</Line>)}</dl>;
}
interface Dialog { onClose: () => void; onSaved: () => void }
function Form({ id, title, button, send, note, children, onClose, onSaved }: { id: string; title: string; button: string; send: () => Promise<unknown>; note?: string; children: ReactNode } & Dialog) {
  const [error, setError] = useState(''); const [busy, setBusy] = useState(false);
  return <Modal title={title} onClose={onClose} footer={<><button className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" form={id} disabled={busy}>{button}</button></>}>
    <form id={id} className="form-grid" onSubmit={async (e) => { e.preventDefault(); e.stopPropagation(); setBusy(true); setError(''); try { await send(); onSaved(); } catch (x) { setError(message(x)); setBusy(false); } }}>
      {note && <p className="wide muted">{note}</p>}{children}{error && <p className="form-error wide" role="alert">{error}</p>}</form></Modal>;
}
export function ShiftOpen({ note, onClose, onSaved }: { note?: string } & Dialog) {
  const [cash, setCash] = useState(0);
  return <Form id="shift-open" title="Mở ca" button="Mở ca" send={() => openShift({ opening_cash: cash })} note={note} onClose={onClose} onSaved={onSaved}><Field label="Tiền mặt có sẵn trong két" wide><MoneyInput autoFocus placeholder="0" value={cash} onChange={setCash} /></Field></Form>;
}
function CashMove({ onClose, onSaved }: Dialog) {
  const [kind, setKind] = useState('out'); const [amount, setAmount] = useState(0); const [reason, setReason] = useState('');
  return <Form id="shift-move" title="Thu chi trong ca" button="Lưu" send={() => moveCash({ kind, amount, reason })} onClose={onClose} onSaved={onSaved}>
    <div className="wide pills">{([['out', 'Lấy tiền ra'], ['in', 'Bỏ tiền vào']] as const).map(([k, l]) => <button type="button" key={k} aria-pressed={kind === k} onClick={() => setKind(k)}>{l}</button>)}</div>
    <Field label="Số tiền"><MoneyInput autoFocus value={amount} onChange={setAmount} /></Field><Field label="Lý do"><input value={reason} maxLength={200} required onChange={(e) => setReason(e.target.value)} /></Field></Form>;
}
function Close({ s, config, onClose, onSaved }: { s: Shift; config: App } & Dialog) {
  const [counted, setCounted] = useState(0); const [note, setNote] = useState(''); const gap = counted - s.expected;
  return <Form id="shift-close" title="Chốt ca" button="Chốt ca" send={() => closeShift({ counted_cash: counted, note })} onClose={onClose} onSaved={onSaved}>
    <div className="wide"><ShiftFigures s={s} config={config} /></div>
    <Field label="Tiền mặt đếm được" hint={counted && gap ? `${gap > 0 ? 'Thừa' : 'Thiếu'} ${fmtMoney(Math.abs(gap))}` : counted ? 'Khớp với sổ' : ''}><MoneyInput autoFocus value={counted} onChange={setCounted} /></Field><Field label="Ghi chú"><input value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} /></Field></Form>;
}
// The till's own shift: open it, note cash in and out, count and close.
export function MyShift({ config, onClose, toast }: PageProps & { onClose: () => void }) {
  const { data: s, error, reload } = useApi(myShift); const [sub, setSub] = useState('');
  const saved = (text: string) => () => { setSub(''); reload(); toast(text); };
  return <><Modal title={s ? `Ca ${s.number}` : 'Ca làm việc'} onClose={onClose} footer={s ? <><button className="button" onClick={() => setSub('move')}>Thu chi trong ca</button><button className="button primary" onClick={() => setSub('close')}>Chốt ca</button></> : <button className="button primary" onClick={() => setSub('open')}>Mở ca</button>}>
    {error && <p className="form-error">{error}</p>}
    {s ? <><p className="muted">{s.user_name} mở ca lúc {fmtDateTime(s.opened_at)}, {s.count} phiếu thu chi.</p><ShiftFigures s={s} config={config} /></> : <Empty>Chưa mở ca. Mở ca để cuối ngày đối chiếu tiền trong két.</Empty>}</Modal>
    {sub === 'open' && <ShiftOpen onClose={() => setSub('')} onSaved={saved('Đã mở ca.')} />}{sub === 'move' && <CashMove onClose={() => setSub('')} onSaved={saved('Đã lưu.')} />}{s && sub === 'close' && <Close s={s} config={config} onClose={() => setSub('')} onSaved={saved('Đã chốt ca.')} />}</>;
}
export default function Shifts({ config }: Pick<PageProps, 'config'>) {
  const { data, error } = useApi(shifts); const [open, setOpen] = useState<Shift | null>(null);
  return <><PageHead title="Chốt ca" />
    <List name="l-shift" rows={data} error={error} onOpen={setOpen} columns={[
      { key: 'who', title: 'Nhân viên', at: 'main', cell: (s) => <Person name={s.user_name} sub={`${s.number} · ${fmtDateTime(s.opened_at)}`} /> },
      { key: 'state', title: 'Trạng thái', at: 'side', cell: (s) => s.closed_at ? <State tone="green">Đã chốt</State> : <State tone="blue">Đang mở</State> },
      { key: 'got', title: 'Đã thu', num: true, cell: (s) => <Money value={s.collected - s.refunded} quiet /> },
      { key: 'cash', title: 'Tiền mặt phải có', num: true, at: 'end', cell: (s) => <Money value={s.closed_at ? s.expected_cash : s.expected} /> },
      { key: 'gap', title: 'Chênh lệch', num: true, at: 'sub', cell: (s) => { const gap = gapOf(s); return gap === null ? '' : gap ? <Money value={signed(gap)} quiet tone={gap < 0 ? 'text-danger' : 'text-warn'} /> : <span className="muted">Khớp</span>; } },
    ]} none={{ icon: 'money', title: 'Chưa có ca nào', note: 'Thu ngân mở ca từ nút menu ở trang bán tại quầy. Cuối ca đếm tiền rồi chốt, chênh lệch sẽ hiện ở đây.' }} />
    {open && <Modal title={`Ca ${open.number}`} onClose={() => setOpen(null)}><p className="muted">{open.user_name}, từ {fmtDateTime(open.opened_at)}{open.closed_at && ` đến ${fmtDateTime(open.closed_at)}`}</p><ShiftFigures s={open} config={config} />{open.note && <p>{open.note}</p>}</Modal>}</>;
}
