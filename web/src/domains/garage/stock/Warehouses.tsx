import { useState } from 'react';
import { Icon } from '../../../kit/icons';
import { State } from '../../../kit/list';
import { PageHead, type PageProps } from '../../../kit/ui';
import { useApi } from '../../../shared/api';
import { fmtMoney } from '../../../shared/format';
import type { WarehouseView } from '../../../shared/types.gen';
import { warehouses } from '../../inventory/api';
import { WarehouseForm } from '../../inventory/kit/Warehouses';

export default function Warehouses({ config, toast }: PageProps) {
  const { data, reload } = useApi(warehouses);
  const [editing, setEditing] = useState<WarehouseView | 'new' | null>(null);
  return <>
    <PageHead title={'Danh sách ' + config.labels.warehouse.toLowerCase()} sub="Mỗi kho có tồn riêng; chuyển hàng giữa các kho bằng phiếu chuyển kho.">
      <button className="button primary" onClick={() => setEditing('new')}><Icon name="plus" size={17} />Thêm {config.labels.warehouse.toLowerCase()}</button>
    </PageHead>
    <div className="cards">{data?.map((w) => <article key={w.id} className="panel wh-card">
      <div className="row"><h2>{w.name}</h2>{w.active ? <State tone="green">Đang dùng</State> : <State>Ngừng</State>}</div>
      <p className="muted">{w.code}{w.address ? ' · ' + w.address : ''}</p>
      <dl className="facts"><div><dt>Mã có tồn</dt><dd>{w.sku_count}</dd></div><div><dt>Giá trị tồn</dt><dd>{w.stock_value === undefined ? '' : fmtMoney(w.stock_value)}</dd></div></dl>
      <button className="button compact" onClick={() => setEditing(w)}>Sửa</button>
    </article>)}</div>
    {editing && <WarehouseForm wh={editing === 'new' ? null : editing} config={config} onClose={() => setEditing(null)}
      onSaved={() => { setEditing(null); reload(); toast('Đã lưu kho.'); }} />}
  </>;
}
