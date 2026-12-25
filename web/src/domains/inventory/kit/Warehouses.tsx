import { useState } from 'react';
import { useApi, message } from '../../../shared/api';
import { fmtMoney } from '../../../shared/format';
import { can } from '../../../shared/session';
import { PageHead, Modal, Field, useForm } from '../../../kit/ui';
import { List, Lead, State, Money } from '../../../kit/list';
import type { PageProps } from '../../../kit/ui';
import type { App, WarehouseView } from '../../../shared/types.gen';
import type { FormEvent } from 'react';
import { saveWarehouse, warehouses } from '../api';

export function WarehouseForm({ wh, config, onClose, onSaved }: { wh: WarehouseView | null; config: App; onClose: () => void; onSaved: () => void }) {
  const { form, on } = useForm(wh ?? { code: '', name: '', address: '', active: true });
  const [error, setError] = useState('');
  async function save(e: FormEvent) {
    e.preventDefault(); setError('');
    try { await saveWarehouse(wh?.id, { code: form.code, name: form.name, address: form.address, active: form.active }); onSaved(); }
    catch (x) { setError(message(x)); }
  }
  return <Modal title={(wh ? 'Sửa ' : 'Thêm ') + config.labels.warehouse.toLowerCase()} onClose={onClose}
    footer={<><button className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" form="wh-form">Lưu</button></>}>
    <form id="wh-form" className="form-grid" onSubmit={save}>
      <Field label="Mã" hint={wh ? '' : 'Bỏ trống để tự sinh'}><input value={form.code} onChange={on('code')} maxLength={30} /></Field>
      <Field label="Tên"><input value={form.name} onChange={on('name')} required maxLength={200} autoFocus /></Field>
      <Field label="Địa chỉ" wide><input value={form.address} onChange={on('address')} maxLength={300} /></Field>
      {wh && <label className="check wide"><input type="checkbox" checked={form.active} onChange={on('active')} /> Đang sử dụng</label>}
      {error && <p className="form-error wide" role="alert">{error}</p>}
    </form>
  </Modal>;
}

export default function Warehouses({ config, toast }: PageProps) {
  const { data, error, reload } = useApi(warehouses);
  const [editing, setEditing] = useState<WarehouseView | 'new' | null>(null);
  return <>
    <PageHead title={'Danh sách ' + config.labels.warehouse.toLowerCase()}><button className="button primary" onClick={() => setEditing('new')}>Thêm {config.labels.warehouse.toLowerCase()}</button></PageHead>
    <List name="l-wh" rows={data} error={error} onOpen={setEditing}
      columns={[
        { key: 'name', title: config.labels.warehouse, at: 'main', cell: (w) => <Lead title={w.name} sub={[w.code, w.address].filter(Boolean).join(' · ')} tag={!w.active && <State>Ngừng dùng</State>} /> },
        { key: 'skus', title: 'Mặt hàng đang có', num: true, cell: (w) => <span className="quiet">{w.sku_count}</span> },
        can('cost') && { key: 'value', title: 'Giá trị tồn', num: true, at: 'end', cell: (w) => <Money value={w.stock_value} /> },
      ]}
      foot={data && [`${data.length} ${config.labels.warehouse.toLowerCase()}`, can('cost') && ['Giá trị tồn', fmtMoney(data.reduce((s, w) => s + w.stock_value, 0))]]} />
    {editing && <WarehouseForm wh={editing === 'new' ? null : editing} config={config} onClose={() => setEditing(null)}
      onSaved={() => { setEditing(null); reload(); toast('Đã lưu kho.'); }} />}
  </>;
}
