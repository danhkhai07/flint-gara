// Vehicles whose next service is near, by date or by the kilometres they are expected to have run.
import { useState } from 'react';
import { ymd } from '../../kit/filters';
import { Icon } from '../../kit/icons';
import { ago, List } from '../../kit/list';
import { Field, Modal, PageHead, type PageProps, type Toast } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtDay } from '../../shared/format';
import { navigate } from '../../shared/router';
import { can } from '../../shared/session';
import type { VehicleRow } from '../../shared/types.gen';
import { remind, reminders } from './api';
import { Car, Choice, Failure, Phone, useWrite } from './bits';
import { dueText, fmtKm } from './labels';

const after = (days: number) => ymd(new Date(Date.now() + days * 864e5));
function Called({ car, onClose, onSaved, toast }: { car: VehicleRow; onClose: () => void; onSaved: () => void; toast: Toast }) {
  const [date, setDate] = useState(after(7)); const [note, setNote] = useState(''); const [busy, error, run] = useWrite(toast);
  return <Modal title={`Đã nhắc ${car.customer_name}`} onClose={onClose} footer={<><button className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" form="called-form" disabled={busy}>Lưu</button></>}><form id="called-form" className="stack" onSubmit={async (e) => { e.preventDefault(); if (await run(() => remind(car.id, { after: date, note }), 'Đã ghi. Máy sẽ nhắc lại vào ngày đã chọn.')) onSaved(); }}>
    <div className="field"><span>Nhắc lại sau</span><Choice label="Nhắc lại sau" value={date} options={[[after(3), '3 ngày'], [after(7), '1 tuần'], [after(30), '1 tháng'], [after(90), '3 tháng']]} onChange={setDate} /></div><Field label="Hoặc chọn ngày"><input type="date" value={date} min={after(1)} required onChange={(e) => setDate(e.target.value)} /></Field><Field label="Khách nói gì"><input value={note} maxLength={300} onChange={(e) => setNote(e.target.value)} /></Field><Failure>{error}</Failure></form></Modal>;
}
export default function Reminders({ config, toast }: PageProps) {
  const { data, error, reload } = useApi(reminders); const [called, setCalled] = useState<VehicleRow | null>(null);
  const message = (v: VehicleRow) => `${config.company.name} chào anh/chị ${v.customer_name}. Xe ${v.name} biển số ${v.plate} đã tới kỳ bảo dưỡng${v.next_km ? ` ${fmtKm(v.next_km)}` : ''}. Anh/chị gọi ${config.company.phone} để đặt lịch, gara sẽ giữ chỗ trước.`;
  async function copy(v: VehicleRow) { try { await navigator.clipboard.writeText(message(v)); toast('Đã chép tin nhắn, dán vào Zalo hoặc SMS.'); } catch { window.prompt('Chép tin nhắn này:', message(v)); } }
  return <><PageHead title="Nhắc bảo dưỡng" sub={data && data.length > 0 && `${data.length} xe tới hạn trong ${config.remindDays} ngày`} /><List name="l-remind" rows={data} error={error} columns={[
    { key: 'car', title: 'Xe', at: 'main', width: '27%', cell: (v) => <Car car={v} /> }, { key: 'due', title: 'Tới hạn', at: 'end', width: 125, cell: (v) => <><b className={(v.due_in ?? 0) < 0 ? 'text-danger' : 'text-warn'}>{dueText(v.due_in)}</b><small>{fmtDay(v.due)}</small></> },
    { key: 'why', title: 'Vì sao', width: '17%', cell: (v) => <span className="quiet">{v.due_by === 'km' ? <>Sắp chạm {fmtKm(v.next_km)}<small>nay chừng {fmtKm(v.km_now)}</small></> : <>Hẹn lần trước<small>vào xưởng {ago(v.last_visit).toLowerCase()}</small></>}</span> },
    { key: 'who', title: 'Khách', at: 'sub', cell: (v) => <>{v.customer_name}<small><Phone value={v.customer_phone} />{v.remind_note && ` · ${v.remind_note}`}</small></> },
    can('jobs') && { key: 'do', title: '', at: 'more', className: 'row-actions', width: 330, cell: (v) => <><button type="button" className="button compact" onClick={() => void copy(v)}>Chép tin nhắn</button><button type="button" className="button compact" onClick={() => setCalled(v)}>Đã nhắc</button><button type="button" className="button compact" onClick={() => navigate('/phieu-sua/moi?vehicle=' + v.id)}><Icon name="plus" size={15} />Nhận xe</button></> },
  ]} none={{ icon: 'bell', title: 'Chưa có xe nào tới hạn', note: 'Khi giao xe, hẹn lần bảo dưỡng sau theo ngày hoặc theo số km. Tới gần hạn xe sẽ hiện ở đây.' }} />{called && <Called car={called} toast={toast} onClose={() => setCalled(null)} onSaved={() => { setCalled(null); reload(); }} />}</>;
}
