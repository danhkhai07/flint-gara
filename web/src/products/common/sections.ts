import type { MenuLink, PageProps } from '../../kit/ui';

// The menu has one entry per section; the pages of a section are reached from its heading.
// Links carry the permission they need, sections without any open page disappear.
export interface MenuSection { label: string; icon: string; links: MenuLink[] }
export type RouteProps = PageProps & { reloadConfig: () => Promise<void> };
