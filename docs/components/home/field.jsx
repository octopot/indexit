'use client'

import { useEffect, useRef, useState } from 'react'
import { CopyButton } from '../copy-button'
import { sliceCommand, surface, surfaces } from './data.mjs'
import { Icon } from './icon'
import { useStill, useVisible } from './use-scene'

// Which apps each slice draws on, and how much of them.
const slices = [
  { name: 'The Lisbon trip', from: { telegram: 90, gmail: 60, notes: 34, calendar: 28, whatsapp: 46, instagram: 70, claude: 22, memos: 12 } },
  { name: 'One client', from: { gmail: 80, outlook: 110, notion: 90, drive: 64, calendar: 40, telegram: 46, memos: 26 } },
  { name: 'My health', from: { health: 240, calendar: 40, reminders: 36, notes: 30, claude: 18 } },
]
const share = [30, 34, 14, 17, 26, 19, 40, 22, 20, 9, 25, 24, 11, 31, 16, 21]
const total = slices.map(({ from }) => Object.values(from).reduce((sum, n) => sum + n, 0))

export function Field() {
  const canvas = useRef(null), choice = useRef(0), wake = useRef(() => {})
  const [chosen, setChosen] = useState(0)
  const still = useStill()

  useEffect(() => { choice.current = chosen; wake.current() }, [chosen])

  useVisible(canvas, () => {
    const pen = canvas.current.getContext('2d'), base = document.createElement('canvas')
    let width, height, step, dots, movers = [], pointer = { x: -1e4, y: -1e4 }, shown = -1, since = 0, frame = 0

    // Every app is a column of dots, one dot per few hundred records.
    function build() {
      width = canvas.current.clientWidth; height = canvas.current.clientHeight
      const dpr = Math.min(2, devicePixelRatio || 1)
      canvas.current.width = base.width = width * dpr; canvas.current.height = base.height = height * dpr
      pen.setTransform(dpr, 0, 0, dpr, 0, 0)
      const wide = width / surfaces.length, across = width > 700 ? 9 : 4
      step = wide * .84 / across
      dots = surfaces.map((it, column) => Array.from({ length: Math.min(share[column], Math.floor(height * (width > 900 ? .30 : .36) / step)) * across }, (_, i) => ({
        x: column * wide + wide * .08 + (i % across + .5) * step, y: height - (Math.floor(i / across) + .5) * step,
      })))
      const ink = base.getContext('2d')
      ink.setTransform(dpr, 0, 0, dpr, 0, 0)
      dots.forEach((list, column) => { ink.fillStyle = surfaces[column].color; ink.globalAlpha = .30; for (const dot of list) ink.fillRect(dot.x - step * .3, dot.y - step * .3, step * .6, step * .6) })
      shown = -1
    }

    // Copies of the chosen dots rise and gather, coloured by the app they came from.
    function gather(now) {
      const { from } = slices[choice.current], wideEnough = width > 900, cy = height * (wideEnough ? .36 : .27), cx = width * (wideEnough ? .76 : .5)
      const next = [], count = total[choice.current], reach = Math.min(height * (wideEnough ? .29 : .23), width * .36)
      const picked = surfaces.flatMap((it, column) => Array.from({ length: from[it.id] || 0 }, (_, i) => ({ color: it.color, home: dots[column][(i * 37 + 11) % dots[column].length] })))
      picked.forEach((dot, i) => {
        // Sunflower order, turned so that the colours of one app stay near each other.
        const k = (i * 0.618034) % 1 * count | 0, angle = k * 2.399963, r = Math.sqrt((k + .5) / count) * reach
        next.push({ ...dot, tx: cx + Math.cos(angle) * r, ty: cy + Math.sin(angle) * r, wait: (dot.home.x / width) * 420 + (i % 17) * 16, size: Math.max(2.2, reach / Math.sqrt(count) * .92) })
      })
      movers = [...movers.filter(dot => !dot.leaving).map(dot => ({ ...dot, leaving: now })), ...next]
      since = now; shown = choice.current
    }

    function draw(now) {
      if (!since || shown !== choice.current) gather(now)
      pen.clearRect(0, 0, width, height)
      pen.drawImage(base, 0, 0, width, height)
      movers = movers.filter(dot => !dot.leaving || now - dot.leaving < 700)
      for (const dot of movers) {
        if (dot.leaving) {
          const t = (now - dot.leaving) / 700
          pen.globalAlpha = (1 - t) ** 2; pen.fillStyle = dot.color
          pen.fillRect(dot.tx - dot.size / 2, dot.ty - dot.size / 2 - t * 60, dot.size, dot.size)
          continue
        }
        const t = still ? 1 : Math.min(1, Math.max(0, (now - since - 200 - dot.wait) / 1100)), e = 1 - (1 - t) ** 4
        const breath = still ? 0 : Math.sin(now / 1400 + dot.tx * .03) * 1.4 * e
        // Straight up first, then to the side.
        let x = dot.home.x + (dot.tx - dot.home.x) * e ** 2, y = dot.home.y + (dot.ty - dot.home.y) * e + breath
        // The dots make way for the pointer.
        const dx = x - pointer.x, dy = y - pointer.y, near = Math.hypot(dx, dy) || 1, push = Math.max(0, 1 - near / 90) ** 2 * 46
        dot.px = (dot.px || 0) + (dx / near * push - (dot.px || 0)) * .16; dot.py = (dot.py || 0) + (dy / near * push - (dot.py || 0)) * .16
        x += dot.px; y += dot.py
        const size = step * .6 + (dot.size - step * .6) * e
        pen.globalAlpha = 1; pen.fillStyle = dot.color
        pen.fillRect(x - size / 2, y - size / 2, size, size)
      }
      pen.globalAlpha = 1
    }

    const point = event => { const box = canvas.current.getBoundingClientRect(); pointer = { x: event.clientX - box.left, y: event.clientY - box.top } }
    const loop = now => { draw(now); if (!still) frame = requestAnimationFrame(loop) }
    const refresh = () => { build(); since = 0; if (still) draw(performance.now()) }
    wake.current = () => { if (still) { movers = []; draw(performance.now()) } }
    refresh(); if (!still) frame = requestAnimationFrame(loop)
    const watch = new ResizeObserver(() => { if (canvas.current.clientWidth !== width) refresh() })
    watch.observe(canvas.current)
    if (!still) addEventListener('pointermove', point, { passive: true })
    return () => { removeEventListener('pointermove', point); cancelAnimationFrame(frame); watch.disconnect(); wake.current = () => {} }
  }, [still])

  const apps = Object.keys(slices[chosen].from)
  return <section className="field">
    <div className="field-stage">
    <header>
      <h2><span>Give your agent the trip.</span> Keep the rest of your life.</h2>
      <p>An assistant inside one company sees what that company holds. Yours can read across all of them, and only what you hand over.</p>
    </header>
    <div className="slices" role="group" aria-label="What to hand over">
      {slices.map(({ name }, i) => <button type="button" key={name} aria-pressed={i === chosen} onClick={() => setChosen(i)}>{name}</button>)}
    </div>
    <div className="field-canvas"><canvas ref={canvas} aria-hidden="true" />
      <ul aria-hidden="true">{surfaces.map(it => <li key={it.id} className={slices[chosen].from[it.id] ? 'is-lit' : ''} style={{ '--c': it.color }}><Icon id={it.id} size={16} /></li>)}</ul>
    </div></div>
    <p className="field-note" role="status"><b>{slices[chosen].name}</b> gathers {total[chosen]} sample records from {apps.length} apps: {apps.map(id => surface[id].name).join(', ')}.</p>
    <div className="field-try">
      <p>Try it on sample notes. This saves one folder for your agent and leaves the others alone.</p>
      <div className="command"><code>{sliceCommand}</code><CopyButton text={sliceCommand} what="the export command" /></div>
    </div>
  </section>
}
