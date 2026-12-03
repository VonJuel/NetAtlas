import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import cytoscape from 'cytoscape'
import ScanPanel, { type ScanJob } from './ScanPanel'
import InventoryReport from './InventoryReport'

type Page = 'dashboard' | 'topology' | 'devices' | 'ports' | 'vlans' | 'subnets' | 'scans' | 'events' | 'reports' | 'settings'
type Device = { id: string; hostname?: string; ip?: string; type?: string; status?: string }
type Link = { id: string; source: string; target: string; confidence?: string }
type Scan = ScanJob
type Event = { id: string; description?: string; severity?: string; created_at?: string }
type Subnet = { id: string; cidr?: string; name?: string }
type Vlan = { id: string; vlan_id?: number; name?: string }
type ApiState = { devices: Device[]; links: Link[]; subnets: Subnet[]; vlans: Vlan[]; scans: Scan[]; events: Event[]; online: boolean }

const initial: ApiState = { devices: [], links: [], subnets: [], vlans: [], scans: [], events: [], online: false }
const nav: { page: Page; icon: string }[] = [
  { page: 'dashboard', icon: '◫' }, { page: 'topology', icon: '◇' }, { page: 'devices', icon: '▣' },
  { page: 'ports', icon: '▥' }, { page: 'vlans', icon: '≋' }, { page: 'subnets', icon: '▦' },
  { page: 'scans', icon: '◉' }, { page: 'events', icon: '☷' }, { page: 'reports', icon: '▤' },
]
const labels = {
  en: { dashboard: 'Dashboard', topology: 'Topology', devices: 'Devices', ports: 'Switch ports', vlans: 'VLANs', subnets: 'Subnets', scans: 'Scan manager', events: 'Events', reports: 'Reports', settings: 'Settings', workspace: 'WORKSPACE', overview: 'Overview', subtitle: 'Your network at a glance', network: 'Network overview', inventory: 'Inventory', operations: 'Operations', allDevices: 'Total devices', available: 'Available', unavailable: 'Unavailable', activeSubnets: 'Active subnets', switches: 'Switches', routers: 'Routers', recentEvents: 'Recent events', recentScans: 'Recent scans', viewAll: 'View all', healthy: 'API connected', offline: 'API unavailable', emptyEvents: 'No events yet', emptyScans: 'No scans yet', noDevices: 'No devices discovered', noSubnets: 'No subnets added', noVlans: 'No VLANs discovered', noPorts: 'No switch ports available', noReports: 'No reports available', noMap: 'Your network map will appear here', noMapDetail: 'Run a scan to see discovered devices. Topology links will come later.', addSubnet: 'Add subnet', startScan: 'Start scan', coming: 'Planned for a later milestone', status: 'Status', type: 'Type', address: 'IP address', name: 'Name', target: 'Target', created: 'Created', severity: 'Severity', search: 'Search devices…', live: 'LIVE STATUS', connected: 'Connected to local API', disconnected: 'Start the Go server to connect', map: 'Network map', export: 'Export', refreshed: 'Auto-refresh every 15 seconds', noSelection: 'Select a device to inspect it', inspector: 'Device inspector', unknown: 'Unknown', configure: 'Configuration', setup: 'Template status', setupText: 'IPv4 discovery and SQLite storage are available. Authentication, SNMP and monitoring are planned for later stages.', light: 'Light theme', dark: 'Dark theme' },
  ru: { dashboard: 'Обзор', topology: 'Топология', devices: 'Устройства', ports: 'Порты коммутаторов', vlans: 'VLAN', subnets: 'Подсети', scans: 'Сканирование', events: 'События', reports: 'Отчёты', settings: 'Настройки', workspace: 'РАБОЧАЯ ОБЛАСТЬ', overview: 'Обзор', subtitle: 'Состояние сети одним взглядом', network: 'Состояние сети', inventory: 'Инвентаризация', operations: 'Операции', allDevices: 'Всего устройств', available: 'Доступны', unavailable: 'Недоступны', activeSubnets: 'Активные подсети', switches: 'Коммутаторы', routers: 'Маршрутизаторы', recentEvents: 'Последние события', recentScans: 'Последние сканирования', viewAll: 'Все', healthy: 'API подключён', offline: 'API недоступен', emptyEvents: 'Событий пока нет', emptyScans: 'Сканирований пока нет', noDevices: 'Устройства ещё не обнаружены', noSubnets: 'Подсети не добавлены', noVlans: 'VLAN ещё не обнаружены', noPorts: 'Данные о портах пока отсутствуют', noReports: 'Отчётов пока нет', noMap: 'Здесь появится карта сети', noMapDetail: 'Запустите сканирование, чтобы увидеть устройства. Связи появятся после реализации топологии.', addSubnet: 'Добавить подсеть', startScan: 'Начать сканирование', coming: 'Запланировано на следующих этапах', status: 'Статус', type: 'Тип', address: 'IP-адрес', name: 'Название', target: 'Цель', created: 'Создано', severity: 'Важность', search: 'Поиск устройств…', live: 'СТАТУС', connected: 'Локальный API подключён', disconnected: 'Запустите Go-сервер для подключения', map: 'Карта сети', export: 'Экспорт', refreshed: 'Обновление каждые 15 секунд', noSelection: 'Выберите устройство для просмотра', inspector: 'Информация об устройстве', unknown: 'Неизвестно', configure: 'Конфигурация', setup: 'Состояние шаблона', setupText: 'Сканирование IPv4 и хранение в SQLite работают. Авторизация, SNMP и мониторинг запланированы на следующих этапах.', light: 'Светлая тема', dark: 'Тёмная тема' },
}

async function readJSON<T>(path: string): Promise<T> {
  const response = await fetch(`/api/v1/${path}`)
  if (!response.ok) throw new Error(`HTTP ${response.status}`)
  return response.json() as Promise<T>
}

function TopologyGraph({ devices, links, onSelect, emptyTitle, emptyDetail }: { devices: Device[]; links: Link[]; onSelect: (id: string) => void; emptyTitle: string; emptyDetail: string }) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!ref.current || devices.length === 0) return
    const graph = cytoscape({
      container: ref.current,
      elements: [
        ...devices.map(device => ({ data: { id: device.id, label: device.hostname || device.ip || device.id, status: device.status || 'unknown' } })),
        ...links.map(link => ({ data: { id: link.id, source: link.source, target: link.target, confidence: link.confidence || 'inferred' } })),
      ],
      style: [
        { selector: 'node', style: { 'background-color': '#55c7a5', label: 'data(label)', color: '#dce8f4', 'font-size': 11, 'text-valign': 'bottom', 'text-margin-y': 12, width: 30, height: 30 } },
        { selector: 'node[status="offline"]', style: { 'background-color': '#ee6b70' } },
        { selector: 'node[status="unknown"]', style: { 'background-color': '#8f9cb1' } },
        { selector: 'edge', style: { width: 2, 'line-color': '#67bbca', 'curve-style': 'bezier' } },
        { selector: 'edge[confidence="inferred"]', style: { 'line-style': 'dashed', 'line-color': '#9aa7b8' } },
      ],
      layout: { name: links.length ? 'cose' : 'grid', animate: false },
      minZoom: 0.3,
      maxZoom: 3,
    })
    graph.on('tap', 'node', event => onSelect(event.target.id()))
    return () => graph.destroy()
  }, [devices, links, onSelect])
  return <div className="graph-wrap">{devices.length ? <div className="graph" ref={ref} /> : <Empty icon="◇" title={emptyTitle} detail={emptyDetail} />}</div>
}

function Empty({ icon, title, detail }: { icon: string; title: string; detail?: string }) {
  return <div className="empty"><div className="empty-icon">{icon}</div><strong>{title}</strong>{detail && <p>{detail}</p>}</div>
}

export default function App() {
  const [page, setPage] = useState<Page>('dashboard')
  const [lang, setLang] = useState<'en' | 'ru'>(() => localStorage.getItem('netatlas-lang') === 'ru' ? 'ru' : 'en')
  const [theme, setTheme] = useState<'dark' | 'light'>(() => localStorage.getItem('netatlas-theme') === 'light' ? 'light' : 'dark')
  const [state, setState] = useState<ApiState>(initial)
  const [search, setSearch] = useState('')
  const [selected, setSelected] = useState<string | null>(null)
  const t = labels[lang]

  useEffect(() => { document.documentElement.dataset.theme = theme; localStorage.setItem('netatlas-theme', theme) }, [theme])
  useEffect(() => { document.documentElement.lang = lang; localStorage.setItem('netatlas-lang', lang) }, [lang])
  const refresh = useCallback(async () => {
    try {
      const [health, devices, topology, subnets, vlans, scans, events] = await Promise.all([
        readJSON<{ status: string }>('health'), readJSON<Device[]>('devices'),
        readJSON<{ devices: Device[]; links: Link[] }>('topology'), readJSON<Subnet[]>('subnets'),
        readJSON<Vlan[]>('vlans'), readJSON<Scan[]>('scans'), readJSON<Event[]>('events'),
      ])
      setState({ online: health.status === 'ok', devices, links: topology.links, subnets, vlans, scans, events })
    } catch { setState(previous => ({ ...previous, online: false })) }
  }, [])
  useEffect(() => {
    void refresh()
    const timer = window.setInterval(() => void refresh(), 15000)
    return () => window.clearInterval(timer)
  }, [refresh])

  const filtered = useMemo(() => state.devices.filter(d => `${d.hostname} ${d.ip} ${d.type}`.toLowerCase().includes(search.toLowerCase())), [state.devices, search])
  const current = state.devices.find(d => d.id === selected)
  const changePage = (next: Page) => { setPage(next); setSelected(null) }
  const stat = (label: string, value: number, icon: string, tone: string) => <div className="stat-card"><div className={`stat-icon ${tone}`}>{icon}</div><div className="stat-value">{value}</div><div className="stat-label">{label}</div><div className="stat-foot"><span className="dot muted" /> {state.online ? t.live : t.offline}</div></div>

  return <div className="app-shell">
    <aside className="sidebar">
      <div className="brand"><div className="brand-mark">✳</div><div><strong>NetAtlas</strong><small>NETWORK MAPPER</small></div></div>
      <div className="workspace-label">{t.workspace}</div>
      <nav aria-label="Main navigation">{nav.map(({ page: item, icon }) => <button key={item} className={`nav-item ${page === item ? 'active' : ''}`} onClick={() => changePage(item)}><span className="nav-icon" aria-hidden="true">{icon}</span>{t[item]}{item === 'events' && state.events.length > 0 && <span className="nav-count">{state.events.length}</span>}</button>)}</nav>
      <div className="sidebar-bottom"><button className={`nav-item ${page === 'settings' ? 'active' : ''}`} onClick={() => changePage('settings')}><span className="nav-icon" aria-hidden="true">⚙</span>{t.settings}</button><div className="sidebar-status"><span className={`pulse ${state.online ? 'good' : 'bad'}`} /><div><strong>{state.online ? t.healthy : t.offline}</strong><small>v0.1.0 · Discovery</small></div></div></div>
    </aside>
    <main className="main">
      <header className="topbar"><div className="breadcrumb"><span>NetAtlas</span><span className="slash">/</span><strong>{t[page]}</strong></div><div className="top-actions"><span className={`connection ${state.online ? '' : 'error'}`}><span className="pulse" />{state.online ? t.healthy : t.offline}</span><button className="small-button" onClick={() => setLang(lang === 'en' ? 'ru' : 'en')} aria-label="Change language">{lang.toUpperCase()}</button><button className="small-button" onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')} aria-label={theme === 'dark' ? t.light : t.dark}>{theme === 'dark' ? '☼' : '◐'}</button><div className="avatar">NA</div></div></header>
      <div className="content">
        <div className="page-intro"><div><div className="eyebrow">NETATLAS / {t.workspace}</div><h1>{t[page]}</h1><p>{page === 'dashboard' ? t.subtitle : page === 'topology' ? t.map : page === 'scans' ? (lang === 'ru' ? 'Проверка IPv4-адресов и подсетей' : 'Discover hosts in an IPv4 range') : page === 'reports' ? (lang === 'ru' ? 'Документ по текущему реестру устройств' : 'Document based on the current device inventory') : t.setupText}</p></div><div className="intro-action">{page === 'dashboard' ? <button className="primary-button" onClick={() => changePage('scans')}><span>⊕</span>{t.startScan}</button> : page === 'subnets' ? <button className="primary-button" disabled title={t.coming}><span>⊕</span>{t.addSubnet}</button> : null}</div></div>
        {page === 'dashboard' && <><div className="section-title"><h2>{t.network}</h2><span>{t.refreshed}</span></div><div className="stats-grid">{stat(t.allDevices, state.devices.length, '▣', 'blue')}{stat(t.available, state.devices.filter(d => d.status === 'online').length, '✓', 'green')}{stat(t.unavailable, state.devices.filter(d => d.status === 'offline').length, '!', 'red')}{stat(t.activeSubnets, state.subnets.length, '▦', 'purple')}</div><div className="dashboard-grid"><section className="panel map-panel"><div className="panel-head"><div><h2>{t.map}</h2><p>{state.devices.length} {t.devices.toLowerCase()} · {state.links.length} links</p></div><button className="text-button" onClick={() => changePage('topology')}>{t.viewAll} ↗</button></div><TopologyGraph devices={state.devices} links={state.links} onSelect={setSelected} emptyTitle={t.noMap} emptyDetail={t.noMapDetail} /></section><section className="panel inventory-panel"><div className="panel-head"><div><h2>{t.inventory}</h2><p>{t.allDevices}</p></div></div><div className="inventory-row"><span className="mini-icon green">▣</span><span>{t.switches}</span><strong>{state.devices.filter(d => d.type?.toLowerCase() === 'switch').length}</strong></div><div className="inventory-row"><span className="mini-icon blue">◇</span><span>{t.routers}</span><strong>{state.devices.filter(d => d.type?.toLowerCase() === 'router').length}</strong></div><div className="inventory-row"><span className="mini-icon purple">▦</span><span>{t.subnets}</span><strong>{state.subnets.length}</strong></div><div className="inventory-bottom"><span className={`pulse ${state.online ? 'good' : 'bad'}`} />{state.online ? t.connected : t.disconnected}</div></section></div><div className="bottom-grid"><section className="panel list-panel"><div className="panel-head"><h2>{t.recentEvents}</h2><button className="text-button" onClick={() => changePage('events')}>{t.viewAll} ↗</button></div>{state.events.length ? state.events.slice(0, 4).map(e => <div className="item-row" key={e.id}>{e.description || e.id}</div>) : <Empty icon="☷" title={t.emptyEvents} />}</section><section className="panel list-panel"><div className="panel-head"><h2>{t.recentScans}</h2><button className="text-button" onClick={() => changePage('scans')}>{t.viewAll} ↗</button></div>{state.scans.length ? state.scans.slice(0, 4).map(s => <div className="item-row" key={s.id}>{s.target || s.id}</div>) : <Empty icon="◉" title={t.emptyScans} />}</section></div></>}
        {page === 'topology' && <section className="panel full-panel"><div className="panel-head"><div><h2>{t.map}</h2><p>{state.devices.length} {t.devices.toLowerCase()} · {state.links.length} links</p></div><button className="outline-button" disabled title={t.coming}>↓ {t.export}</button></div><TopologyGraph devices={state.devices} links={state.links} onSelect={setSelected} emptyTitle={t.noMap} emptyDetail={t.noMapDetail} /></section>}
        {page === 'devices' && <section className="panel table-panel"><div className="panel-head"><div><h2>{t.devices}</h2><p>{state.devices.length} total</p></div><input value={search} onChange={e => setSearch(e.target.value)} placeholder={t.search} aria-label={t.search} /></div><div className="table-scroll"><table><thead><tr><th>{t.name}</th><th>{t.address}</th><th>{t.type}</th><th>{t.status}</th></tr></thead><tbody>{filtered.map(d => <tr key={d.id} onClick={() => setSelected(d.id)}><td>{d.hostname || t.unknown}</td><td>{d.ip || t.unknown}</td><td>{d.type || t.unknown}</td><td><span className={`badge ${d.status || 'unknown'}`}>{d.status || t.unknown}</span></td></tr>)}</tbody></table></div>{filtered.length === 0 && <Empty icon="▣" title={t.noDevices} />}</section>}
        {page === 'subnets' && <section className="panel table-panel"><div className="panel-head"><h2>{t.subnets}</h2></div>{state.subnets.length ? state.subnets.map(s => <div className="item-row" key={s.id}>{s.cidr || s.id}<span>{s.name}</span></div>) : <Empty icon="▦" title={t.noSubnets} />}</section>}
        {page === 'vlans' && <section className="panel table-panel"><div className="panel-head"><h2>{t.vlans}</h2></div>{state.vlans.length ? state.vlans.map(v => <div className="item-row" key={v.id}>{v.vlan_id || v.id}<span>{v.name}</span></div>) : <Empty icon="≋" title={t.noVlans} />}</section>}
        {page === 'scans' && <ScanPanel jobs={state.scans} lang={lang} onRefresh={refresh} />}
        {page === 'events' && <section className="panel table-panel"><div className="panel-head"><h2>{t.events}</h2></div>{state.events.length ? state.events.map(e => <div className="item-row" key={e.id}>{e.description || e.id}<span>{e.severity}</span></div>) : <Empty icon="☷" title={t.emptyEvents} />}</section>}
        {page === 'ports' && <section className="panel table-panel"><div className="panel-head"><h2>{t.ports}</h2></div><Empty icon="▥" title={t.noPorts} /></section>}
        {page === 'reports' && <InventoryReport count={state.devices.length} lang={lang} />}
        {page === 'settings' && <section className="panel settings-panel"><div className="panel-head"><h2>{t.setup}</h2></div><p>{t.setupText}</p><div className="settings-status"><span className={`pulse ${state.online ? 'good' : 'bad'}`} />{state.online ? t.connected : t.disconnected}</div></section>}
      </div>
    </main>
    {selected && <div className="inspector-backdrop" onClick={() => setSelected(null)}><aside className="inspector" onClick={e => e.stopPropagation()}><button className="inspector-close" onClick={() => setSelected(null)}>×</button><div className="eyebrow">NETATLAS / {t.devices}</div><h2>{current?.hostname || current?.ip || selected}</h2><p>{t.inspector}</p><div className="detail-row"><span>{t.address}</span><strong>{current?.ip || t.unknown}</strong></div><div className="detail-row"><span>{t.type}</span><strong>{current?.type || t.unknown}</strong></div><div className="detail-row"><span>{t.status}</span><strong>{current?.status || t.unknown}</strong></div></aside></div>}
  </div>
}

