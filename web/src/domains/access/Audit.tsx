import { useState } from 'react';
import { useApi } from '../../shared/api';
import { PageHead } from '../../kit/ui';
import { List, Lead, byDay, clock } from '../../kit/list';
import type { DateRange } from '../../kit/filters';
import { dateRange } from '../../kit/filters';
import { audit } from './api';

export default function Audit() {
  const [q, setQ] = useState(''); const [f, setF] = useState({ time: null as DateRange | null, user: '', approved: false }); const [limit, setLimit] = useState(100); const [from, to] = dateRange(f.time);
  const { data, error } = useApi(audit({ q, from, to, user: f.user, approved: f.approved ? '1' : '', limit }));
  return <><PageHead title="Nhật ký" /><List name="l-audit" rows={data?.rows} error={error} group={byDay()} count={data?.count} onMore={() => setLimit(limit + 200)}
    search={{ q, onQ: setQ, placeholder: 'Tìm việc, số chứng từ, tên', values: f, onChange: setF, fields: [{ key: 'time', label: 'Thời gian', type: 'daterange' }, { key: 'user', label: 'Người làm', type: 'select', options: (data?.users ?? []).map((u) => [u, u]) }, { key: 'approved', label: 'Chỉ việc có quản lý duyệt', type: 'check' }] }}
    columns={[
      { key: 'at', title: 'Giờ', width: 80, cell: (r) => <span className="quiet">{clock(r.at)}</span> },
      { key: 'what', title: 'Việc', at: 'main', cell: (r) => <Lead title={`${r.action} ${r.target}`} sub={r.detail} /> },
      { key: 'who', title: 'Người làm', at: 'end', width: '30%', cell: (r) => <>{r.user_name}{r.approved_by && <small>{r.approved_by} duyệt</small>}</> },
    ]} none={{ title: 'Chưa có ghi nhận nào', note: 'Mỗi lần tạo, sửa, hủy chứng từ hay đổi cấu hình đều được ghi lại ở đây.' }} /></>;
}
