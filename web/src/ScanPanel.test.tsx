import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test, vi } from 'vitest'
import ScanPanel, { type ScanJob } from './ScanPanel'

const running: ScanJob = { id: 'job-1', target: '192.168.1.0/24', status: 'running', total: 254, checked: 10, found: 3, created_at: '2026-12-01T00:00:00Z' }

test('starts a scan with targets and exclusions from the form', async () => {
  const user = userEvent.setup()
  const fetchMock = vi.fn().mockResolvedValue({ ok: true, json: async () => ({ id: 'job-1' }) })
  vi.stubGlobal('fetch', fetchMock)
  const refresh = vi.fn().mockResolvedValue(undefined)
  render(<ScanPanel jobs={[]} lang="en" onRefresh={refresh} />)

  await user.type(screen.getByLabelText(/IPv4 addresses/), '192.168.1.0/30{enter}192.168.2.1')
  await user.type(screen.getByLabelText(/Exclusions/), '192.168.1.1')
  await user.click(screen.getByRole('button', { name: 'Start scan' }))

  await waitFor(() => expect(refresh).toHaveBeenCalledOnce())
  const [url, options] = fetchMock.mock.calls[0]
  expect(url).toBe('/api/v1/scans')
  expect(options.method).toBe('POST')
  expect(JSON.parse(options.body)).toMatchObject({
    targets: ['192.168.1.0/30', '192.168.2.1'],
    exclusions: ['192.168.1.1'],
    concurrency: 32,
    timeout_ms: 800,
  })
  expect(screen.getByLabelText(/IPv4 addresses/)).toHaveValue('')
})

test('shows validation failures without clearing the scan form', async () => {
  const user = userEvent.setup()
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, json: async () => ({ error: { message: 'address outside allowed ranges' } }) }))
  render(<ScanPanel jobs={[]} lang="en" onRefresh={vi.fn()} />)
  await user.type(screen.getByLabelText(/IPv4 addresses/), '8.8.8.8')
  await user.click(screen.getByRole('button', { name: 'Start scan' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('address outside allowed ranges')
  expect(screen.getByLabelText(/IPv4 addresses/)).toHaveValue('8.8.8.8')
})

test('cancels an active scan and exposes inventory after completion', async () => {
  const user = userEvent.setup()
  const fetchMock = vi.fn().mockResolvedValue({ ok: true, json: async () => ({ status: 'cancelling' }) })
  vi.stubGlobal('fetch', fetchMock)
  const refresh = vi.fn().mockResolvedValue(undefined)
  const view = render(<ScanPanel jobs={[running]} lang="en" onRefresh={refresh} />)
  expect(screen.getByRole('button', { name: 'Start scan' })).toBeDisabled()
  await user.click(screen.getByRole('button', { name: 'Cancel' }))
  await waitFor(() => expect(refresh).toHaveBeenCalledOnce())
  expect(fetchMock).toHaveBeenCalledWith('/api/v1/scans/job-1/cancel', { method: 'POST' })

  view.rerender(<ScanPanel jobs={[{ ...running, status: 'completed', checked: 254 }]} lang="en" onRefresh={refresh} />)
  expect(screen.getByRole('link', { name: /Download inventory DOCX/ })).toHaveAttribute('href', '/api/v1/reports/inventory')
})
