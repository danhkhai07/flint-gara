import type { App } from '../shared/types.gen';

// 'side' keeps the menu on the left, 'top' puts it in a bar above the page with the filters of a list on the left.
let layout = 'side';
export const topMenu = () => layout === 'top';
export function setLayout(config: App) { layout = config.layout === 'top' ? 'top' : 'side'; document.documentElement.dataset.layout = layout; }
