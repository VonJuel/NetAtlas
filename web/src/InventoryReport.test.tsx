import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test, vi } from 'vitest'
import InventoryReport from './InventoryReport'

test('downloads the current inventory with an optional organization', async () => {
  const user = userEvent.setup()
  const fetchMock = vi.fn().mockResolvedValue({
    ok: true,
    headers: new Headers({ 'Content-Disposition': 'attachment; filename="netatlas-inventory.docx"' }),
    blob: async () => new Blob(['docx']),
  })
  vi.stubGlobal('fetch', fetchMock)
  const createURL = vi.fn().mockReturnValue('blob:test-inventory')
  const OriginalURL = URL
  vi.stubGlobal('URL', class extends OriginalURL {
    static createObjectURL = createURL
    static revokeObjectURL = vi.fn()
  })
  const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
  render(<InventoryReport count={7} lang="en" />)

  expect(screen.getByText('7')).toBeInTheDocument()
  await user.type(screen.getByLabelText(/Organization/), 'Office & Lab')
  await user.click(screen.getByRole('button', { name: 'Download DOCX' }))

  await waitFor(() => expect(click).toHaveBeenCalledOnce())
  const url = fetchMock.mock.calls[0][0] as URL
  expect(url.pathname).toBe('/api/v1/reports/inventory')
  expect(url.searchParams.get('organization')).toBe('Office & Lab')
  expect(createURL).toHaveBeenCalledOnce()
})

test('reports a failed download', async () => {
  const user = userEvent.setup()
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, json: async () => ({ error: { message: 'Internal server error' } }) }))
  render(<InventoryReport count={0} lang="en" />)
  await user.click(screen.getByRole('button', { name: 'Download DOCX' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Internal server error')
})
