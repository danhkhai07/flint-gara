// The filters of a list: a search box with a panel, or with the menu on top a column beside the list.
import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { DATE_PRESETS, type Choice, type DateRange } from '../shared/filters';
import { Icon } from './icons';
import { Drop, useHeadSlot } from './ui';

export { dateRange, type Choice, type DateRange } from '../shared/filters';
export type FilterValue = string | boolean | DateRange | null;
export type FilterValues = Record<string, FilterValue>;
export type FilterField<V> = { key: keyof V & string; label: string } & ({ type: 'daterange' } | { type: 'check' } | { type: 'select' | 'segmented'; options: Choice[]; all?: string });
type Any = FilterField<FilterValues>;

const pad = (n: number) => String(n).padStart(2, '0');
export const ymd = (d: Date) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
const range = (v: FilterValue | undefined) => typeof v === 'object' ? v : null;
const none = (f: Any): FilterValue => f.type === 'daterange' ? null : f.type === 'check' ? false : '';
export const isSet = (v: FilterValue | undefined) => typeof v === 'object' ? Boolean(v?.preset && (v.preset !== 'custom' || v.from || v.to)) : Boolean(v);
export const noFilters = <V extends FilterValues>(fields: FilterField<V>[], values: V): V => ({ ...values, ...Object.fromEntries(fields.map((f) => [f.key, none(f as Any)])) });
function display(f: Any, value: FilterValue | undefined) {
  if (f.type === 'check') return f.label;
  if (f.type === 'daterange') {
    const v = range(value); if (!v) return '';
    if (v.preset !== 'custom') return DATE_PRESETS.find(([k]) => k === v.preset)?.[1];
    const fmt = (s?: string) => s ? s.split('-').reverse().slice(0, 2).join('/') : '…';
    return `${fmt(v.from)} – ${fmt(v.to)}`;
  }
  return f.options.find(([k]) => k === value)?.[1] ?? String(value);
}

export function FilterFields<V extends FilterValues>({ fields, values, onChange }: { fields: FilterField<V>[]; values: V; onChange: (values: V) => void }) {
  const set = (key: string, v: FilterValue) => onChange({ ...values, [key]: v });
  return fields.map((f) => { const value = values[f.key]; const time = range(value); return <div key={f.key} className="filter-field">
    {f.type !== 'check' && <span className="filter-label">{f.label}</span>}
    {f.type === 'select' && <select aria-label={f.label} value={String(value ?? '')} onChange={(e) => set(f.key, e.target.value)}>
      <option value="">{f.all ?? 'Tất cả'}</option>{f.options.map(([k, l]) => <option key={k} value={k}>{l}</option>)}</select>}
    {f.type === 'segmented' && <div className="pills">
      {([['', f.all ?? 'Tất cả'], ...f.options] as Choice[]).map(([k, l]) => <button type="button" key={k} aria-pressed={(value ?? '') === k} onClick={() => set(f.key, k)}>{l}</button>)}</div>}
    {f.type === 'check' && <label className="check"><input type="checkbox" checked={Boolean(value)} onChange={(e) => set(f.key, e.target.checked)} /> {f.label}</label>}
    {f.type === 'daterange' && <>
      <div className="pills">{DATE_PRESETS.map(([k, l]) => <button type="button" key={k} aria-pressed={time?.preset === k}
        onClick={() => set(f.key, time?.preset === k ? null : { ...time, preset: k })}>{l}</button>)}</div>
      {time?.preset === 'custom' && <div className="date-pair">
        <input type="date" aria-label="Từ ngày" value={time.from ?? ''} onChange={(e) => set(f.key, { ...time, from: e.target.value })} />
        <span>–</span>
        <input type="date" aria-label="Đến ngày" value={time.to ?? ''} onChange={(e) => set(f.key, { ...time, to: e.target.value })} />
      </div>}
    </>}
  </div>; });
}

export interface SearchOf<V extends FilterValues> { q: string; onQ: (q: string) => void; placeholder?: string; fields: FilterField<V>[]; values: V; onChange: (values: V) => void }
export function FilterBar<V extends FilterValues>({ q, onQ, placeholder = 'Tìm kiếm…', fields, values, onChange }: SearchOf<V>) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return undefined;
    const close = (e: MouseEvent) => { if (!ref.current?.contains(e.target as Node)) setOpen(false); };
    const esc = (e: KeyboardEvent) => { if (e.key === 'Escape') setOpen(false); };
    document.addEventListener('mousedown', close); window.addEventListener('keydown', esc);
    return () => { document.removeEventListener('mousedown', close); window.removeEventListener('keydown', esc); };
  }, [open]);
  const active = fields.filter((f) => isSet(values[f.key]));
  const clearAll = () => onChange(noFilters(fields, values));
  const slot = useHeadSlot();
  const bar = <div className={'filterbar' + (fields.length ? '' : ' plain')} ref={ref}>
    <div className="searchbox">
      <input type="search" value={q} placeholder={placeholder} aria-label={placeholder} onChange={(e) => onQ(e.target.value)} />
      {fields.length > 0 && <button type="button" className={'filter-btn' + (active.length ? ' on' : '')} aria-expanded={open} aria-haspopup="dialog" onClick={() => setOpen(!open)}>
        <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true"><path d="M2 3h12l-4.6 5.4V13l-2.8 1V8.4z" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinejoin="round" /></svg>
        Bộ lọc{active.length > 0 && <span className="count">{active.length}</span>}
      </button>}
      {open && <Drop className="filter-panel" role="dialog" aria-label="Bộ lọc">
        <FilterFields fields={fields} values={values} onChange={onChange} />
        <div className="filter-foot">
          <button type="button" className="button" disabled={!active.length} onClick={clearAll}>Xóa bộ lọc</button>
          <button type="button" className="button primary" onClick={() => setOpen(false)}>Xong</button>
        </div>
      </Drop>}
    </div>
    {active.length > 0 && <div className="filter-chips">
      {active.map((f) => <span key={f.key} className="filter-chip">{f.type === 'check' ? '' : f.label + ': '}<b>{display(f as Any, values[f.key])}</b>
        <button type="button" aria-label={'Bỏ lọc ' + f.label} onClick={() => onChange(noFilters([f], values))}><Icon name="close" size={16} /></button></span>)}
      {active.length > 1 && <button type="button" className="linkish" onClick={clearAll}>Xóa tất cả</button>}
    </div>}
  </div>;
  return slot ? createPortal(bar, slot) : bar;
}
