import type { ScanJob } from './types'

const API = 'http://127.0.0.1:8080/api'

export async function startScan(root: string): Promise<string> {
  const response = await fetch(`${API}/scan`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ root, top_files: 100, top_folders: 100 }),
  })
  if (!response.ok) throw new Error(await response.text())
  const data = await response.json()
  return data.id as string
}

export async function getScan(id: string): Promise<ScanJob> {
  const response = await fetch(`${API}/scan/${id}`)
  if (!response.ok) throw new Error(await response.text())
  return response.json() as Promise<ScanJob>
}
