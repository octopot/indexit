'use client'

import { useState } from 'react'
import { agentPrompt } from '../agent-prompt.mjs'

export function AgentSetup({ url }) {
  const [status, setStatus] = useState('')
  const prompt = agentPrompt(url)

  async function copy() {
    try {
      await navigator.clipboard.writeText(prompt)
      setStatus('Copied. Paste it into your agent.')
    } catch {
      setStatus('Select and copy the instruction above.')
    }
  }

  return (
    <div className="agent-setup">
      <p className="agent-prompt">{prompt}</p>
      <div className="agent-actions">
        <button type="button" className="button" onClick={copy}>Copy instruction</button>
        <a href={url}>Read the agent instructions</a>
      </div>
      <p className="agent-copy-status" role="status">{status}</p>
    </div>
  )
}
