import { createContext, useContext, useEffect, useLayoutEffect, useRef, useState, type ChangeEvent, type HTMLAttributes, type InputHTMLAttributes, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { fmtMoney, normalize } from '../shared/format';
import { Link } from '../shared/router';
import { asset } from '../shared/site';
import type { App } from '../shared/types.gen';
import { Icon } from './icons';
import { topMenu } from './layout';
import { Thumb, useExit } from './motion';

// Pages of one section share a heading: the current page is the title, its neighbours sit beside it.
export interface SectionInfo { label: string; links: MenuLink[]; path: string }
export type MenuLink = [path: string, label: string, needs: string];
export const Section = createContext<SectionInfo | null | undefined>(null);
// With the menu on top the search box of a list sits in the page heading, between the title and the buttons.
export function useHeadSlot() {
  const [slot, setSlot] = useState<Element | null>(null);
  useLayoutEffect(() => { if (topMenu()) setSlot(document.querySelector('.head-search')); }, []);
  return slot;
}
// A row of tabs wider than the phone starts at the chosen one.
function useInView(of: string, deps: readonly unknown[]) { const ref = useRef<HTMLDivElement>(null); useLayoutEffect(() => { const row = ref.current; const on = row?.querySelector<HTMLElement>(of); if (row && on && row.scrollWidth > row.clientWidth) row.scrollLeft = on.offsetLeft - (row.clientWidth - on.offsetWidth) / 2; }, deps); return ref; }
export function PageHead({ title, children, sub }: { title: string; children?: ReactNode; sub?: ReactNode }) {
  const row = useInView('[aria-current]', []);
  const section = useContext(Section); const here = section && section.links.length > 1 && section.links.find(([to]) => to === section.path);
  return <div className="page-head">
    <div><h1>{here ? here[1] : title}</h1>{sub && <p className="muted">{sub}</p>}</div>
    {topMenu() && <div className="head-search" />}
    {children && <div className="page-actions">{children}</div>}
    {here && <nav className="heads" ref={row} aria-label={section.label}>{section.links.map(([to, label]) => <Link key={to} to={to} aria-current={to === section.path ? 'page' : undefined}>{label}</Link>)}</nav>}
  </div>;
}

export function Modal({ title, onClose, children, wide, footer, sheet, sub, className = '' }: { title: string; onClose: () => void; children?: ReactNode; wide?: boolean; footer?: ReactNode; sheet?: boolean; sub?: ReactNode; className?: string }) {
  const ref = useRef<HTMLDivElement>(null); const shell = useRef<HTMLDivElement>(null); useExit(shell, 170); const [prev] = useState(() => document.activeElement); // before a field with autoFocus takes it
  useEffect(() => {
    if (!ref.current?.contains(document.activeElement)) ref.current?.focus();
    const me = ref.current!; const stack = () => [...document.querySelectorAll('.overlay:not([data-ghost]) .modal')];
    const onKey = (e: KeyboardEvent) => { // only the top dialog closes and keeps the focus inside
      if (stack().at(-1) !== me) return;
      if (e.key === 'Escape') { onClose(); return; }
      if (e.key !== 'Tab') return;
      const all = [...me.querySelectorAll<HTMLElement>('a[href], button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled)')].filter((el) => el.offsetParent); const at = document.activeElement;
      const [edge, to] = e.shiftKey ? [all[0], all.at(-1)] : [all.at(-1), all[0]];
      if (to && (at === edge || (at === me && e.shiftKey) || !me.contains(at))) { e.preventDefault(); to.focus(); }
    };
    window.addEventListener('keydown', onKey);
    document.body.classList.add('modal-open');
    return () => { window.removeEventListener('keydown', onKey); if (stack().filter((m) => m !== me).length === 0) document.body.classList.remove('modal-open'); if (prev instanceof HTMLElement) prev.focus(); };
  }, []);
  return createPortal(<div className={'overlay' + (sheet ? ' side-sheet' : '')} ref={shell} onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
    <div className={'modal' + (wide ? ' wide' : '') + (className && ' ' + className)} role="dialog" aria-modal="true" aria-label={title} tabIndex={-1} ref={ref}>
      <div className="modal-head"><div><h2>{title}</h2>{sub}</div><button className="icon-btn" aria-label="Đóng" onClick={onClose}><Icon name="close" size={16} /></button></div>
      <div className="modal-body">{children}</div>
      {footer && <div className="modal-foot">{footer}</div>}
    </div>
  </div>, document.body);
}

// Whatever opens over the page: a menu, a result list, a panel. It grows out of its button and fades when it goes.
export function Drop({ as = 'div', className = '', ...rest }: { as?: 'div' | 'ul' } & HTMLAttributes<HTMLElement>) {
  const ref = useRef<HTMLDivElement>(null); useExit(ref);
  const Tag = as as 'div'; return <Tag ref={ref} className={'drop-in ' + className} {...rest} />; // a list and a box take the same attributes
}

// Secondary actions: [{ label, onClick, danger }]
export interface MenuItem { label: string; onClick: () => void; danger?: boolean }
export function Menu({ items, label = 'Thao tác khác' }: { items: (MenuItem | false | null | undefined | 0 | '')[]; label?: string }) {
  const [open, setOpen] = useState(false); const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return undefined;
    const close = (e: MouseEvent) => { if (!ref.current?.contains(e.target as Node)) setOpen(false); };
    document.addEventListener('mousedown', close); return () => document.removeEventListener('mousedown', close);
  }, [open]);
  const list = items.filter((i) => typeof i === 'object' && i !== null);
  return list.length > 0 && <div className="menu" ref={ref} onKeyDown={(e) => { if (e.key === 'Escape' && open) { e.nativeEvent.stopImmediatePropagation(); setOpen(false); } }}>
    <button type="button" className="button" aria-haspopup="menu" aria-expanded={open} onClick={() => setOpen(!open)}>{label}</button>
    {open && <Drop className="menu-list" role="menu">{list.map((i) => <button key={i.label} type="button" role="menuitem" className={i.danger ? 'danger' : ''} onClick={() => { setOpen(false); i.onClick(); }}>{i.label}</button>)}</Drop>}</div>;
}

export function Meter({ value, tone = '' }: { value: number; tone?: string }) {
  return <span className={'meter ' + tone} role="img" aria-label={value + '%'}><span style={{ width: value + '%' }} /></span>;
}

// Product picture, or the icon of its category
// A picture shown before is drawn together with its row instead of popping in after it.
const drawn = new Set<string>();
export interface Pictured { image?: string | null; category?: string | null }
export function Photo({ item, config, className = '' }: { item?: Pictured | null; config?: App; className?: string }) {
  const image = item?.image;
  return image ? <img className={'photo ' + className} src={asset(image)} alt="" loading={drawn.has(image) ? 'eager' : 'lazy'} decoding={drawn.has(image) ? 'sync' : 'async'} onLoad={() => drawn.add(image)} draggable="false" />
    : <span className={'photo blank ' + className}><Icon name={config?.categoryIcons[item?.category ?? ''] ?? 'box'} size={24} /></span>;
}

export type Tab<K extends string = string> = [value: K, label: string, count?: number];
export function Tabs<K extends string>({ tabs, value, onChange, label }: { tabs: Tab<K>[]; value: K; onChange: (value: K) => void; label: string }) {
  const row = useInView('[aria-selected="true"]', [value]);
  return <div className="tabs" ref={row} role="tablist" aria-label={label}>{tabs.map(([k, l, n]) => <button key={k} type="button" role="tab" aria-selected={value === k} onClick={() => onChange(k)}>{l}{n !== undefined && <span>{n}</span>}</button>)}<Thumb /></div>;
}

// Lists show the newest part first; the rest is loaded on request.
export function More({ shown = 0, count = 0, onMore }: { shown?: number; count?: number; onMore?: () => void }) {
  return count > shown && <p className="more"><span className="muted">Đang hiện {shown.toLocaleString('vi-VN')} trong {count.toLocaleString('vi-VN')}</span> <button type="button" className="linkish" onClick={onMore}>Xem thêm</button></p>;
}

export function Badge({ tone = 'gray', children }: { tone?: string; children: ReactNode }) {
  return <span className={'badge ' + tone}>{children}</span>;
}

export function Empty({ children }: { children: ReactNode }) {
  return <div className="empty">{children}</div>;
}

export function Field({ label, children, hint, wide }: { label: string; children: ReactNode; hint?: ReactNode; wide?: boolean }) {
  return <label className={'field' + (wide ? ' wide' : '')}><span>{label}</span>{children}{hint && <small className="muted">{hint}</small>}</label>;
}

export function Search({ value, onChange, placeholder = 'Tìm kiếm…' }: { value: string; onChange: (value: string) => void; placeholder?: string }) {
  return <label className="search"><span className="sr-only">{placeholder}</span>
    <input type="search" value={value} placeholder={placeholder} onChange={(e) => onChange(e.target.value)} />
  </label>;
}

export function MoneyInput({ value, onChange, ...rest }: { value: number; onChange: (value: number) => void } & Omit<InputHTMLAttributes<HTMLInputElement>, 'value' | 'onChange'>) {
  const [text, setText] = useState(value ? fmtMoney(value) : '');
  useEffect(() => { if (Number(text.replace(/\D/g, '')) !== value) setText(value ? fmtMoney(value) : ''); }, [value]);
  return <input inputMode="numeric" {...rest} value={text} onChange={(e) => {
    const n = Number(e.target.value.replace(/\D/g, '')) || 0;
    setText(n ? fmtMoney(n) : ''); onChange(n);
  }} />;
}

// Searchable single choice; options: [{ id, label, sub }]
export interface Choosable { id: string; label: string; sub?: string }
export function Combo({ value, options, onPick, placeholder, label, autoFocus, id }: { value: string; options: Choosable[]; onPick: (id: string) => void; placeholder?: string; label: string; autoFocus?: boolean; id?: string }) {
  const [q, setQ] = useState<string | null>(null); const [active, setActive] = useState(0);
  const chosen = options.find((o) => o.id === value);
  const list = q === null ? [] : options.filter((o) => normalize(o.label + ' ' + (o.sub ?? '')).includes(normalize(q.trim()))).slice(0, 30);
  const pick = (o: Choosable) => { onPick(o.id); setQ(null); }; const box = useRef<HTMLDivElement>(null);
  useEffect(() => { box.current?.querySelector('li.active')?.scrollIntoView({ block: 'nearest' }); }, [active]);
  useLayoutEffect(() => { // the list ends inside the dialog or panel it opens in, instead of being cut off by it
    const field = box.current; const list = field?.querySelector<HTMLElement>('.choices:not([data-ghost])'); if (!field || !list) return;
    let frame = field.parentElement; while (frame && !/auto|scroll|hidden/.test(getComputedStyle(frame).overflowY)) frame = frame.parentElement;
    const end = Math.min(window.innerHeight, frame && frame !== document.body ? frame.getBoundingClientRect().bottom : Infinity); const room = end - field.getBoundingClientRect().bottom - 14;
    list.style.maxHeight = Math.min(340, Math.max(150, room)) + 'px';
  }, [q === null]);
  return <div className="combo" ref={box}>
    <input id={id} role="combobox" aria-expanded={q !== null} aria-label={label} autoFocus={autoFocus} placeholder={placeholder} value={q ?? chosen?.label ?? ''}
      onFocus={() => { setQ(''); setActive(0); }} onBlur={() => setTimeout(() => setQ(null), 150)} onChange={(e) => { setQ(e.target.value); setActive(0); }}
      onKeyDown={(e) => {
        if (e.key === 'ArrowDown') { e.preventDefault(); setActive((a) => Math.min(a + 1, list.length - 1)); }
        if (e.key === 'ArrowUp') { e.preventDefault(); setActive((a) => Math.max(a - 1, 0)); }
        if (e.key === 'Enter') { e.preventDefault(); const o = list[active]; if (o) { pick(o); e.currentTarget.blur(); } }
        if (e.key === 'Escape' && q !== null) { e.stopPropagation(); e.currentTarget.blur(); }
      }} />
    {q !== null && <Drop as="ul" className="picker-list choices" role="listbox">{list.map((o, i) => <li key={o.id} role="option" aria-selected={i === active} className={i === active ? 'active' : ''}
      onMouseDown={(e) => { e.preventDefault(); pick(o); if (document.activeElement instanceof HTMLElement) document.activeElement.blur(); }}><span>{o.label}</span><span className="muted">{o.sub}</span></li>)}
      {!list.length && <li className="muted">Không tìm thấy</li>}</Drop>}
  </div>;
}

export type Toast = (text: string, tone?: 'error') => void;
export function useToast(): [ReactNode, Toast] {
  const [toast, setToast] = useState<{ text: string; tone?: string; at: number } | null>(null);
  useEffect(() => { if (!toast) return undefined; const t = setTimeout(() => setToast(null), 3200); return () => clearTimeout(t); }, [toast]);
  return [toast && <Drop key={toast.at} className={'toast ' + (toast.tone ?? '')} role="status"><Icon name={toast.tone === 'error' ? 'close' : 'check'} size={18} />{toast.text}</Drop>, (text, tone) => setToast({ text, tone, at: Date.now() })];
}

/** What every page is given. */
export interface PageProps { config: App; toast: Toast }

type Typing = ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>;
/** The state of a form: `on('name')` is the onChange of a field, `set('name', value)` changes it from code. */
export function useForm<T extends object>(start: T | (() => T)) {
  const [form, setForm] = useState<T>(start);
  const change = (part: Partial<T>) => setForm((f) => ({ ...f, ...part }));
  const set = <K extends keyof T>(key: K, value: T[K]) => setForm((f) => ({ ...f, [key]: value }));
  const on = (key: keyof T) => (e: Typing | number) => {
    const value = typeof e === 'number' ? e : e.target instanceof HTMLInputElement && e.target.type === 'checkbox' ? e.target.checked : e.target.value;
    setForm((f) => ({ ...f, [key]: value }));
  };
  return { form, set, on, change };
}
