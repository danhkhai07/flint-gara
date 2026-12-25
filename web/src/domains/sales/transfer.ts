// Bank transfer QR (VietQR, NAPAS IBFT to an account). Every Vietnamese banking app reads it with amount and content filled in.
import qrcode from 'qrcode-generator';
import { asciiText } from '../../shared/text';

export const BANKS: [bin: string, name: string][] = [['970436', 'Vietcombank'], ['970415', 'VietinBank'], ['970418', 'BIDV'], ['970405', 'Agribank'], ['970407', 'Techcombank'], ['970422', 'MB Bank'], ['970416', 'ACB'], ['970432', 'VPBank'], ['970423', 'TPBank'], ['970403', 'Sacombank'], ['970437', 'HDBank'], ['970441', 'VIB'], ['970443', 'SHB'], ['970448', 'OCB'],
  ['970426', 'MSB'], ['970431', 'Eximbank'], ['970440', 'SeABank'], ['970449', 'LPBank'], ['970429', 'SCB'], ['970409', 'Bac A Bank'], ['970412', 'PVcomBank'], ['970414', 'MBV'], ['970419', 'NCB'], ['970424', 'Shinhan Bank'], ['970425', 'ABBank'], ['970427', 'VietABank'], ['970428', 'Nam A Bank'], ['970430', 'PGBank'], ['970433', 'VietBank'],
  ['970438', 'BaoViet Bank'], ['970446', 'Co-opBank'], ['970452', 'KienlongBank'], ['970454', 'BVBank'], ['970434', 'Indovina Bank'], ['970457', 'Woori Bank'], ['546034', 'CAKE'], ['546035', 'Ubank'], ['963388', 'Timo'], ['422589', 'CIMB']];
const field = (id: string, value: string) => id + String(value.length).padStart(2, '0') + value;
export function crc16(text: string) { let c = 0xffff; for (const ch of text) { c ^= ch.charCodeAt(0) << 8; for (let i = 0; i < 8; i++) c = (c & 0x8000 ? (c << 1) ^ 0x1021 : c << 1) & 0xffff; } return c.toString(16).toUpperCase().padStart(4, '0'); }
export function transferPayload({ bin, account, amount = 0, content = '' }: { bin: string; account: string; amount?: number; content?: string }) {
  const text = asciiText(content).slice(0, 25);
  const body = field('00', '01') + field('01', amount ? '12' : '11') + field('38', field('00', 'A000000727') + field('01', field('00', bin) + field('01', account)) + field('02', 'QRIBFTTA'))
    + field('53', '704') + (amount ? field('54', String(amount)) : '') + field('58', 'VN') + (text ? field('62', field('08', text)) : '') + '6304';
  return body + crc16(body);
}
// One SVG path, so it stays sharp on screen and on paper.
export function qrPath(text: string) {
  const qr = qrcode(0, 'M'); qr.addData(text); qr.make(); const n = qr.getModuleCount(); let d = '';
  for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) if (qr.isDark(y, x)) d += `M${x} ${y}h1v1h-1z`;
  return { size: n, d };
}
