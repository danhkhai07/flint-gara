import type { App, BookingStatus, DayLoad, JobStage } from '../../shared/types.gen';

// Where a job stands. The name is also its colour in lists.
export const STAGES: Record<JobStage, string> = { received: 'Tiếp nhận', quote: 'Chờ khách duyệt', parts: 'Chờ phụ tùng', working: 'Đang sửa', ready: 'Chờ giao xe', delivered: 'Đã giao', cancelled: 'Đã hủy' };
export const OPEN_STAGES: JobStage[] = ['received', 'quote', 'parts', 'working', 'ready'];

export const BOOKINGS: Record<BookingStatus, string> = { waiting: 'Chờ xác nhận', confirmed: 'Đã xác nhận', arrived: 'Xe đã tới', missed: 'Khách không tới', cancelled: 'Đã hủy' };
export const LOADS: Record<DayLoad, string> = { quiet: 'vắng', normal: 'vừa', busy: 'đông', full: 'kín' };
const LONG = ['Chủ nhật', 'Thứ Hai', 'Thứ Ba', 'Thứ Tư', 'Thứ Năm', 'Thứ Sáu', 'Thứ Bảy'];
/** "Thứ Bảy 26/12" */
export const dayName = (day: string) => `${LONG[new Date(day + 'T00:00:00Z').getUTCDay()]} ${Number(day.slice(8))}/${Number(day.slice(5, 7))}`;

/** What a line comes to; the server counts the same way. The form still holds typed text. */
export const lineAmount = (l: { warranty?: boolean; qty: number | string; unit_price: number; discount_pct?: number | string }) => l.warranty ? 0 : Math.round((Number(l.qty) || 0) * (l.unit_price || 0) * (1 - (Number(l.discount_pct) || 0) / 100));
export const plateKey = (v: string) => v.toUpperCase().replaceAll('Đ', 'D').replace(/[^A-Z0-9]/g, '');
export const digits = (v: string) => v.replace(/\D/g, '');
export const fmtKm = (n: number) => n ? n.toLocaleString('vi-VN') + ' km' : '';
export const time = (iso: string) => new Date(iso).toLocaleTimeString('vi-VN', { hour: '2-digit', minute: '2-digit' });
/** "14:30", "mai 09:00", "26/12 09:00" */
export function soon(iso: string) {
  if (!iso) return ''; const d = new Date(iso); const day = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime(); const n = Math.round((day(d) - day(new Date())) / 864e5);
  return n === 0 ? time(iso) : `${n === 1 ? 'mai' : n === -1 ? 'hôm qua' : d.toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit' })} ${time(iso)}`;
}
export const dueText = (n: number | null) => n === null ? '' : n < 0 ? `quá ${-n} ngày` : n === 0 ? 'hôm nay' : `còn ${n} ngày`;
export const warrantyText = (l: { warranty_months: number; warranty_km: number }) => [l.warranty_months > 0 && `${l.warranty_months} tháng`, l.warranty_km > 0 && fmtKm(l.warranty_km)].filter(Boolean).join(' hoặc ');
/** The names of a list, and one that is no longer in it. */
export const withOwn = (list: string[], own: string) => [...new Set([...list, own].filter(Boolean))];
export const makesOf = (config: App, type: string) => config.makes.filter((m) => m.type === type);
/** The type a new vehicle starts with. */
export const firstType = (config: App) => config.vehicleTypes[0]?.id ?? '';
