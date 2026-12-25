// Reads the first sheet of an .xlsx, a .csv, or cells pasted from Excel into rows of cells. No library: an .xlsx is a zip of XML files.
export type Cell = string | number;
export type Sheet = Cell[][];
export function parseText(text: string): Sheet {
  const src = text.replace(/^﻿/, ''); const head = src.split('\n', 1)[0] ?? ''; const sep = ['\t', ';', ','].reduce((best, s) => head.split(s).length > head.split(best).length ? s : best);
  const rows: string[][] = [[]]; let cell = ''; let quoted = false;
  const end = () => { rows.at(-1)!.push(cell.trim()); cell = ''; };
  for (let i = 0; i < src.length; i++) {
    const c = src[i];
    if (quoted) { if (c === '"') { if (src[i + 1] === '"') { cell += '"'; i++; } else quoted = false; } else cell += c; }
    else if (c === '"' && !cell) quoted = true; else if (c === sep) end(); else if (c === '\n') { end(); rows.push([]); } else if (c !== '\r') cell += c;
  }
  end(); return rows.filter((r) => r.some(Boolean));
}

async function unzip(buffer: ArrayBuffer) {
  const view = new DataView(buffer); let e = buffer.byteLength - 22; while (e >= 0 && view.getUint32(e, true) !== 0x06054b50) e--;
  if (e < 0) throw Error('File không phải .xlsx.');
  const files = new Map<string, { method: number; data: Uint8Array<ArrayBuffer> }>(); let p = view.getUint32(e + 16, true);
  for (let i = view.getUint16(e + 10, true); i > 0; i--) {
    const size = view.getUint32(p + 20, true); const nameLen = view.getUint16(p + 28, true); const local = view.getUint32(p + 42, true); const name = new TextDecoder().decode(new Uint8Array(buffer, p + 46, nameLen));
    files.set(name, { method: view.getUint16(p + 10, true), data: new Uint8Array(buffer, local + 30 + view.getUint16(local + 26, true) + view.getUint16(local + 28, true), size) });
    p += 46 + nameLen + view.getUint16(p + 30, true) + view.getUint16(p + 32, true);
  }
  return async (name: string) => { const f = files.get(name); if (!f) return null; const stream = f.method ? new Blob([f.data]).stream().pipeThrough(new DecompressionStream('deflate-raw')) : new Blob([f.data]).stream(); return new DOMParser().parseFromString(await new Response(stream).text(), 'application/xml'); };
}
const column = (ref: string) => [...ref.replace(/\d/g, '')].reduce((n, c) => n * 26 + c.charCodeAt(0) - 64, 0) - 1;
async function parseXlsx(buffer: ArrayBuffer): Promise<Sheet> {
  const read = await unzip(buffer); const tags = (doc: Document | Element | null, name: string): Element[] => [...(doc?.getElementsByTagNameNS('*', name) ?? [])];
  const sheet = tags(await read('xl/workbook.xml'), 'sheet')[0]; const link = sheet && [...sheet.attributes].find((a) => a.localName === 'id')?.value;
  const target = tags(await read('xl/_rels/workbook.xml.rels'), 'Relationship').find((r) => r.getAttribute('Id') === link)?.getAttribute('Target') ?? 'worksheets/sheet1.xml';
  const shared = tags(await read('xl/sharedStrings.xml'), 'si').map((si) => tags(si, 't').filter((t) => t.parentElement?.localName !== 'rPh').map((t) => t.textContent).join(''));
  const doc = await read(target.startsWith('/') ? target.slice(1) : 'xl/' + target); if (!doc) throw Error('Không đọc được trang tính đầu tiên.');
  return tags(doc, 'row').map((row) => { const out: Cell[] = []; for (const c of tags(row, 'c')) { const type = c.getAttribute('t'); const v = tags(c, 'v')[0]?.textContent ?? ''; const at = c.getAttribute('r'); const i = at ? column(at) : out.length;
    out[i] = type === 's' ? (shared[Number(v)] ?? '').trim() : type === 'inlineStr' ? tags(c, 't').map((t) => t.textContent).join('').trim() : type === 'str' || type === 'b' || type === 'e' || v === '' ? v : Number(v); } return Array.from(out, (x) => x ?? ''); }).filter((r) => r.some((x) => x !== ''));
}
export async function readSheet(file: File): Promise<Sheet> {
  const buffer = await file.arrayBuffer(); const head = new Uint8Array(buffer.slice(0, 4));
  if (head[0] === 0x50 && head[1] === 0x4b) return parseXlsx(buffer);
  if (head[0] === 0xd0 && head[1] === 0xcf) throw Error('File .xls đời cũ: mở bằng Excel rồi lưu thành .xlsx.');
  return parseText(new TextDecoder().decode(buffer));
}
