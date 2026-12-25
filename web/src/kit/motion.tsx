// Movement of the interface. Every piece explains something: where a picked item went, which choice is on, what left the screen.
// People who ask their system for less motion keep the colour and fade changes only.
import { useLayoutEffect, useRef, useState, type ReactNode, type RefObject } from 'react';

export const calm = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const OUT = 'cubic-bezier(.16, 1, .3, 1)';
const HELD = 'data-held'; const GHOST = 'data-ghost'; // copies that only play a last movement; they take no clicks and are gone after it

type Typed = HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement;
function ghostOf(el: HTMLElement, parent: Element) {
  const copy = el.cloneNode(true) as HTMLElement; const inputs = copy.querySelectorAll<Typed>('input, select, textarea');
  el.querySelectorAll<Typed>('input, select, textarea').forEach((x, i) => { const to = inputs[i]; if (to && x.type !== 'file') to.value = x.value; });
  [copy, ...copy.querySelectorAll('[id], [name]')].forEach((x) => { x.removeAttribute('id'); x.removeAttribute('name'); });
  copy.setAttribute(GHOST, ''); copy.setAttribute('aria-hidden', 'true'); copy.inert = true; parent.append(copy);
  const from = el.querySelector('.modal-body'); const to = copy.querySelector('.modal-body'); if (from && to) to.scrollTop = from.scrollTop;
  return copy;
}

// A page replaces the one before it in a single step. While its first rows are on their way the old page stays in view, for a quarter of a second at most.
const WAITS = '[data-wait]'; const opened = new Set<string>(); let leaving: HTMLElement | null = null;
export function Page({ path, children }: { path: string; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null); const [seen] = useState(() => opened.has(path));
  useLayoutEffect(() => {
    const el = ref.current!; const old = leaving; let timer: number | undefined; let watch: MutationObserver | undefined; opened.add(path); leaving = null;
    const show = () => { clearTimeout(timer); watch?.disconnect(); old?.remove(); el.hidden = false; };
    if (old && el.querySelector(WAITS)) {
      old.inert = true; old.setAttribute('aria-hidden', 'true'); old.setAttribute(HELD, ''); el.before(old); el.hidden = true;
      watch = new MutationObserver(() => { if (!el.querySelector(WAITS)) show(); }); watch.observe(el, { childList: true, subtree: true }); timer = window.setTimeout(show, 250);
    }
    return () => { const shown = el.hidden ? old : el; show(); leaving = shown; queueMicrotask(() => { if (leaving === shown) leaving = null; }); };
  }, []);
  return <div className="page" ref={ref} data-seen={seen || undefined}>{children}</div>;
}

// Menus, dialogs and messages fade out instead of vanishing. The real element is gone at once, so nothing has to wait.
export function useExit(ref: RefObject<HTMLElement | null>, ms = 150) {
  useLayoutEffect(() => { const el = ref.current; return () => {
    if (!el?.isConnected || !el.parentElement || document.hidden) return;
    const copy = ghostOf(el, el.parentElement); setTimeout(() => copy.remove(), ms);
  }; }, []);
}

// The mark behind the chosen button of a group slides to the next choice. Put it inside the group, which needs position: relative.
// With glass it stretches and blurs on the way, like the tab bar of a phone.
export function Thumb({ of = '[aria-pressed="true"], [aria-selected="true"]', glass = false }: { of?: string; glass?: boolean }) {
  const ref = useRef<HTMLSpanElement>(null); const last = useRef<HTMLElement | null>(null);
  const move = useRef(() => {});
  move.current = () => {
    const mark = ref.current; if (!mark) return; const on = mark.parentElement?.querySelector<HTMLElement>(of);
    if (!on) { mark.style.opacity = '0'; return; } if (!on.offsetWidth) return; // not on screen yet
    const place = [on.offsetLeft, on.offsetTop, on.offsetWidth, on.offsetHeight].join(); if (last.current === on && mark.dataset.place === place && mark.style.opacity === '1') return; mark.dataset.place = place;
    const first = !mark.style.width || last.current === on; last.current = on; /* it slides to another choice, and only follows when the same one changes size */ if (first) mark.style.transition = 'none';
    Object.assign(mark.style, { opacity: '1', width: on.offsetWidth + 'px', height: on.offsetHeight + 'px', transform: `translate(${on.offsetLeft}px, ${on.offsetTop}px)` });
    if (first) { mark.getBoundingClientRect(); mark.style.transition = ''; }
    else if (glass && !calm()) mark.animate([{ scale: '1', filter: 'blur(0)' }, { scale: '1.22 1.1', filter: 'blur(3px)', offset: .35 }, { scale: '.97 .98', filter: 'blur(0)', offset: .75 }, { scale: '1', filter: 'blur(0)' }], { duration: 480, easing: 'ease-out' });
  };
  useLayoutEffect(() => move.current());
  useLayoutEffect(() => { // fonts and window size change the widths
    const watch = new ResizeObserver(() => move.current()); const group = ref.current!.parentElement!; watch.observe(group); [...group.children].forEach((x) => x !== ref.current && watch.observe(x)); return () => watch.disconnect();
  }, []);
  return <span className="thumb" ref={ref} aria-hidden="true" />;
}

function Digit({ char, move }: { char: string; move: string }) { const [cls] = useState(move); return <span className={'digit ' + cls}>{char}</span>; }
// An amount whose changed digits roll in, upwards when it grows. The text is the final one from the first frame.
export function Rolling({ value, format }: { value: number; format: (n: number) => string }) {
  const before = useRef(value); const move = value > before.current ? 'up' : value < before.current ? 'down' : '';
  useLayoutEffect(() => { before.current = value; });
  const text = format(value);
  return [...text].map((c, i) => <Digit key={text.length - i + c} char={c} move={move} />);
}

// Rows with data-key slide when others come or go. New rows unfold, removed ones fade where they were.
export function useRows<E extends HTMLElement>() {
  const ref = useRef<E>(null); const seen = useRef<Map<string, { el: HTMLElement; top: number; height: number }> | null>(null);
  useLayoutEffect(() => {
    const box = ref.current; if (!box) { seen.current = null; return; }
    const now = new Map(([...box.children] as HTMLElement[]).filter((el) => el.dataset.key && !el.hasAttribute(GHOST)).map((el) => [el.dataset.key!, { el, top: el.offsetTop, height: el.offsetHeight }]));
    const old = seen.current; seen.current = now; if (!old || calm()) return;
    for (const [key, { el, top }] of now) {
      const was = old.get(key);
      if (!was) el.animate([{ opacity: 0, transform: 'translateY(-10px)' }, { opacity: 1, transform: 'none' }], { duration: 260, easing: OUT });
      else if (was.top !== top) el.animate([{ transform: `translateY(${was.top - top}px)` }, { transform: 'none' }], { duration: 280, easing: OUT });
    }
    for (const [key, { el, top, height }] of old) if (!now.has(key)) {
      const copy = ghostOf(el, box); Object.assign(copy.style, { position: 'absolute', insetInline: '0', top: top + 'px', height: height + 'px', margin: '0' });
      delete copy.dataset.key; setTimeout(() => copy.remove(), 180);
    }
  });
  return ref;
}

// Cards with data-card travel to their new place when something moves on, also into another column.
export function useCards<E extends HTMLElement>(deps: readonly unknown[]) {
  const ref = useRef<E>(null); const seen = useRef<Map<string, { el: HTMLElement; x: number; y: number }> | null>(null);
  useLayoutEffect(() => {
    const box = ref.current; if (!box) return; const now = new Map([...box.querySelectorAll<HTMLElement>('[data-card]')].map((el) => [el.dataset.card!, { el, x: el.offsetLeft, y: el.offsetTop }]));
    const old = seen.current; seen.current = now; if (!old || calm()) return;
    for (const [key, { el, x, y }] of now) {
      const was = old.get(key); if (!was) { el.animate([{ opacity: 0, transform: 'scale(.96)' }, { opacity: 1, transform: 'none' }], { duration: 260, easing: OUT }); continue; }
      if (was.x === x && was.y === y) continue; const far = was.x !== x; if (far) el.style.zIndex = '2';
      el.animate([{ transform: `translate(${was.x - x}px, ${was.y - y}px)` }, { transform: 'none' }], { duration: far ? 460 : 300, easing: OUT }).onfinish = () => { el.style.zIndex = ''; };
    }
  }, deps);
  return ref;
}

// The picture of a picked item flies from its card to its row in the bill.
let flying = 0;
export function fly(from: DOMRect | undefined, to: Element | null | undefined, src: string | undefined) {
  if (!to || !src || !from?.width || calm() || flying > 5) return;
  const end = to.getBoundingClientRect(); if (!end.width) return;
  const img = Object.assign(new Image(), { src, alt: '' }); img.className = 'flying'; img.setAttribute('aria-hidden', 'true');
  Object.assign(img.style, { left: from.left + 'px', top: from.top + 'px', width: from.width + 'px', height: from.height + 'px' }); document.body.append(img); flying += 1;
  const size = Math.max(end.height, 34) / from.height; const x = end.left + end.width / 2 - from.left - from.width / 2; const y = end.top + end.height / 2 - from.top - from.height / 2;
  const run = img.animate([{ transform: 'none', opacity: .95 }, { transform: `translate(${x * .55}px, ${y * .8}px) scale(${(1 + size) / 2.2})`, opacity: .95, offset: .55 }, { transform: `translate(${x}px, ${y}px) scale(${size})`, opacity: .2 }], { duration: 420, easing: 'cubic-bezier(.3, .7, .2, 1)' });
  run.onfinish = run.oncancel = () => { img.remove(); flying -= 1; };
}
