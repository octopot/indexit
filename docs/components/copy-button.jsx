'use client'

import { useState } from 'react'

export function CopyButton({ text, what, label = 'Copy', className = '' }) {
  const [status, setStatus] = useState('')
  async function copy() {
    try {
      await navigator.clipboard.writeText(text)
      setStatus('Copied')
    } catch {
      setStatus('Select the text to copy it')
    }
    setTimeout(() => setStatus(''), 2500)
  }
  return <button type="button" className={`copy ${className}`} onClick={copy}>
    <span role="status">{status || label}{!status && what && <span className="sr-only"> {what}</span>}</span>
  </button>
}
