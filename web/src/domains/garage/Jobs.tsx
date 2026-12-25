import { useEffect, useState } from 'react';
import { dateRange, type DateRange } from '../../kit/filters';
import { Icon } from '../../kit/icons';
import { byDay, List, Money, more } from '../../kit/list';
import { PageHead, type PageProps } from '../../kit/ui';
import { download, useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import { Link } from '../../shared/router';
import { can } from '../../shared/session';
import type { JobRow } from '../../shared/types.gen';
import { jobs, jobsCsv } from './api';
import { useOpen } from './bits';
import { Plate, Stage } from './drawings';
import { JobSheet } from './JobSheet';
import { soon, STAGES, time } from './labels';

export default function Jobs({ config, toast }: PageProps) {
  const [open, setOpen] = useOpen('/phieu-sua');
  const [q, setQ] = useState(''); const [stage, setStage] = useState(''); const [f, setF] = useState({ time: null as DateRange | null, technician: '', type: '' }); const [limit, setLimit] = useState(100); const [from, to] = dateRange(f.time);
  useEffect(() => setLimit(100), [q, stage, f]); const query = { q, stage, from, to, technician: f.technician, type: f.type };
  const { data, error, reload } = useApi(jobs({ ...query, limit })); const n = data?.stages;
  return <><PageHead title="Phiếu sửa">{can('reports') && <button className="button" onClick={() => void download(jobsCsv(query), 'phieu-sua.csv')}>Xuất Excel</button>}{can('jobs') && <Link className="button primary" to="/phieu-sua/moi"><Icon name="plus" size={17} />Nhận xe</Link>}</PageHead>
    <List name="l-job" rows={data?.rows} error={error} onOpen={(j) => setOpen(j.id)} group={byDay((rows: JobRow[]) => fmtMoney(rows.reduce((s, j) => s + (j.status === 'cancelled' ? 0 : j.total), 0)), more(data))} count={data?.count} onMore={() => setLimit(limit + 200)}
      tabs={{ label: 'Trạng thái', value: stage, onChange: setStage, tabs: [['', 'Tất cả', n?.all], ['open', 'Trong xưởng', n?.open], ['delivered', 'Đã giao', n?.delivered], ['debt', 'Còn nợ', n?.debt], ['cancelled', 'Đã hủy', n?.cancelled]] }}
      search={{ q, onQ: setQ, placeholder: 'Tìm biển số, SĐT, tên khách, số phiếu', values: f, onChange: setF, fields: [{ key: 'time', label: 'Ngày nhận xe', type: 'daterange' }, { key: 'technician', label: 'Thợ chính', type: 'select', options: config.technicians.map((t) => [t, t]) }, { key: 'type', label: 'Loại xe', type: 'segmented', options: config.vehicleTypes.map((t) => [t.id, t.label]) }] }}
      columns={[
        { key: 'car', title: 'Xe', at: 'main', width: '30%', cell: (j) => <div className="car"><Plate plate={j.plate} color={j.plate_color} /><div><b>{j.vehicle_name}</b><small>{j.customer_name}</small></div></div> },
        { key: 'work', title: 'Hạng mục', at: 'sub', cell: (j) => <span className="two">{j.work.length ? j.work.slice(0, 3).join(', ') + (j.work.length > 3 ? ` và ${j.work.length - 3} việc khác` : '') : j.complaint}</span> },
        { key: 'who', title: 'Thợ', width: 160, cell: (j) => <span className="quiet">{j.technician}<small>{j.number}, {time(j.received_at)}</small></span> },
        { key: 'stage', title: 'Trạng thái', at: 'side', width: 180, cell: (j) => <><Stage stage={j.stage}>{STAGES[j.stage]}</Stage>{j.late && <small className="text-danger">trễ hẹn {soon(j.promised_at)}</small>}</> },
        { key: 'total', title: 'Tổng tiền', num: true, at: 'end', width: 150, cell: (j) => <Money value={j.total || j.proposed_total} quiet={!j.total} sub={j.status === 'cancelled' ? '' : j.debt > 0 ? 'nợ ' + fmtMoney(j.debt) : j.status !== 'delivered' && j.paid > 0 ? 'đã cọc ' + fmtMoney(j.paid) : !j.total && j.proposed_total ? 'báo giá' : ''} tone={j.debt > 0 ? 'debt' : ''} /> },
      ]}
      foot={data && [`${data.count.toLocaleString('vi-VN')} phiếu`, ['Tổng tiền', fmtMoney(data.total)], data.debt > 0 && ['Khách còn nợ', fmtMoney(data.debt), 'text-danger']]}
      none={{ icon: 'job', title: 'Chưa có phiếu sửa nào', note: 'Khi xe vào xưởng, nhận xe để ghi yêu cầu của khách và lập báo giá.', action: can('jobs') && <Link className="button primary" to="/phieu-sua/moi">Nhận xe đầu tiên</Link> }} />
    {open && <JobSheet id={open} config={config} toast={toast} onChanged={reload} onClose={() => setOpen('')} />}</>;
}
