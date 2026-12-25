import { useEffect, useState } from 'react';
import { hooks, message } from '../../shared/api';
import { asset } from '../../shared/site';
import { Field, Modal } from '../../kit/ui';
import { ShiftOpen } from '../shifts/Shifts';
import type { PageProps, Toast } from '../../kit/ui';
import type { App } from '../../shared/types.gen';
import type { Extra } from '../../shared/api';
import type { ReactNode } from 'react';
import { changePassword, login, place, setup, typed } from './api';

interface GateProps { config: App; title: string; note?: string; button: string; onSubmit: (form: HTMLFormElement) => Promise<unknown>; children: ReactNode }
interface Entrance { config: App; onDone: () => void }
function Gate({ config, title, note, button, onSubmit, children }: GateProps) {
  const [error, setError] = useState(''); const [busy, setBusy] = useState(false);
  return <main className="login"><form onSubmit={async (e) => {
    e.preventDefault(); setBusy(true); setError('');
    try { await onSubmit(e.currentTarget); } catch (x) { setError(message(x)); setBusy(false); }
  }}>{config.brand.logo && <img src={asset(config.brand.logo)} alt="" height="38" />}<div><h1>{title}</h1>{note && <p className="muted">{note}</p>}</div>{children}
    {error && <p className="form-error" role="alert">{error}</p>}<button className="button primary" disabled={busy}>{button}</button></form></main>;
}
export const Login = ({ config, onDone }: Entrance) => <Gate config={config} title={config.brand.name} button="Đăng nhập" onSubmit={async (form) => { await login(typed<'username' | 'password'>(form)); onDone(); }}>
  {config.auth.mode === 'own' && <Field label="Tên đăng nhập"><input name="username" required autoFocus autoComplete="username" autoCapitalize="none" /></Field>}
  <Field label="Mật khẩu"><input type="password" name="password" required autoFocus={config.auth.mode !== 'own'} autoComplete="current-password" /></Field></Gate>;
export const Setup = ({ config, onDone }: Entrance) => <Gate config={config} title={`Thiết lập ${place(config)}`} note={`Chỉ làm một lần, để tạo tài khoản chủ ${place(config)}.`} button="Bắt đầu dùng" onSubmit={async (form) => { await setup(typed<'code' | 'shop' | 'name' | 'username' | 'password'>(form)); onDone(); }}>
  <Field label="Mã thiết lập" hint="In ra lúc cài đặt phần mềm"><input name="code" required autoFocus autoComplete="off" autoCapitalize="none" /></Field>
  <Field label={`Tên ${place(config)}`}><input name="shop" required maxLength={60} /></Field><Field label="Tên của bạn"><input name="name" required maxLength={60} autoComplete="name" /></Field>
  <Field label="Tên đăng nhập"><input name="username" required minLength={3} autoComplete="username" autoCapitalize="none" /></Field>
  <Field label="Mật khẩu" hint="Từ 8 ký tự"><input type="password" name="password" required minLength={8} autoComplete="new-password" /></Field></Gate>;

export function PasswordForm({ onClose, toast }: { onClose: () => void; toast: Toast }) {
  const [error, setError] = useState('');
  return <Modal title="Đổi mật khẩu" onClose={onClose} footer={<><button className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" form="password-form">Đổi mật khẩu</button></>}>
    <form id="password-form" className="form-grid" onSubmit={async (e) => { e.preventDefault(); setError(''); try { await changePassword(typed<'current' | 'password'>(e.currentTarget)); toast('Đã đổi mật khẩu. Các máy khác cần đăng nhập lại.'); onClose(); } catch (x) { setError(message(x)); } }}>
      <Field label="Mật khẩu hiện tại"><input type="password" name="current" required autoFocus autoComplete="current-password" /></Field>
      <Field label="Mật khẩu mới" hint="Từ 8 ký tự"><input type="password" name="password" required minLength={8} autoComplete="new-password" /></Field>
      {error && <p className="form-error wide" role="alert">{error}</p>}</form></Modal>;
}

// The server refused something a manager may allow, or asks for an open shift: ask here, then the same request goes on.
interface Ask { need: string; reason: string; again: boolean; answer: (extra: Extra | null) => void; n: number }
export function Gatekeeper({ config }: Pick<PageProps, 'config'>) {
  const [ask, setAsk] = useState<Ask | null>(null);
  useEffect(() => { hooks.need = (need, reason, again) => new Promise((answer) => { setAsk({ need, reason, again, answer, n: Math.random() }); }); return () => { hooks.need = null; }; }, []);
  if (!ask) return null; const done = (extra: Extra | null) => { setAsk(null); ask.answer(extra); };
  if (ask.need === 'shift') return <ShiftOpen note={ask.reason} onClose={() => done(null)} onSaved={() => done({})} />;
  const demo = config.auth.mode === 'demo'; if (config.auth.mode === 'host') return <Modal title="Cần người có quyền" onClose={() => done(null)}><p>{ask.reason}</p></Modal>;
  return <Modal key={ask.n} title="Cần quản lý duyệt" onClose={() => done(null)} footer={<><button className="button" onClick={() => done(null)}>Bỏ qua</button><button className="button primary" form="approve-form">Duyệt</button></>}>
    <form id="approve-form" className="form-grid" onSubmit={(e) => { e.preventDefault(); e.stopPropagation(); done({ approve: typed(e.currentTarget) }); }}>
      <p className={'wide' + (ask.again ? ' form-error' : '')}>{ask.reason}</p>
      <Field label="Tên đăng nhập của quản lý"><input name="username" required autoFocus defaultValue={demo ? 'quanly' : ''} autoComplete="off" autoCapitalize="none" /></Field>
      <Field label="Mật khẩu" hint={demo ? 'Bản demo không kiểm tra mật khẩu' : ''}><input type="password" name="password" required={!demo} autoComplete="off" /></Field></form></Modal>;
}
