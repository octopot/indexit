'use client'

import Link from 'next/link'
import { useRef } from 'react'
import { agentPrompt } from '../../agent-prompt.mjs'
import { CopyButton } from '../copy-button'
import { install } from './data.mjs'
import { Sky } from './sky'

export function Start({ siteUrl, release }) {
  const root = useRef(null), sky = useRef(null)
  const prompt = agentPrompt(`${siteUrl}quick-start.md`)
  return <section className="start" id="start" ref={root}
    onPointerMove={event => { const box = root.current.getBoundingClientRect(); sky.current?.look(event.clientX - box.left, event.clientY - box.top) }}>
    <Sky ref={sky} floorAt={-.4} warm />
    <h2>Start with one app tonight.</h2>
    <div className="ways">
      <div>
        <h3>Ask your agent</h3>
        <p className="prompt">{prompt}</p>
        <CopyButton className="solid" text={prompt} label="Copy for your agent" />
      </div>
      <div>
        <h3>Or do it yourself</h3>
        <pre className="steps"><code>{install}{'\n'}indexit tui apple notes --demo</code></pre>
        <div className="ways-row"><CopyButton className="solid" text={`${install}\nindexit tui apple notes --demo`} what="the commands" label="Copy both" /><Link className="go" href="/quick-start/">Quick start</Link></div>
      </div>
    </div>
    <dl className="facts">
      <div><dt>Runs on your computer</dt><dd>indexit has no cloud and no accounts of its own. It talks to the app you asked for and writes to your disk.</dd></div>
      <div><dt>Writes plain files</dt><dd>Markdown, JSON Lines and the original media. If you stop using indexit, they still open.</dd></div>
      <div><dt>Open source</dt><dd>MIT license, macOS and Linux. Latest release: <Link href={`/changelog/${release.tag}/`}>{release.tag}</Link>.</dd></div>
    </dl>
  </section>
}
