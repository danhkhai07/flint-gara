import { Icon } from '../../kit/icons';
import { useState } from 'react';
import { message, uid, useApi } from '../../shared/api';
import { fmtDateTime } from '../../shared/format';
import { asset } from '../../shared/site';
import { Field, MoneyInput, PageHead } from '../../kit/ui';
import type { PageProps } from '../../kit/ui';
import type { App, Group } from '../../shared/types.gen';
import { backupFile, backupSize, backups, backUpNow, resetDemo } from '../../domains/access/api';
import type { ReactNode } from 'react';
import { BANKS } from '../../domains/sales/transfer';
import { logoFile } from '../../domains/access/logo';
import { Section, Words, type Change, type SectionBase } from '../../domains/access/Section';

export { logoFile };
export function Backups({ toast }: Pick<PageProps, 'toast'>) {
  const { data, error, reload } = useApi(backups); const [busy, setBusy] = useState(false);
  async function now() { setBusy(true); try { await backUpNow(); reload(); toast('Đã sao lưu.'); } catch (e) { toast(message(e), 'error'); } finally { setBusy(false); } }
  return <section className="setting"><h2>Sao lưu</h2><p className="muted">Máy chủ tự sao lưu mỗi ngày và kiểm tra bản sao đọc được. Nên tải một bản về máy khác mỗi tuần.</p>{error && <p className="form-error">{error}</p>}
    <ul className="rows">{data?.slice(0, 7).map((b) => <li key={b.name}><div className="row"><div>{fmtDateTime(b.at)}<small>{backupSize(b.size)}</small></div><a href={asset(backupFile(b.name))} download>Tải về</a></div></li>)}</ul>
    <div className="page-actions"><button className="button" disabled={busy} onClick={now}>{busy ? 'Đang sao lưu…' : 'Sao lưu ngay'}</button></div></section>;
}

export function SampleData({ config, toast, reloadConfig }: PageProps & { reloadConfig: () => Promise<void> }) {
  const [busy, setBusy] = useState(false);
  async function reset() {
    if (!window.confirm('Xóa toàn bộ dữ liệu hiện tại và nạp lại dữ liệu mẫu?')) return;
    setBusy(true); try { await resetDemo(); await reloadConfig(); toast('Đã nạp lại dữ liệu mẫu.'); } catch (e) { toast(message(e), 'error'); } finally { setBusy(false); }
  }
  return <section className="setting"><h2>Dữ liệu mẫu</h2><p className="muted">{config.demo.local && 'Dữ liệu demo được lưu riêng trên trình duyệt của bạn. '}Nạp lại để trả mọi thứ về ban đầu.</p><div className="page-actions"><button className="button danger" disabled={busy} onClick={reset}>{busy ? 'Đang nạp…' : 'Nạp lại dữ liệu mẫu'}</button></div></section>;
}

/** `more` adds the sections of one product, after those of the shop. */
export default function Settings({ config, toast, reloadConfig, more }: PageProps & { reloadConfig: () => Promise<void>; more?: (common: SectionBase) => ReactNode }) {
  const common = { config: { ...config, salespeople: config.staff }, toast, onSaved: reloadConfig };
  const yes = (label: string, form: App, set: Change, k: 'showProfit' | 'allowNegativeStock') => <label className="check wide"><input type="checkbox" checked={form[k]} onChange={(e) => set(k, e.target.checked)} />{label}</label>;
  const groups = (f: App, set: Change) => <div className="field wide"><span>Nhóm khách và chiết khấu (%)</span><div className="group-list">{f.customerGroups.map((g, i) => { const change = (v: Partial<Group>) => set('customerGroups', f.customerGroups.map((x, j) => j === i ? { ...x, ...v } : x)); return <div key={g.id}><input value={g.label} aria-label="Tên nhóm" maxLength={60} onChange={(e) => change({ label: e.target.value })} /><input type="number" min="0" max="100" step="0.5" aria-label={'Chiết khấu ' + g.label} value={g.discount} onChange={(e) => change({ discount: Number(e.target.value) })} /><button type="button" className="icon-btn" aria-label={'Bỏ nhóm ' + g.label} onClick={() => set('customerGroups', f.customerGroups.filter((_, j) => j !== i))}><Icon name="close" size={16} /></button></div>; })}
    <button type="button" className="linkish" onClick={() => set('customerGroups', [...f.customerGroups, { id: uid().slice(0, 8), label: '', discount: 0 }])}>Thêm nhóm</button></div></div>;
  const taxes = (f: App, set: Change) => <><Field label="Thuế suất VAT (%)"><input defaultValue={f.taxRates.join(', ')} onBlur={(e) => { const v = e.target.value.split(/[,;\s]+/).filter(Boolean).map(Number); if (v.join() !== f.taxRates.join()) set('taxRates', v); }} /></Field>
    <Field label="Thuế suất mặc định"><select value={f.defaultTaxRate} onChange={(e) => set('defaultTaxRate', Number(e.target.value))}>{f.taxRates.map((r) => <option key={r} value={r}>{r}%</option>)}</select></Field></>;
  const validity = (f: App, set: Change) => <Field label="Báo giá có hiệu lực (ngày)"><input type="number" min="1" max="365" value={f.quoteValidDays} onChange={(e) => set('quoteValidDays', Number(e.target.value))} /></Field>;
  const terms = (f: App, set: Change) => <Field label="Điều khoản in trên báo giá" wide><textarea rows={2} maxLength={1000} value={f.quoteTerms} onChange={(e) => set('quoteTerms', e.target.value)} /></Field>;
  return <><PageHead title="Cấu hình" /><div className="settings">
    <Section title="Cửa hàng" keys={['brand', 'layout', 'company']} {...common}>{(f, set, sub) => <>
      <div className="wide logo-field">{f.brand.logo && <img src={asset(f.brand.logo)} alt="Logo" />}<label className="button">{f.brand.logo ? 'Đổi logo' : 'Chọn logo'}<input type="file" className="sr-only" accept="image/png,image/jpeg,image/webp,image/svg+xml" onChange={async (e) => { const file = e.target.files?.[0]; if (!file) return; try { sub('brand', { logo: await logoFile(file) }); } catch { toast('Không đọc được ảnh này.', 'error'); } }} /></label></div>
      <Field label="Tên hiện trên phần mềm"><input value={f.brand.name} maxLength={60} onChange={(e) => sub('brand', { name: e.target.value })} /></Field><Field label="Màu chính"><input type="color" value={f.brand.accent} onChange={(e) => sub('brand', { accent: e.target.value })} /></Field>
      <Field label="Vị trí menu" wide><select value={f.layout} onChange={(e) => set('layout', e.target.value)}><option value="side">Menu bên trái</option><option value="top">Menu ngang phía trên</option></select></Field>
      <Field label="Tên in trên phiếu" wide><input value={f.company.name} maxLength={160} onChange={(e) => sub('company', { name: e.target.value })} /></Field><Field label="Địa chỉ" wide><input value={f.company.address} maxLength={300} onChange={(e) => sub('company', { address: e.target.value })} /></Field>
      <Field label="Điện thoại"><input value={f.company.phone} maxLength={60} onChange={(e) => sub('company', { phone: e.target.value })} /></Field><Field label="Mã số thuế"><input value={f.company.taxCode} maxLength={40} onChange={(e) => sub('company', { taxCode: e.target.value })} /></Field></>}</Section>
    {more?.(common)}
    {config.salesPages && <><Section title="Thu tiền" keys={['transfer', 'paymentMethods', 'shifts', 'creditLimit', 'company']} {...common}>{(f, set, sub) => <>
      <Field label="Ngân hàng nhận chuyển khoản" hint="Để hiện mã QR ở quầy"><select value={f.transfer.bin} onChange={(e) => sub('transfer', { bin: e.target.value })}><option value="">Không dùng mã QR</option>{BANKS.map(([b, n]) => <option key={b} value={b}>{n}</option>)}</select></Field>
      <Field label="Số tài khoản"><input value={f.transfer.account} maxLength={19} inputMode="numeric" onChange={(e) => sub('transfer', { account: e.target.value.replace(/[^A-Za-z0-9]/g, '') })} /></Field>
      <Field label="Tên chủ tài khoản"><input value={f.transfer.name} maxLength={50} onChange={(e) => sub('transfer', { name: e.target.value })} /></Field><Field label="Tài khoản in trên phiếu"><input value={f.company.bank} maxLength={200} onChange={(e) => sub('company', { bank: e.target.value })} /></Field>
      <Words label="Hình thức thanh toán" hint="Hình thức đầu tiên là tiền mặt" value={f.paymentMethods} onChange={(v) => set('paymentMethods', v)} />
      <Field label="Ca thu ngân"><select value={f.shifts} onChange={(e) => set('shifts', e.target.value)}><option value="off">Không dùng</option><option value="optional">Tùy thu ngân</option><option value="required">Phải mở ca mới thu tiền</option></select></Field>
      <Field label="Khi khách vượt hạn mức nợ"><select value={f.creditLimit} onChange={(e) => set('creditLimit', e.target.value)}><option value="warn">Cảnh báo</option><option value="block">Không cho xuất kho</option><option value="off">Bỏ qua</option></select></Field></>}</Section>
    <Section title="Bán hàng" keys={['customerGroups', 'taxRates', 'defaultTaxRate', 'priceRounding', 'quoteValidDays', 'quoteTerms', 'channels', 'carriers', 'returnReasons', 'salespeople', 'units', 'showProfit', 'allowNegativeStock']} {...common}>{(f, set) => <>
      {groups(f, set)}{taxes(f, set)}
      <Field label="Làm tròn giá theo bảng giá"><MoneyInput value={f.priceRounding} onChange={(v) => set('priceRounding', v || 1)} /></Field>{validity(f, set)}{terms(f, set)}
      <Words label="Kênh bán" value={f.channels} onChange={(v) => set('channels', v)} /><Words label="Đơn vị giao" value={f.carriers} onChange={(v) => set('carriers', v)} /><Words label="Lý do trả hàng" value={f.returnReasons} onChange={(v) => set('returnReasons', v)} />
      <Words label="Nhân viên bán không có tài khoản" value={f.salespeople} onChange={(v) => set('salespeople', v)} /><Words label="Đơn vị tính" value={f.units} onChange={(v) => set('units', v)} />
      {yes('Hiện lãi gộp cho người được xem giá vốn', f, set, 'showProfit')}{yes('Cho bán khi tồn kho không đủ', f, set, 'allowNegativeStock')}</>}</Section></>}
    {!config.salesPages && <Section title={config.labels.quote} keys={['customerGroups', 'taxRates', 'defaultTaxRate', 'quoteValidDays', 'quoteTerms', 'company', 'units']} {...common}>{(f, set, sub) => <>
      {groups(f, set)}{taxes(f, set)}{validity(f, set)}<Field label="Tài khoản in trên báo giá"><input value={f.company.bank} maxLength={200} onChange={(e) => sub('company', { bank: e.target.value })} /></Field>{terms(f, set)}<Words label="Đơn vị tính" value={f.units} onChange={(v) => set('units', v)} /></>}</Section>}
    {config.backups && config.user?.role === 'owner' && <Backups toast={toast} />}
    {config.demo.enabled && <SampleData config={config} toast={toast} reloadConfig={reloadConfig} />}
  </div></>;
}
