import { useEffect, useState, type FormEvent } from 'react'

export type ScanJob = { id: string; target: string; status: string; total: number; checked: number; found: number; created_at: string; error?: string }

const copy = {
  en: { title: 'New scan', target: 'IPv4 addresses, ranges or CIDRs (one per line)', example: '192.168.1.0/24', exclusions: 'Exclusions (optional, one per line)', concurrency: 'Parallel hosts', timeout: 'Timeout (ms)', start: 'Start scan', running: 'Scanning…', history: 'Scan history', noJobs: 'No scans yet', cancel: 'Cancel', download: 'Download inventory DOCX', error: 'Unable to start scan', hint: 'Only explicitly selected addresses are scanned. Default allowed ranges are private, loopback and link-local IPv4.', checked: 'checked', found: 'found' },
  ru: { title: 'Новое сканирование', target: 'IPv4-адреса, диапазоны или CIDR (по одному в строке)', example: '192.168.1.0/24', exclusions: 'Исключения (необязательно, по одному в строке)', concurrency: 'Параллельные узлы', timeout: 'Тайм-аут (мс)', start: 'Начать сканирование', running: 'Сканирование…', history: 'История сканирования', noJobs: 'Сканирований пока нет', cancel: 'Отменить', download: 'Скачать инвентаризацию DOCX', error: 'Не удалось запустить сканирование', hint: 'Проверяются только явно указанные адреса. По умолчанию разрешены частные, локальные и loopback IPv4-диапазоны.', checked: 'проверено', found: 'найдено' },
}

export default function ScanPanel({ jobs, lang, onRefresh }: { jobs: ScanJob[]; lang: 'en' | 'ru'; onRefresh: () => Promise<void> }) {
  const [target, setTarget] = useState('')
  const [exclusions, setExclusions] = useState('')
  const [concurrency, setConcurrency] = useState(32)
  const [timeout, setTimeoutValue] = useState(800)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const t = copy[lang]
  const active = jobs.some(job => job.status === 'running' || job.status === 'queued')

  useEffect(() => {
    if (!active) return
    const timer = window.setInterval(() => void onRefresh(), 2000)
    return () => window.clearInterval(timer)
  }, [active, onRefresh])

  const start = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      const response = await fetch('/api/v1/scans', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ targets: target.split(/[\n,]+/).map(x => x.trim()).filter(Boolean), exclusions: exclusions.split(/[\n,]+/).map(x => x.trim()).filter(Boolean), concurrency, timeout_ms: timeout }),
      })
      const body = await response.json()
      if (!response.ok) throw new Error(body.error?.message || `HTTP ${response.status}`)
      setTarget('')
      await onRefresh()
    } catch (reason) { setError(reason instanceof Error ? reason.message : t.error) }
    finally { setBusy(false) }
  }

  const cancel = async (id: string) => {
    setError('')
    try {
      const response = await fetch(`/api/v1/scans/${encodeURIComponent(id)}/cancel`, { method: 'POST' })
      const body = await response.json()
      if (!response.ok) throw new Error(body.error?.message || `HTTP ${response.status}`)
      await onRefresh()
    } catch (reason) { setError(reason instanceof Error ? reason.message : t.error) }
  }

  return <div className="scan-grid">
    <section className="panel scan-form-panel"><div className="panel-head"><h2>{t.title}</h2></div><form onSubmit={start}>
      <label>{t.target}<textarea required value={target} onChange={event => setTarget(event.target.value)} placeholder={t.example} rows={3} /></label>
      <label>{t.exclusions}<textarea value={exclusions} onChange={event => setExclusions(event.target.value)} placeholder={'192.168.1.1\n192.168.1.100-192.168.1.120'} rows={3} /></label>
      <div className="form-options"><label>{t.concurrency}<input type="number" min="1" max="64" value={concurrency} onChange={event => setConcurrency(Number(event.target.value))} /></label><label>{t.timeout}<input type="number" min="100" max="5000" value={timeout} onChange={event => setTimeoutValue(Number(event.target.value))} /></label></div>
      <p className="scan-hint">{t.hint}</p>{error && <p role="alert" className="scan-error">{error}</p>}
      <button className="primary-button" type="submit" disabled={busy || active}>{busy ? t.running : t.start}</button>
    </form></section>
    <section className="panel scan-history-panel"><div className="panel-head"><h2>{t.history}</h2><span>{jobs.length}</span></div>{jobs.length === 0 ? <div className="empty"><div className="empty-icon">◉</div><strong>{t.noJobs}</strong></div> : jobs.map(job => <div className="scan-job" key={job.id}><div className="scan-job-top"><strong>{job.target}</strong><span className={`scan-status ${job.status}`}>{job.status}</span></div><div className="scan-job-meta">{job.checked}/{job.total} {t.checked} · {job.found} {t.found}</div><div className="scan-progress"><div style={{ width: `${job.total ? Math.round(job.checked / job.total * 100) : 0}%` }} /></div>{job.error && <p className="scan-error">{job.error}</p>}{(job.status === 'running' || job.status === 'queued') && <button className="text-button" onClick={() => void cancel(job.id)}>{t.cancel}</button>}{job.status === 'completed' && <a className="scan-download" href="/api/v1/reports/inventory" download>{t.download} ↗</a>}</div>)}</section>
  </div>
}
