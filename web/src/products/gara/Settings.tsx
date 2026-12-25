import { Section, Words, type Change } from '../../domains/access/Section';
import { BANKS } from '../../domains/sales/transfer';
import { Field, PageHead } from '../../kit/ui';
import { asset } from '../../shared/site';
import type { App } from '../../shared/types.gen';
import type { RouteProps } from '../common/sections';
import { Backups, logoFile, SampleData } from '../common/Settings';

export default function Settings({ config, toast, reloadConfig }: RouteProps) {
  const common = { config: { ...config, technicians: config.staff }, toast, onSaved: reloadConfig };
  const count = (label: string, form: App, set: Change, key: 'commission' | 'remindDays' | 'openFrom' | 'openTo', min: number, max: number, step?: number) => <Field label={label}><input type="number" min={min} max={max} step={step} value={form[key]} onChange={(e) => set(key, Number(e.target.value))} /></Field>;
  return <><PageHead title="Cấu hình" /><div className="settings">
    <Section title="Gara" keys={['brand', 'company']} {...common}>{(f, _, sub) => <>
      <div className="wide logo-field">{f.brand.logo && <img src={asset(f.brand.logo)} alt="Logo" />}<label className="button">{f.brand.logo ? 'Đổi logo' : 'Chọn logo'}<input type="file" className="sr-only" accept="image/png,image/jpeg,image/webp,image/svg+xml" onChange={async (e) => { const file = e.target.files?.[0]; if (!file) return; try { sub('brand', { logo: await logoFile(file) }); } catch { toast('Không đọc được ảnh này.', 'error'); } }} /></label></div>
      <Field label="Tên hiện trên phần mềm"><input value={f.brand.name} maxLength={60} onChange={(e) => sub('brand', { name: e.target.value })} /></Field><Field label="Màu chính"><input type="color" value={f.brand.accent} onChange={(e) => sub('brand', { accent: e.target.value })} /></Field>
      <Field label="Tên in trên phiếu" wide><input value={f.company.name} maxLength={160} onChange={(e) => sub('company', { name: e.target.value })} /></Field><Field label="Địa chỉ" wide><input value={f.company.address} maxLength={300} onChange={(e) => sub('company', { address: e.target.value })} /></Field>
      <Field label="Điện thoại"><input value={f.company.phone} maxLength={60} onChange={(e) => sub('company', { phone: e.target.value })} /></Field><Field label="Mã số thuế"><input value={f.company.taxCode} maxLength={40} onChange={(e) => sub('company', { taxCode: e.target.value })} /></Field></>}</Section>
    <Section title="Thu tiền" keys={['transfer', 'paymentMethods', 'taxRates', 'defaultTaxRate', 'company']} {...common}>{(f, set, sub) => <>
      <Field label="Ngân hàng nhận chuyển khoản" hint="Để hiện mã QR khi thu tiền"><select value={f.transfer.bin} onChange={(e) => sub('transfer', { bin: e.target.value })}><option value="">Không dùng mã QR</option>{BANKS.map(([b, n]) => <option key={b} value={b}>{n}</option>)}</select></Field>
      <Field label="Số tài khoản"><input value={f.transfer.account} maxLength={19} inputMode="numeric" onChange={(e) => sub('transfer', { account: e.target.value.replace(/[^A-Za-z0-9]/g, '') })} /></Field>
      <Field label="Tên chủ tài khoản"><input value={f.transfer.name} maxLength={50} onChange={(e) => sub('transfer', { name: e.target.value })} /></Field><Field label="Tài khoản in trên phiếu"><input value={f.company.bank} maxLength={200} onChange={(e) => sub('company', { bank: e.target.value })} /></Field>
      <Words label="Hình thức thanh toán" hint="Hình thức đầu tiên là tiền mặt" value={f.paymentMethods} onChange={(v) => set('paymentMethods', v)} />
      <Field label="Thuế suất VAT (%)"><input defaultValue={f.taxRates.join(', ')} onBlur={(e) => { const v = e.target.value.split(/[,;\s]+/).filter(Boolean).map(Number); if (v.join() !== f.taxRates.join()) set('taxRates', v); }} /></Field>
      <Field label="Thuế suất mặc định"><select value={f.defaultTaxRate} onChange={(e) => set('defaultTaxRate', Number(e.target.value))}>{f.taxRates.map((r) => <option key={r} value={r}>{r}%</option>)}</select></Field></>}</Section>
    <Section title="Xưởng" keys={['bays', 'technicians', 'commission', 'remindDays', 'openFrom', 'openTo', 'units', 'quoteTerms', 'deliverTerms', 'allowNegativeStock']} {...common}>{(f, set) => <>
      <Words label="Khoang sửa chữa" value={f.bays} onChange={(v) => set('bays', v)} /><Words label="Thợ không có tài khoản" hint="Tài khoản có vai trò Thợ tự vào danh sách" value={f.technicians} onChange={(v) => set('technicians', v)} />
      {count('Hoa hồng thợ (% tiền công)', f, set, 'commission', 0, 100, .5)}{count('Nhắc bảo dưỡng trước (ngày)', f, set, 'remindDays', 0, 90)}
      {count('Giờ mở cửa', f, set, 'openFrom', 0, 23)}{count('Giờ đóng cửa', f, set, 'openTo', Number(f.openFrom) + 1, 24)}
      <Field label="Ghi chú in trên báo giá" wide><textarea rows={2} maxLength={1000} value={f.quoteTerms} onChange={(e) => set('quoteTerms', e.target.value)} /></Field><Field label="Ghi chú in khi giao xe" wide><textarea rows={2} maxLength={1000} value={f.deliverTerms} onChange={(e) => set('deliverTerms', e.target.value)} /></Field>
      <Words label="Đơn vị tính" value={f.units} onChange={(v) => set('units', v)} /><label className="check wide"><input type="checkbox" checked={f.allowNegativeStock} onChange={(e) => set('allowNegativeStock', e.target.checked)} />Cho xuất khi tồn kho không đủ</label></>}</Section>
    <Section title="Khách tự đặt lịch" keys={['booking']} {...common}>{(f, _, sub) => { const b = f.booking; const number = (label: string, key: 'days' | 'notice' | 'atOnce', min: number, max: number, hint?: string) => <Field label={label} hint={hint}><input type="number" min={min} max={max} value={b[key]} onChange={(e) => sub('booking', { [key]: Number(e.target.value) })} /></Field>; return <>
      <label className="check wide"><input type="checkbox" checked={b.on} onChange={(e) => sub('booking', { on: e.target.checked })} />Cho khách đặt lịch qua link</label>
      {number('Đặt trước tối đa (ngày)', 'days', 1, 60)}{number('Đặt trước ít nhất (giờ)', 'notice', 0, 72)}{number('Số xe nhận cùng lúc', 'atOnce', 0, 50, `Để 0 thì lấy theo số khoang, đang là ${f.bays.length || 3}`)}
      <div className="field wide"><span>Ngày nghỉ trong tuần</span><div className="pills" role="group" aria-label="Ngày nghỉ trong tuần">{([[1, 'T2'], [2, 'T3'], [3, 'T4'], [4, 'T5'], [5, 'T6'], [6, 'T7'], [0, 'CN']] as const).map(([d, l]) => <button key={d} type="button" aria-pressed={b.closed.includes(d)} onClick={() => sub('booking', { closed: b.closed.includes(d) ? b.closed.filter((x) => x !== d) : [...b.closed, d] })}>{l}</button>)}</div></div>
      <Field label="Lời nhắn trên trang đặt lịch" wide><textarea rows={2} maxLength={300} value={b.note} onChange={(e) => sub('booking', { note: e.target.value })} /></Field></>; }}</Section>
    {config.backups && config.user?.role === 'owner' && <Backups toast={toast} />}
    {config.demo.enabled && <SampleData config={config} toast={toast} reloadConfig={reloadConfig} />}
  </div></>;
}
