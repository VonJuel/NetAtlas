import { useState } from 'react'

const copy = {
  ru: { title: 'Документ инвентаризации', description: 'Сформировать актуальный реестр обнаруженных сетевых устройств в формате Word. В отчёт войдут IP адреса, имена, категории, методы обнаружения и даты отклика.', organization: 'Организация (необязательно)', placeholder: 'Название организации', devices: 'Устройств в реестре', download: 'Скачать DOCX', creating: 'Формирование…', note: 'Неопределённые характеристики будут отмечены в документе. Данные берутся из текущей базы NetAtlas.', error: 'Не удалось сформировать документ' },
  en: { title: 'Inventory document', description: 'Generate a current register of discovered network devices as a Word document. It includes IP addresses, names, categories, discovery methods and response dates.', organization: 'Organization (optional)', placeholder: 'Organization name', devices: 'Devices in inventory', download: 'Download DOCX', creating: 'Generating…', note: 'Unknown characteristics are marked in the document. Data comes from the current NetAtlas database.', error: 'Could not generate the document' },
}

export default function InventoryReport({ count, lang }: { count: number; lang: 'ru' | 'en' }) {
  const [organization, setOrganization] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const t = copy[lang]

  const download = async () => {
    setBusy(true)
    setError('')
    try {
      const url = new URL('/api/v1/reports/inventory', window.location.origin)
      if (organization.trim()) url.searchParams.set('organization', organization.trim())
      const response = await fetch(url)
      if (!response.ok) {
        const body = await response.json().catch(() => null)
        throw new Error(body?.error?.message || `${t.error}: HTTP ${response.status}`)
      }
      const blob = await response.blob()
      const filename = response.headers.get('Content-Disposition')?.match(/filename="([^"]+)"/)?.[1] || 'netatlas-inventory.docx'
      const objectURL = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = objectURL
      link.download = filename
      document.body.appendChild(link)
      link.click()
      link.remove()
      const revoke = URL.revokeObjectURL.bind(URL)
      window.setTimeout(() => revoke(objectURL), 1000)
    } catch (reason) { setError(reason instanceof Error ? reason.message : t.error) }
    finally { setBusy(false) }
  }

  return <section className="panel inventory-report-panel">
    <div className="panel-head"><h2>{t.title}</h2><span className="report-format">DOCX</span></div>
    <div className="report-body"><div className="report-icon">▤</div><p>{t.description}</p><div className="report-count"><strong>{count}</strong><span>{t.devices}</span></div>
      <label>{t.organization}<input value={organization} onChange={event => setOrganization(event.target.value)} maxLength={100} placeholder={t.placeholder} /></label>
      <button className="primary-button" disabled={busy} onClick={() => void download()}>{busy ? t.creating : t.download}</button>
      {error && <p role="alert" className="scan-error">{error}</p>}<small>{t.note}</small>
    </div>
  </section>
}
