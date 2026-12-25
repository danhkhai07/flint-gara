// The pictures of a garage: its own icons, a small drawing for each group of parts, and the licence plate.
import type { ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { normalize } from '../../shared/format';
import type { JobStage } from '../../shared/types.gen';

/** 20px stroke icons, in place of those of the kit. */
export const DRAWINGS: Record<string, string> = {
  booking: 'M3 5h14v12H3zM3 9h14M7 3v3.500M13 3v3.500M7.500 13l2 2 3.500-3.500', link: 'M8 12l4-4M9 6.500l1.800-1.800a3.200 3.200 0 014.500 4.500L13.500 11M11 13.500l-1.800 1.800a3.200 3.200 0 01-4.500-4.500L6.500 9', plan: 'M3 5h14v12H3zM3 9h14M7 3v3.500M13 3v3.500M6 12h4M10 14.500h4', home: 'M3 9l7-6 7 6v8h-5v-5H8v5H3z', today: 'M3 5h2.500M3 10h2.500M3 15h2.500M8.500 5H17M8.500 10H17M8.500 15H17', job: 'M7 3h6v3H7zM7 4.500H4.500V17h11V4.500H13M7.500 10h5M7.500 13h3', box: 'M3 6l7-3 7 3v8l-7 3-7-3zM3 6l7 3 7-3M10 9v8',
  cart: 'M3 4h2l2 9h8l2-6H6.200M8 16.500h.01M14 16.500h.01', truck: 'M2 5h10v9H2zM12 8h3l3 3v3h-6M5.500 16a1.500 1.500 0 100-3 1.500 1.500 0 000 3M14.500 16a1.500 1.500 0 100-3 1.500 1.500 0 000 3',
  car: 'M3 11l1.800-4.600A2 2 0 016.700 5h6.600a2 2 0 011.900 1.400L17 11v4.500h-2.500V14h-9v1.500H3zM3 11h14M6 12.500h.01M14 12.500h.01', bike: 'M5 16a2.700 2.700 0 100-5.400A2.700 2.700 0 005 16zM15 16a2.700 2.700 0 100-5.400 2.700 2.700 0 000 5.400zM5 13.300l3-5h5l2 5M8 8.300l2.500 5H15M12.500 5H15l-2 3.300',
  bell: 'M5 14V9a5 5 0 0110 0v5l1.500 1.500h-13zM8.500 17.500h3', users: 'M7.500 9a3 3 0 100-6 3 3 0 000 6zM2 17c0-3 2.500-5 5.500-5s5.500 2 5.500 5M13.500 3.500a3 3 0 010 5M15 12.300c1.900.7 3 2.500 3 4.700', money: 'M3 5h14v10H3zM10 12.300a2.300 2.300 0 100-4.600 2.300 2.300 0 000 4.600M5.500 7.500v0M14.500 12.500v0',
  wrench: 'M16.500 6.500a4 4 0 01-5.300 4.300L6 16a1.700 1.700 0 01-2.400-2.400l5.200-5.200a4 4 0 015-5.200L11.500 5.500l3 3z', chart: 'M3 17h14M5 14V9M10 14V4M15 14v-7', gear: 'M3 6h8M15 6h2M3 14h2M9 14h8M13 8a2 2 0 100-4 2 2 0 000 4M7 16a2 2 0 100-4 2 2 0 000 4', doc: 'M5 3h7l3 3v11H5zM8 9h4M8 12h4',
  menu: 'M3 5.500h14M3 10h14M3 14.500h14', close: 'M5 5l10 10M15 5L5 15', next: 'M8 5l5 5-5 5', back: 'M12 4l-6 6 6 6', down: 'M5 8l5 5 5-5', plus: 'M10 4v12M4 10h12', minus: 'M4 10h12', check: 'M4 10.500l4 4 8-9', search: 'M9 15A6 6 0 109 3a6 6 0 000 12zM13.500 13.500L17 17',
  undo: 'M4 8h8a4.500 4.500 0 010 9H8M4 8l3.500-3.500M4 8l3.500 3.500', print: 'M6 7V3h8v4M6 14H3V7h14v7h-3M6 11.500h8V17H6z', clock: 'M10 17a7 7 0 100-14 7 7 0 000 14zM10 6v4l3 2', shield: 'M10 2.500l6 2.200v5c0 3.800-2.600 6.500-6 7.800-3.400-1.300-6-4-6-7.800v-5zM7.500 10l2 2 3.500-4', phone: 'M4 3.500h3l1.500 4-2 1.300a9 9 0 004.700 4.700l1.300-2 4 1.500v3c0 .8-.6 1.400-1.400 1.300C8.700 16.700 3.300 11.300 2.700 4.900 2.600 4.100 3.200 3.500 4 3.500z',
  person: 'M10 9a3 3 0 100-6 3 3 0 000 6zM4 17c0-3.300 2.700-5.500 6-5.500s6 2.200 6 5.500', pin: 'M10 17.500s5.500-5 5.500-9.200a5.500 5.500 0 00-11 0c0 4.200 5.500 9.200 5.500 9.200zM10 10a1.800 1.800 0 100-3.600 1.800 1.800 0 000 3.600', note: 'M4 16l1-4 8-8 3 3-8 8zM11 6l3 3', lift: 'M3 17h14M6 17V8M14 17V8M4 8h12M7 5.500h6', kit: 'M3 7h14v9H3zM7 7V4h6v3M3 11h14M10 10v2', tag: 'M3 3h7l7 7-7 7-7-7zM6.500 6.500h.01', out: 'M8 4H4v12h4M12 6l4 4-4 4M16 10H8',
};

// A shelf of similar names can be told apart at a glance. `S` is the dark tone, `L` the light one.
const S = 'var(--pt)'; const L = 'var(--pl)';
const PARTS = {
  oil: <><path d="M15 10h9l9 7v21a3 3 0 01-3 3H15a3 3 0 01-3-3V13a3 3 0 013-3z" fill={L} /><path d="M16 5h7v6h-7z" fill={S} /><path d="M25 12l6 5h-6z" fill="#fff" /><path d="M22.500 21c3 3.700 4.500 5.700 4.500 8a4.500 4.500 0 01-9 0c0-2.300 1.500-4.300 4.500-8z" fill={S} /></>,
  filter: <><path d="M12 13h24v22H12z" fill={L} /><path d="M10 9h28v6H10zM10 33h28v6H10z" fill={S} /><path d="M16.500 15v18M21.500 15v18M26.500 15v18M31.500 15v18" stroke={S} strokeWidth="2" /></>,
  brake: <><circle cx="22" cy="24" r="16" fill={L} /><circle cx="22" cy="24" r="6.500" fill="#fff" stroke={S} strokeWidth="3" /><path d="M31 10a17 17 0 010 28l-4-6.500a9.500 9.500 0 000-15z" fill={S} /><path d="M13 17h.01M11 24h.01M13 31h.01M20 12h.01M20 36h.01" stroke={S} strokeWidth="3" strokeLinecap="round" /></>,
  spark: <><path d="M7 16h34v21H7z" fill={L} /><path d="M11 11h7v5h-7zM30 11h7v5h-7z" fill={S} /><path d="M7 16h34v5H7z" fill={S} /><path d="M26 22l-7 8h5l-2 6 7-8h-5z" fill={S} /></>,
  body: <><path d="M6 27l5-11a4 4 0 013.700-2.400h18.600A4 4 0 0137 16l5 11v9H6z" fill={L} /><path d="M12.500 25l3.300-7h16.400l3.300 7z" fill="#fff" /><path d="M6 27h36v6H6zM8 33h6v5H8zM34 33h6v5h-6z" fill={S} /></>,
  shock: <><path d="M21 5h6v9h-6zM22 34h4v9h-4z" fill={S} /><path d="M14 13h20v4H14zM14 33h20v4H14z" fill={S} /><path d="M15 19l18 4M15 24l18 4M15 29l18 4" stroke={S} strokeWidth="3" strokeLinecap="round" /><path d="M20 17h8v16h-8z" fill={L} /></>,
  tyre: <><circle cx="24" cy="24" r="18" fill={S} /><circle cx="24" cy="24" r="11" fill={L} /><circle cx="24" cy="24" r="3" fill={S} /><path d="M24 15v5M24 28v5M15 24h5M28 24h5" stroke={S} strokeWidth="2.500" strokeLinecap="round" /></>,
  chain: <><circle cx="16" cy="24" r="10" fill={L} /><circle cx="35" cy="24" r="6" fill={L} /><path d="M16 12h19a12 12 0 010 24H16a12 12 0 010-24z" fill="none" stroke={S} strokeWidth="3.500" strokeDasharray="4 2.500" /><circle cx="16" cy="24" r="3.500" fill={S} /><circle cx="35" cy="24" r="2.500" fill={S} /></>,
  cold: <><rect x="7" y="7" width="34" height="34" rx="9" fill={L} /><path d="M24 12v24M13.600 18l20.800 12M34.400 18L13.600 30M20 13.500l4 4 4-4M20 34.500l4-4 4 4M14 23.500l1-5.500-5-1.500M33 30l5 1.500M34 23.500l-1-5.500 5-1.500M15 30l-5 1.500" stroke={S} strokeWidth="2.500" strokeLinecap="round" fill="none" /></>,
  tool: <><rect x="6" y="16" width="36" height="22" rx="4" fill={L} /><path d="M17 16v-5h14v5M6 25h36M21 23h6v5h-6z" fill="none" stroke={S} strokeWidth="3" /></>,
};
type Picture = keyof typeof PARTS;
const WORDS: [Picture, string][] = [['oil', 'dau|nhot|hoa chat|nuoc'], ['filter', 'loc'], ['brake', 'phanh|thang'], ['cold', 'dieu hoa|lanh'], ['spark', 'dien|ac quy|bugi|danh lua|den'], ['chain', 'truyen dong|xich|nhong|dong co|day'], ['body', 'than vo|son|dong|kinh|guong|den'], ['tyre', 'lop|vo |banh|mam'], ['shock', 'gam|giam xoc|treo|phuoc|lai']];
const TONE = { '--pt': '#383838', '--pl': '#cfcfcf' };
const kinds = new Map<string, Picture>();
function pictureOf(category: string) {
  let kind = kinds.get(category);
  if (!kind) { kind = WORDS.find(([, w]) => new RegExp(w).test(normalize(category)))?.[0] ?? 'tool'; kinds.set(category, kind); }
  return PARTS[kind];
}
export const PartTile = ({ category, size = 44 }: { category: string | null | undefined; size?: number }) => <span className="tile" style={{ ...TONE, width: size, height: size }} aria-hidden="true"><svg viewBox="0 0 48 48" width={size * .68} height={size * .68}>{pictureOf(category ?? '')}</svg></span>;
export const WorkTile = ({ kit, size = 44 }: { kit?: boolean; size?: number }) => <span className="tile work" style={{ width: size, height: size }} aria-hidden="true"><Icon name={kit ? 'kit' : 'wrench'} size={size * .5} /></span>;

// The licence plate is how everyone in a garage names a car, so it leads every card, row and slip.
export function Plate({ plate, color = 'white', type, big }: { plate: string | null; color?: string | null; type?: string; big?: boolean }) {
  if (!plate) return null; const at = type === 'bike' ? plate.lastIndexOf('-') : -1;
  return <span className={`plate ${color}${big ? ' big' : ''}`}>{big && at > 0 ? <><span>{plate.slice(0, at)}</span><span>{plate.slice(at + 1)}</span></> : plate}</span>;
}
export const Stage = ({ stage, children }: { stage: JobStage; children: ReactNode }) => <span className={'stage ' + stage}>{children}</span>;
