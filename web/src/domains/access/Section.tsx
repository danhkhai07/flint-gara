// One part of the settings page: it keeps what was changed until it is saved, and saves only that.
import { useState, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import type { PageProps } from '../../kit/ui';
import { message } from '../../shared/api';
import type { App } from '../../shared/types.gen';
import { saveSettings } from './api';

export function Words({ label, value, onChange, hint }: { label: string; value: string[]; onChange: (value: string[]) => void; hint?: string }) {
  const [text, setText] = useState('');
  const add = () => { const more = text.split(',').map((x) => x.trim()).filter((x) => x && !value.includes(x)); if (more.length) onChange([...value, ...more]); setText(''); };
  return <div className="field wide"><span>{label}</span><div className="words">{value.map((v) => <span key={v}>{v}<button type="button" aria-label={'Bỏ ' + v} onClick={() => onChange(value.filter((x) => x !== v))}><Icon name="close" size={16} /></button></span>)}
    <input value={text} placeholder="Thêm…" aria-label={'Thêm ' + label} maxLength={60} onChange={(e) => setText(e.target.value)} onBlur={add} onKeyDown={(e) => { if (e.key === 'Enter' || e.key === ',') { e.preventDefault(); add(); } }} /></div>{hint && <small className="muted">{hint}</small>}</div>;
}

export interface Change {
  <K extends keyof App>(key: K, value: App[K]): void;
}
/** Changes some fields of a setting that is a group of them. */
export type ChangePart = <K extends 'brand' | 'company' | 'transfer' | 'intake' | 'booking'>(key: K, value: Partial<App[K]>) => void;
export interface SectionBase { config: App; onSaved: () => Promise<void>; toast: PageProps['toast'] }
export function Section({ title, keys, config, onSaved, toast, children }: SectionBase & { title: string; keys: (keyof App)[]; children: (form: App, set: Change, sub: ChangePart) => ReactNode }) {
  const [draft, setDraft] = useState<Partial<App>>({}); const [busy, setBusy] = useState(false); const form = { ...config, ...draft };
  const set: Change = (k, v) => setDraft((d) => ({ ...d, [k]: v })); const sub: ChangePart = (k, v) => set(k, { ...form[k], ...v });
  async function save() { setBusy(true); try { await saveSettings(Object.fromEntries(keys.filter((k) => draft[k] !== undefined).map((k) => [k, draft[k]]))); await onSaved(); setDraft({}); toast('Đã lưu cấu hình.'); } catch (e) { toast(message(e), 'error'); } finally { setBusy(false); } }
  return <section className="setting"><h2>{title}</h2><div className="form-grid">{children(form, set, sub)}</div>{Object.keys(draft).length > 0 && <div className="page-actions"><button className="button" onClick={() => setDraft({})}>Bỏ thay đổi</button><button className="button primary" disabled={busy} onClick={save}>Lưu</button></div>}</section>;
}
