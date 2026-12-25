import { useState } from 'react';
import { useApi, message } from '../../shared/api';
import { fmtDateTime } from '../../shared/format';
import { PageHead, Modal, Field, useForm } from '../../kit/ui';
import { List, Person, State } from '../../kit/list';
import type { PageProps, Toast } from '../../kit/ui';
import type { AccessUser, Role, RoleInput, UsersView } from '../../shared/types.gen';
import type { FormEvent } from 'react';
import { people, place, savePerson, saveRoles } from './api';

function UserForm({ user, roles, demo, onClose, onSaved }: { user: AccessUser | null; roles: Role[]; demo: boolean; onClose: () => void; onSaved: () => void }) {
  const { form, set } = useForm({ name: user?.name ?? '', username: user?.username ?? '', role: user?.role ?? (['cashier', 'adviser', 'sales'].find((id) => roles.some((r) => r.id === id)) ?? ''), active: user?.active ?? true, password: '' }); const [error, setError] = useState('');
  async function save(e: FormEvent) { e.preventDefault(); setError(''); const { name, username, role, active, password } = form; try { await savePerson(user?.id, { name, username, role, active, ...(password && { password }) }); onSaved(); } catch (x) { setError(message(x)); } }
  return <Modal title={user ? 'Sửa tài khoản' : 'Thêm tài khoản'} onClose={onClose} footer={<><button className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" form="user-form">Lưu</button></>}>
    <form id="user-form" className="form-grid" onSubmit={save}><Field label="Tên nhân viên"><input value={form.name} required autoFocus maxLength={60} onChange={(e) => set('name', e.target.value)} /></Field>
      <Field label="Tên đăng nhập"><input value={form.username} required minLength={3} maxLength={60} autoCapitalize="none" autoComplete="off" onChange={(e) => set('username', e.target.value)} /></Field>
      <Field label="Vai trò"><select value={form.role} onChange={(e) => set('role', e.target.value)}>{roles.map((r) => <option key={r.id} value={r.id}>{r.label}</option>)}</select></Field>
      {!demo && <Field label={user ? 'Mật khẩu mới' : 'Mật khẩu'} hint={user ? 'Bỏ trống nếu không đổi' : 'Từ 8 ký tự'}><input type="password" value={form.password} required={!user} minLength={8} autoComplete="new-password" onChange={(e) => set('password', e.target.value)} /></Field>}
      {user && <label className="check wide"><input type="checkbox" checked={form.active} onChange={(e) => set('active', e.target.checked)} />Được đăng nhập</label>}
      {error && <p className="form-error wide" role="alert">{error}</p>}</form></Modal>;
}
function Roles({ data, owner, first, discounts, onSaved, toast }: { data: UsersView; owner: string; first: string; discounts: boolean; onSaved: () => void; toast: Toast }) {
  const [roles, setRoles] = useState<RoleInput[]>(data.roles.filter((r) => r.id !== 'owner')); const [dirty, setDirty] = useState(false);
  const change = (i: number, v: Partial<RoleInput>) => { setDirty(true); setRoles(roles.map((r, j) => j === i ? { ...r, ...v } : r)); };
  async function save() { try { await saveRoles({ roles }); setDirty(false); onSaved(); toast('Đã lưu quyền.'); } catch (e) { toast(message(e), 'error'); } }
  return <section className="roles"><h2>Quyền theo vai trò</h2><p className="muted">Chủ {owner} làm được mọi việc. Việc ngoài quyền thì máy hỏi tài khoản quản lý để duyệt tại chỗ.</p>
    <div className="table-wrap"><table className="table"><thead><tr><th>Việc</th>{roles.map((r, i) => <th key={r.id || i}><input className="role-name" value={r.label} aria-label="Tên vai trò" onChange={(e) => change(i, { label: e.target.value })} /></th>)}</tr></thead>
      <tbody>{data.permissions.filter((p) => p.id !== 'users').map(({ id: p, label: l }) => <tr key={p}><td>{l}</td>{roles.map((r, i) => <td key={r.id || i}><input type="checkbox" aria-label={`${r.label}: ${l}`} checked={r.can.includes(p)} onChange={(e) => change(i, { can: e.target.checked ? [...r.can, p] : r.can.filter((x) => x !== p) })} /></td>)}</tr>)}
        {discounts && <tr><td>Giảm giá tối đa (%)</td>{roles.map((r, i) => <td key={r.id || i}><input type="number" min="0" max="100" className="num-input" aria-label={`${r.label}: giảm tối đa`} value={r.maxDiscount ?? ''} onChange={(e) => change(i, { maxDiscount: e.target.value })} /></td>)}</tr>}</tbody></table></div>
    <div className="page-actions"><button className="button" onClick={() => { setDirty(true); setRoles([...roles, { id: '', label: 'Vai trò mới', can: first ? [first] : [], maxDiscount: 0 }]); }}>Thêm vai trò</button><button className="button primary" disabled={!dirty} onClick={save}>Lưu quyền</button></div></section>;
}
export default function Users({ config, toast }: PageProps) {
  const { data, error, reload } = useApi(people); const [editing, setEditing] = useState<AccessUser | 'new' | null>(null); const host = config.auth.mode === 'host';
  return <><PageHead title="Tài khoản">{!host && <button className="button primary" onClick={() => setEditing('new')}>Thêm tài khoản</button>}</PageHead>{error && <p className="form-error">{error}</p>}
    {host ? <p className="muted">Đăng nhập và tài khoản do trang web chính quản lý.</p> : <List name="l-user" rows={data?.users} onOpen={setEditing} columns={[{ key: 'who', title: 'Nhân viên', at: 'main', cell: (u) => <Person name={u.name} sub={u.username} tag={!u.active && <State>Đã khóa</State>} /> },
      { key: 'role', title: 'Vai trò', at: 'end', cell: (u) => data?.roles.find((r) => r.id === u.role)?.label }, { key: 'last', title: 'Đăng nhập gần nhất', cell: (u) => <span className="quiet">{fmtDateTime(u.last_login) || 'Chưa đăng nhập'}</span> }]} />}
    {data && <Roles data={data} owner={place(config)} first={config.modules.includes('gara') ? 'work' : 'sell'} discounts onSaved={reload} toast={toast} />}
    {data && editing && <UserForm user={editing === 'new' ? null : editing} roles={data.roles} demo={config.auth.mode === 'demo'} onClose={() => setEditing(null)} onSaved={() => { setEditing(null); reload(); toast('Đã lưu tài khoản.'); }} />}</>;
}
