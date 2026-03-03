'use client'

import { useId, useRef } from 'react'
import { surface } from './data.mjs'
import { Icon } from './icon'
import { useScroll } from './use-scene'

const wave = [3, 6, 11, 7, 14, 20, 12, 8, 16, 22, 15, 9, 13, 18, 10, 6, 12, 17, 9, 5, 8, 4]

// One day. Each record first looks like the app it comes from, then takes its place in time.
// x, y, z say where it floats before that: shares of the stage, and size.
const day = [
  { at: '06:52', id: 'health', line: 'Slept 6 h 10 min', x: -.36, y: -.40, z: .98, turn: -5, face: <div className="f-health"><small>Time asleep</small><strong>6<i>h</i> 10<i>min</i></strong><div>{[70, 44, 82, 58, 90, 66, 52].map((h, i) => <span key={i} style={{ height: `${h}%` }} />)}</div></div> },
  { at: '07:30', id: 'reminders', line: 'Passport, charger, blue folder', x: .32, y: -.34, z: .88, turn: 4, face: <div className="f-tasks"><span className="done">Passport</span><span className="done">Charger</span><span>Blue folder</span></div> },
  { at: '08:05', id: 'gmail', line: 'Boarding pass, QT 418', x: .02, y: -.36, z: 1.06, turn: -2, face: <div className="f-mail"><b>Quill Air</b><time>08:05</time><strong>Your boarding pass, QT 418</strong><span>Gate B12, seat 14A. Boarding starts at…</span></div> },
  { at: '11:20', id: 'claude', line: 'Packing for three days of rain', x: .35, y: -.02, z: .92, turn: 6, face: <div className="f-prompt">What do I pack for three days of rain in Lisbon?</div> },
  { at: '14:05', id: 'calendar', line: 'Land in Lisbon', x: -.38, y: .27, z: 1.04, turn: 3, face: <div className="f-event"><b>Land in Lisbon</b><span>14:05 to 14:35</span></div> },
  { at: '14:31', id: 'telegram', line: 'Mina: I’m at arrivals, white Fiat', x: .10, y: -.06, z: 1.3, turn: -3, face: <div className="f-chat">I’m at arrivals, white Fiat<time>14:31</time></div> },
  { at: '15:10', id: 'notes', line: 'Door code 4471, third floor', x: -.14, y: .36, z: 1.04, turn: -6, face: <div className="f-note"><b>Lisbon flat</b><span>Door code 4471</span><span>Third floor, left</span></div> },
  { at: '17:48', id: 'instagram', line: 'Sunset at the lighthouse', x: .36, y: .22, z: 1.08, turn: 5, face: <div className="f-photo"><Coast /></div> },
  { at: '19:30', id: 'whatsapp', line: 'Table for four, under Mina', x: .10, y: .14, z: 1.06, turn: 2, face: <div className="f-chat green">Table for four, under Mina<time>19:02</time></div> },
  { at: '23:04', id: 'memos', line: 'Street musician, 1:12', x: .14, y: .40, z: 1, turn: -4, face: <div className="f-memo"><b>Street musician</b><div>{wave.map((h, i) => <span key={i} style={{ height: h }} />)}</div><time>1:12</time></div> },
]

export function Coast() {
  const dusk = useId()
  return <svg viewBox="0 0 320 200" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
    <defs><linearGradient id={dusk} x2="0" y2="1"><stop stopColor="#24335f" /><stop offset=".5" stopColor="#b4688a" /><stop offset=".72" stopColor="#ffb36b" /></linearGradient></defs>
    <path fill={`url(#${dusk})`} d="M0 0h320v200H0z" /><circle cx="216" cy="126" r="17" fill="#ffe3b0" />
    <path fill="#27365d" d="M0 140h320v60H0z" /><path stroke="#ffcf94" strokeWidth="2" opacity=".6" d="M190 148h52M200 156h34M208 165h20" />
    <path fill="#101528" d="M0 122c30-8 58-6 82 8 24 14 40 16 58 28 14 10 30 22 40 42H0z" /><path fill="#f4efe6" d="m62 118 4-58h16l4 62z" /><path fill="#d8553f" d="m65 84 1-12h16l1 12zM64 104l-1 12h22l-1-12z" /><path fill="#101528" d="M63 48h22v12H63z" /><path fill="#ffe08a" d="M68 48h12v10H68z" /><path fill="#101528" d="m62 48 12-11 12 11z" /><path fill="#ffe08a" opacity=".28" d="m80 50 240-34v52L80 56z" />
  </svg>
}

const ease = t => t < .5 ? 4 * t ** 3 : 1 - (-2 * t + 2) ** 3 / 2

export function Day() {
  const root = useRef(null), stage = useRef(null)
  useScroll(root, (box, height) => {
    const p = Math.min(1, Math.max(0, -box.top / (box.height - height)))
    stage.current.style.setProperty('--w', `${stage.current.clientWidth}px`)
    stage.current.style.setProperty('--h', `${stage.current.clientHeight}px`)
    stage.current.style.setProperty('--p', p)
    stage.current.querySelectorAll('.piece').forEach((piece, i) => {
      piece.style.setProperty('--q', ease(Math.min(1, Math.max(0, (p - .14 - i * .035) / .36))))
    })
  })

  return <section className="day" ref={root}>
    <div className="day-stage" ref={stage}>
      <header>
        <h2><span>Your day lives in ten apps.</span> Read it as one.</h2>
        <p>What happened, when, and who was there. Sorted by time, whichever app it came from.</p>
      </header>
      <div className="line">
        <h3>Thursday, May 14</h3>
        <ol>{day.map(({ at, id, line, x, y, z, turn, face }, i) => <li className="piece" key={id} style={{ '--c': surface[id].color, '--x': x, '--y': y, '--z': z, '--turn': `${turn}deg`, '--i': i }}>
          <div className="face" aria-hidden="true">{face}</div>
          <div className="row"><time>{at}</time><Icon id={id} size={18} /><span>{line}</span><small>{surface[id].name}</small></div>
        </li>)}</ol>
      </div>
    </div>
  </section>
}
