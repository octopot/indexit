'use client'

import Link from 'next/link'
import { statusLabel, surfaces } from './data.mjs'
import { Icon } from './icon'

export function Sources() {
  // The light under the pointer passes over the borders of every tile near it.
  function shine(event) {
    for (const tile of event.currentTarget.children) {
      const box = tile.getBoundingClientRect()
      tile.style.setProperty('--mx', `${event.clientX - box.left}px`); tile.style.setProperty('--my', `${event.clientY - box.top}px`)
    }
  }
  return <section className="sources" id="sources">
    <header>
      <h2><span>Every place that keeps a trace of you.</span> One way out of all of them.</h2>
      <p>Each source becomes the same thing: files you can search, move and read. Connect the ones that work today and add the rest as they arrive.</p>
    </header>
    <ul className="tiles" onPointerMove={shine}>
      {surfaces.map(it => <li key={it.id} className={it.status} style={{ '--c': it.color }}>
        <Link href={it.href}><Icon id={it.id} size={26} /><b>{it.name}</b><span>{it.holds}</span><small>{it.status === 'planned' ? 'Planned. Ask for it' : statusLabel[it.status]}</small></Link>
      </li>)}
    </ul>
  </section>
}
