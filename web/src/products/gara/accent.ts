// Text on the accent colour is black or white, whichever reads better on the colour the garage chose.
export function setAccent(hex: string) {
  const light = (at: number) => { const v = parseInt(hex.slice(at, at + 2), 16) / 255; return v <= .04045 ? v / 12.92 : ((v + .055) / 1.055) ** 2.4; };
  const root = document.documentElement.style; root.setProperty('--accent', hex); root.setProperty('--on-accent', .2126 * light(1) + .7152 * light(3) + .0722 * light(5) > .18 ? '#1f1f1f' : '#ffffff');
}
