'use client'

import Link from 'next/link'
import { useRef, useState } from 'react'
import { Coast } from './day'
import { useVisible, isStill } from './use-scene'

export function Keep() {
  const root = useRef(null), warp = useRef(null), noise = useRef(null), frame = useRef(0)
  const [gone, setGone] = useState(false)

  function dissolve(out) {
    cancelAnimationFrame(frame.current)
    setGone(out)
    const post = root.current.querySelector('.post')
    if (isStill()) { post.style.opacity = out ? 0 : 1; return }
    const from = performance.now(), length = out ? 1500 : 700
    const step = now => {
      const t = Math.min(1, (now - from) / length), k = out ? t : 1 - t
      warp.current.setAttribute('scale', k * k * 340)
      noise.current.setAttribute('baseFrequency', `${.012 + k * .03} ${.02 + k * .05}`)
      post.style.filter = k ? 'url(#dissolve)' : 'none'
      post.style.opacity = Math.max(0, 1 - Math.max(0, k - .25) / .75)
      post.style.transform = `translateY(${-k * k * 46}px)`
      if (t < 1) frame.current = requestAnimationFrame(step)
    }
    frame.current = requestAnimationFrame(step)
  }

  // It happens by itself the first time you see it.
  const told = useRef(false)
  useVisible(root, () => {
    if (told.current || isStill()) return
    const wait = setTimeout(() => { told.current = true; dissolve(true) }, 2600)
    return () => clearTimeout(wait)
  })

  return <section className="keep">
    <svg width="0" height="0" aria-hidden="true"><filter id="dissolve" x="-60%" y="-60%" width="220%" height="220%">
      <feTurbulence ref={noise} type="fractalNoise" baseFrequency=".012 .02" numOctaves="3" seed="4" result="n" />
      <feDisplacementMap ref={warp} in="SourceGraphic" in2="n" scale="0" xChannelSelector="R" yChannelSelector="G" />
    </filter></svg>
    <header>
      <h2><span>Channels close. Accounts get locked.</span> Your copy stays.</h2>
      <p>What you save is a file on your disk, with its text, its photographs and its date. Open it in any editor, ten years from now.</p>
    </header>
    <div className="keep-pair" ref={root}>
      <figure className="app">
        <figcaption>In the app</figcaption>
        <div className="app-window">
          <div className="gone" aria-hidden={!gone}>This message was deleted</div>
          <div className="post" aria-hidden={gone}><Coast /><p>The lighthouse on the north pier is open tonight. Follow the blue trail.<time>20:14</time></p></div>
        </div>
        <button type="button" className="quiet" onClick={() => { told.current = true; dissolve(!gone) }}>{gone ? 'Post it again' : 'Delete it'}</button>
      </figure>
      <figure className="disk">
        <figcaption>On your disk</figcaption>
        <div className="file">
          <div className="file-name">north-pier.md</div>
          <div className="file-body">
            <pre>{`---
source: telegram
date: 2026-05-14T20:14:00Z
---`}</pre>
            <Coast />
            <p>The lighthouse on the north pier is open tonight. Follow the blue trail.</p>
          </div>
        </div>
        <Link className="go" href="/guide/telegram/local-images/">Keep a Telegram post with its photos</Link>
      </figure>
    </div>
  </section>
}
