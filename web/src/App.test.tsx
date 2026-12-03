import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test, vi } from 'vitest'

vi.mock('cytoscape', () => ({ default: vi.fn(() => ({ on: vi.fn(), destroy: vi.fn() })) }))

import App from './App'

test('loads inventory and navigates from devices to reports', async () => {
  localStorage.setItem('netatlas-lang', 'en')
  const device = { id: 'device-1', ip: '192.168.1.10', hostname: 'Lab switch', type: 'Switch', status: 'online' }
  const fetchMock = vi.fn(async (input: string) => {
    const data: Record<string, unknown> = {
      health: { status: 'ok' }, devices: [device], topology: { devices: [device], links: [] },
      subnets: [], vlans: [], scans: [], events: [],
    }
    const name = input.split('/').at(-1) || ''
    return { ok: true, json: async () => data[name] }
  })
  vi.stubGlobal('fetch', fetchMock)
  const user = userEvent.setup()
  render(<App />)

  await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(7))
  const navigation = screen.getByRole('navigation', { name: 'Main navigation' })
  await user.click(within(navigation).getByRole('button', { name: 'Devices' }))
  expect(await screen.findByText('Lab switch')).toBeInTheDocument()
  expect(screen.getByText('192.168.1.10')).toBeInTheDocument()
  await user.click(within(navigation).getByRole('button', { name: 'Reports' }))
  expect(screen.getByRole('button', { name: 'Download DOCX' })).toBeInTheDocument()
  expect(screen.getByText('1')).toBeInTheDocument()
})
