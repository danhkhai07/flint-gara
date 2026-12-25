import { Fragment, useEffect, useState, type ComponentType } from 'react';
import '@fontsource/be-vietnam-pro/400.css';
import '@fontsource/be-vietnam-pro/500.css';
import '@fontsource/be-vietnam-pro/600.css';
import '@fontsource/be-vietnam-pro/700.css';
import '@fontsource/barlow-condensed/600.css';
import '@fontsource/barlow-condensed/700.css';
import './css/base.css';
import './css/garage.css';
import './css/motion.css';
import './css/print.css';
import { Gatekeeper, Login, PasswordForm, Setup } from '../../domains/access/Access';
import { appConfig, logout } from '../../domains/access/api';
import Audit from '../../domains/access/Audit';
import Users from '../../domains/access/Users';
import Customers from '../../domains/garage/Customers';
import { DRAWINGS } from '../../domains/garage/drawings';
import Finder from '../../domains/garage/Finder';
import JobForm from '../../domains/garage/JobForm';
import Jobs from '../../domains/garage/Jobs';
import Needs from '../../domains/garage/Needs';
import Overview from '../../domains/garage/Overview';
import Parts from '../../domains/garage/Parts';
import Plan from '../../domains/garage/Plan';
import Receipts from '../../domains/garage/Receipts';
import Reminders from '../../domains/garage/Reminders';
import Report from '../../domains/garage/Report';
import Services from '../../domains/garage/Services';
import { DocumentForm, DocumentList } from '../../domains/garage/stock/Documents';
import Suppliers from '../../domains/garage/stock/Suppliers';
import Warehouses from '../../domains/garage/stock/Warehouses';
import Today from '../../domains/garage/Today';
import Vehicles from '../../domains/garage/Vehicles';
import { DOC_TYPES } from '../../domains/inventory/labels';
import { Icon, setDrawings } from '../../kit/icons';
import { setLayout } from '../../kit/layout';
import { Page, Thumb } from '../../kit/motion';
import { Menu, Section, useToast, type MenuLink } from '../../kit/ui';
import { hooks, message, read } from '../../shared/api';
import { setFormats } from '../../shared/format';
import { Link, Redirect, useLocation } from '../../shared/router';
import { can, demoRole, setDemoRole, setMe } from '../../shared/session';
import { asset } from '../../shared/site';
import type { App, DocumentType } from '../../shared/types.gen';
import type { MenuSection, RouteProps } from '../common/sections';
import Settings from './Settings';

setDrawings(DRAWINGS);
const PAPERS = Object.entries(DOC_TYPES) as [DocumentType, (typeof DOC_TYPES)[DocumentType]][];

// The menu: the overview, the vehicles in the workshop and their owners, the store, then the books. The app opens on START. Links carry the permission they need; sections without any open page disappear.
const START = '/xuong';
const ALL = 'jobs|work|issue|money|stock|reports|catalog';
const sections = ({ labels }: App): MenuSection[] => ([
  { label: 'Tổng quan', icon: 'home', links: [['/tong-quan', 'Tổng quan', 'reports']] },
  { label: 'Xe hôm nay', icon: 'today', links: [['/xuong', 'Xe hôm nay', ALL]] },
  { label: 'Lịch xưởng', icon: 'plan', links: [['/lich-xuong', 'Lịch xưởng', 'reports']] },
  { label: 'Phiếu sửa', icon: 'job', links: [['/phieu-sua', 'Phiếu sửa', ALL]] },
  { label: 'Xe', icon: 'car', links: [['/xe', 'Xe', ALL], ['/nhac-bao-duong', 'Nhắc bảo dưỡng', 'jobs|reports']] },
  { label: labels.customer, icon: 'users', links: [['/khach-hang', labels.customer, 'jobs|money|reports'], ['/thu-tien', 'Thu chi', 'jobs|money|reports']] },
  { label: labels.item, icon: 'box', links: [['/phu-tung', labels.item, ALL]] },
  { label: 'Cần nhập', icon: 'cart', links: [['/can-nhap', 'Cần nhập', 'stock|issue|reports']] },
  { label: 'Phiếu kho', icon: 'truck', links: [...PAPERS.map(([, t]): MenuLink => [t.path, t.short, 'stock|issue']), ['/nha-cung-cap', labels.supplier, 'stock|issue'], ['/kho', 'Danh sách kho', 'stock']] },
  { label: 'Công và gói', icon: 'wrench', links: [['/cong-tho', 'Công và gói', 'jobs|catalog|reports']] },
  { label: 'Báo cáo', icon: 'chart', links: [['/bao-cao', 'Báo cáo', 'reports&cost']] },
  { label: 'Cấu hình', icon: 'gear', links: [['/cau-hinh', 'Cấu hình', 'settings'], ['/tai-khoan', 'Tài khoản', 'users'], ['/nhat-ky', 'Nhật ký', 'settings']] },
] satisfies MenuSection[]).map((x) => ({ ...x, links: x.links.filter(([, , need]) => can(need)) })).filter((x) => x.links.length);

const PAGES: Record<string, ComponentType<RouteProps>> = { '/tong-quan': Overview, '/xuong': Today, '/lich-xuong': Plan, '/phieu-sua': Jobs, '/phu-tung': Parts, '/can-nhap': Needs, '/xe': Vehicles, '/nhac-bao-duong': Reminders, '/khach-hang': Customers, '/thu-tien': Receipts, '/cong-tho': Services, '/bao-cao': Report, '/nha-cung-cap': Suppliers, '/kho': Warehouses, '/cau-hinh': Settings, '/tai-khoan': Users, '/nhat-ky': Audit };
const editOf = (base: string, path: string) => new RegExp('^' + base + '/([\\w-]+)/sua$').exec(path)?.[1];
function route(path: string, props: RouteProps) {
  const Found = PAGES[path]; if (Found) return <Found {...props} />;
  if (path === '/phieu-sua/moi') return <JobForm {...props} />;
  const job = editOf('/phieu-sua', path); if (job) return <JobForm id={job} {...props} />;
  for (const [type, t] of PAPERS) {
    if (path === t.path) return <DocumentList type={type} {...props} />;
    if (path === t.path + '/moi') return <DocumentForm type={type} {...props} />;
    const id = editOf(t.path, path); if (id) return <DocumentForm type={type} id={id} {...props} />;
  }
  return <p className="empty">Không tìm thấy trang. <Link to="/">Về trang đầu</Link></p>;
}

// Text on the accent colour is black or white, whichever reads better on the colour the garage chose.
function setAccent(hex: string) {
  const light = (at: number) => { const v = parseInt(hex.slice(at, at + 2), 16) / 255; return v <= .04045 ? v / 12.92 : ((v + .055) / 1.055) ** 2.4; };
  const root = document.documentElement.style; root.setProperty('--accent', hex); root.setProperty('--on-accent', .2126 * light(1) + .7152 * light(3) + .0722 * light(5) > .18 ? '#1f1f1f' : '#ffffff');
}
function apply(config: App) { setFormats(config); setLayout(config); setMe(config.user); setAccent(config.brand.accent); document.title = config.brand.name; }

function Person({ config, onSignOut, onPassword }: { config: App; onSignOut: () => void; onPassword: () => void }) {
  const { auth, roles, user } = config;
  if (auth.mode === 'demo') return <label><span>Bản demo, xem với vai trò</span><select value={demoRole()} onChange={(e) => setDemoRole(e.target.value)}>{roles.map((r) => <option key={r.id} value={r.id}>{r.label}</option>)}</select></label>;
  if (auth.mode !== 'own') return <b>{user?.name}</b>;
  return <><div><b>{user?.name}</b><small>{roles.find((r) => r.id === user?.role)?.label}</small></div><Menu label="⋯" items={[{ label: 'Đổi mật khẩu', onClick: onPassword }, { label: 'Đăng xuất', onClick: onSignOut }]} /></>;
}

export default function Shell({ first: opened }: { first: App }) {
  const [config, setConfig] = useState(() => { apply(opened); return opened; }); const [error, setError] = useState(''); const [menu, setMenu] = useState(false); const [password, setPassword] = useState(false);
  const loc = useLocation(); const path = (loc.split('?')[0] ?? '').replace(/\/$/, '') || '/'; const [toastEl, toast] = useToast();
  const load = () => read(appConfig).then((c) => { apply(c); setConfig(c); }).catch((e: unknown) => setError(message(e)));
  useEffect(() => { hooks.signedOut = () => void load(); }, []); useEffect(() => setMenu(false), [loc]);
  if (error) return <p className="empty">{error}</p>;
  if (!config.auth.signedIn) return config.auth.mode === 'host' ? <p className="empty">Đăng nhập ở trang chính rồi mở lại trang này.</p> : config.auth.setup ? <Setup config={config} onDone={() => void load()} /> : <Login config={config} onDone={() => void load()} />;
  const within = (to: string) => path === to || path.startsWith(to + '/'); const items = sections(config); const section = items.find((x) => x.links.some(([to]) => within(to))); const first = items.some((x) => x.links.some(([to]) => to === START)) ? START : items[0]?.links[0]?.[0];
  if (!section && first && path === '/') return <Redirect to={first} />;
  const allowed = section || !first || !/^\/[\w-]+/.test(path);
  const tabs: [to: string, label: string, icon: string][] = [['/xuong', 'Hôm nay', 'today'], ['/phieu-sua', 'Phiếu', 'job']]; if (can('jobs')) tabs.push(['/phieu-sua/moi', 'Nhận xe', 'plus']); tabs.push(['/phu-tung', 'Phụ tùng', 'box']);
  const at = tabs.filter(([to]) => within(to)).at(-1)?.[0];
  return <div className="app"><nav className={'sidebar' + (menu ? ' open' : '')} aria-label="Điều hướng"><Link to={first ?? '/'} className="brand" aria-label={config.brand.name}>{config.brand.logo && <img src={asset(config.brand.logo)} alt="" />}<span>{config.brand.name.replace(/^Flint /, '')}</span></Link>
      <div className="nav">{items.map((x) => <Fragment key={x.label}><Link to={x.links[0]?.[0] ?? '/'} className={x === section ? 'active' : ''} aria-current={x === section ? 'page' : undefined}><Icon name={x.icon} />{x.label}</Link>
        {x === section && x.links.length > 1 && <div className="subnav">{x.links.map(([to, label]) => <Link key={to} to={to} className={within(to) ? 'here' : ''}>{label}</Link>)}</div>}</Fragment>)}<Thumb of=".active" /></div>
      <div className="me"><Person config={config} onPassword={() => setPassword(true)} onSignOut={() => void logout().then(load)} /></div></nav>
    {menu && <div className="scrim" onClick={() => setMenu(false)} />}
    <main className="content"><div className="strip"><Finder people={can('jobs|money|reports')} /></div>
      <Page key={path} path={path}><Section.Provider value={section && { ...section, path }}>{allowed ? route(path, { config, toast, reloadConfig: load }) : <p className="empty">Bạn không có quyền xem trang này.</p>}</Section.Provider></Page></main>
    <nav className="tabbar" aria-label="Điều hướng nhanh">{tabs.map(([to, label, icon]) => <Link key={to} to={to} className={icon === 'plus' ? 'new' : ''} aria-current={at === to ? 'page' : undefined} data-on={(!menu && at === to) || undefined}><Icon name={icon} size={22} />{label}</Link>)}<button type="button" aria-expanded={menu} data-on={menu || !at || undefined} onClick={() => setMenu(!menu)}><Icon name="menu" size={22} />Thêm</button><Thumb of="[data-on]" glass /></nav>
    {toastEl}{password && <PasswordForm toast={toast} onClose={() => setPassword(false)} />}<Gatekeeper config={config} /></div>;
}
