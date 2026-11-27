import { useEffect, useState } from 'react'
import { HardDrive, Folder, File, Search, RefreshCw, AlertCircle } from 'lucide-react'
import { getScan, startScan } from './api'
import type { ScanJob } from './types'

const gb = (bytes: number) => `${(bytes / 1024 ** 3).toFixed(2)} GB`
const pretty = (bytes: number) => bytes >= 1024 ** 3
  ? gb(bytes) : bytes >= 1024 ** 2
  ? `${(bytes / 1024 ** 2).toFixed(1)} MB`
  : `${(bytes / 1024).toFixed(1)} KB`

export default function App() {
  const [root, setRoot] = useState('C:\\')
  const [jobId, setJobId] = useState('')
  const [job, setJob] = useState<ScanJob | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [query, setQuery] = useState('')

  async function scan() {
    setLoading(true); setError(''); setJob(null)
    try {
      const id = await startScan(root)
      setJobId(id)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not start scan')
      setLoading(false)
    }
  }

  useEffect(() => {
    if (!jobId) return
    let active = true
    const poll = async () => {
      try {
        const next = await getScan(jobId)
        if (!active) return
        setJob(next)
        if (next.status === 'completed' || next.status === 'failed' || next.status === 'cancelled') {
          setLoading(false)
          return
        }
      } catch (e) {
        if (active) { setError(e instanceof Error ? e.message : 'Unable to read scan'); setLoading(false) }
        return
      }
      if (active) window.setTimeout(poll, 700)
    }
    void poll()
    return () => { active = false }
  }, [jobId])

  const result = job?.result
  const files = (result?.largest_files ?? []).filter(f =>
    `${f.name} ${f.path}`.toLowerCase().includes(query.toLowerCase()))
  const folders = result?.largest_folders ?? []

  return <main className="shell">
    <header className="topbar">
      <div className="brand"><span className="brandIcon"><HardDrive size={21}/></span><div><strong>Storage Analyzer</strong><small>Local Windows drive inspector</small></div></div>
      <span className="localBadge">LOCAL ONLY</span>
    </header>

    <section className="intro">
      <div><p className="eyebrow">DISK SPACE MANAGEMENT</p><h1>Understand what's<br/>using your storage.</h1><p className="muted">Scan a drive to discover the largest files and folders.</p></div>
      <div className="scanBox">
        <label htmlFor="root">Folder or drive to scan</label>
        <div className="scanControls"><input id="root" value={root} onChange={e => setRoot(e.target.value)} placeholder="C:\\"/><button onClick={scan} disabled={loading || !root.trim()}><Search size={17}/>{loading ? 'Scanning…' : 'Scan drive'}</button></div>
        <small>Example: C:\ or D:\</small>
      </div>
    </section>

    {error && <div className="error"><AlertCircle size={18}/>{error}</div>}
    {loading && <section className="progress card"><div className="row"><strong>Scanning {root}</strong><RefreshCw className="spin" size={17}/></div><div className="track"><div className="indeterminate"/></div><p className="muted small">{job?.progress?.current_path || 'Preparing scan…'}</p><div className="stats"><span>{(job?.progress?.files_scanned ?? 0).toLocaleString()} files</span><span>{(job?.progress?.folders_scanned ?? 0).toLocaleString()} folders</span><span>{pretty(job?.progress?.bytes_scanned ?? 0)} scanned</span></div></section>}

    {result && <><section className="summaryGrid">
      <div className="metric card"><span>Total scanned</span><strong>{gb(result.total_bytes)}</strong><small>Logical file sizes</small></div>
      <div className="metric card"><span>Files scanned</span><strong>{result.file_count.toLocaleString()}</strong><small>Regular files</small></div>
      <div className="metric card"><span>Folders scanned</span><strong>{result.folder_count.toLocaleString()}</strong><small>Directories</small></div>
      <div className="metric card"><span>Scan duration</span><strong>{(result.duration_ms / 1000).toFixed(1)}s</strong><small>{result.skipped_entries} skipped entries</small></div>
    </section>
    {!result.complete && <div className="notice">Some entries could not be read. The totals may be incomplete.</div>}
    <section className="contentGrid">
      <div className="card panel"><div className="panelHead"><div><h2><File size={18}/> Largest files</h2><p className="muted small">Top files found during this scan</p></div><div className="search"><Search size={15}/><input value={query} onChange={e => setQuery(e.target.value)} placeholder="Filter files"/></div></div>
        <div className="tableWrap"><table><thead><tr><th>File</th><th>Size</th></tr></thead><tbody>{files.map(f=><tr key={f.path}><td><div className="fileName">{f.name}</div><div className="path">{f.path}</div></td><td className="size">{pretty(f.size)}</td></tr>)}</tbody></table>{files.length===0 && <p className="empty">No matching files.</p>}</div>
      </div>
      <div className="card panel"><div className="panelHead"><div><h2><Folder size={18}/> Largest folders</h2><p className="muted small">Recursive folder sizes</p></div></div>
        <div className="folderList">{folders.map(f=><div className="folderItem" key={f.path}><div className="folderTitle"><Folder size={16}/><span>{f.name || f.path}</span></div><strong>{pretty(f.size)}</strong><div className="path">{f.path}</div></div>)}</div>
      </div>
    </section></>}
    {!result && !loading && !error && <section className="emptyState card"><div className="emptyIcon"><HardDrive size={28}/></div><h2>Ready to scan</h2><p className="muted">Choose a drive or folder above. Your scan results will appear here.</p></section>}
    <footer>Storage Analyzer · Runs locally on this computer · File deletion is not enabled in this starter.</footer>
  </main>
}
