'use client'

import { useCallback, useEffect, useRef, useState } from 'react'
import { CopyButton } from '../copy-button'
import { install, stories, surface, surfaces } from './data.mjs'
import { Icon } from './icon'
import { Sky } from './sky'
import { useStill, useVisible } from './use-scene'

const light = hex => [1, 3, 5].map(at => parseInt(hex.slice(at, at + 2), 16) / 255)

export function Hero() {
  const root = useRef(null), sky = useRef(null), ground = useRef(null), ports = useRef({}), home = useRef(null)
  const [story, setStory] = useState(0)
  // How many parts of the answer have come down. The page without scripts shows them all.
  const [lit, setLit] = useState(4)
  const [playing, setPlaying] = useState(true)
  const [seen, setSeen] = useState(false)
  const [wires, setWires] = useState([])
  const still = useStill()
  const { ask, answer } = stories[story]

  const strike = useCallback(id => {
    const port = ports.current[id], box = root.current.getBoundingClientRect(), at = port.getBoundingClientRect()
    sky.current?.strike(at.left + at.width / 2 - box.left, at.top - box.top + 2, light(surface[id].color))
    port.classList.remove('is-hit'); void port.offsetWidth; port.classList.add('is-hit')
  }, [])

  useVisible(root, () => { setSeen(true); return () => setSeen(false) })

  useEffect(() => {
    if (still) { setLit(4); return }
    if (!seen || !playing) return
    const done = lit >= answer.length
    const wait = setTimeout(() => {
      if (done) { setLit(0); setStory(now => (now + 1) % stories.length); return }
      strike(answer[lit][0])
      setTimeout(() => setLit(now => Math.min(answer.length, now + 1)), 130)
    }, done ? 5200 : lit ? 1150 : 700)
    return () => clearTimeout(wait)
  }, [answer, lit, playing, seen, still, strike])

  // The first story plays from the start once the page is alive.
  useEffect(() => { if (!matchMedia('(prefers-reduced-motion: reduce)').matches) setLit(0) }, [])

  // Every wire ends at the same place: your computer.
  useEffect(() => {
    const measure = () => {
      const box = ground.current.getBoundingClientRect(), end = home.current.getBoundingClientRect()
      const tx = end.left + end.width / 2 - box.left, ty = end.top - box.top
      setWires(answer.map(([id], i) => {
        const port = ports.current[id].getBoundingClientRect(), x = port.left + port.width / 2 - box.left, y = port.bottom - box.top
        const to = tx + (i - 1.5) * 9
        return { id, d: `M${x} ${y}C${x} ${y + (ty - y) * .75} ${to} ${y + (ty - y) * .15} ${to} ${ty}` }
      }))
    }
    measure()
    const watch = new ResizeObserver(measure)
    watch.observe(ground.current)
    return () => watch.disconnect()
  }, [answer])

  function choose(index) { setStory(index); setLit(still ? 4 : 0) }

  return <section className="hero" ref={root}
    onPointerMove={event => { const box = root.current.getBoundingClientRect(); sky.current?.look(event.clientX - box.left, event.clientY - box.top) }}>
    <Sky ref={sky} floorAt={.2} />
    <div className="hero-words">
      <h1><span>Your life is in the clouds.</span> Bring it home.</h1>
      <p className="lead">Messages, mail, notes, photos and health records from every app you use, together on your own computer. Search them, keep them, and let your agent answer with the whole picture.</p>
      <div className="hero-actions">
        <div className="command"><code>{install}</code><CopyButton text={install} what="the install command" /></div>
        <a className="go" href="#start">Set it up with an agent</a>
      </div>
    </div>

    <div className="ground" ref={ground}>
      <ul className="ports" aria-label="Sources">
        {surfaces.map(it => <li key={it.id} className={answer.slice(0, lit).some(([id]) => id === it.id) ? 'is-lit' : ''} style={{ '--c': it.color }}>
          <button type="button" ref={node => { ports.current[it.id] = node }} onClick={() => strike(it.id)} aria-label={`${it.name}: ${it.holds}`}>
            <Icon id={it.id} /><span aria-hidden="true">{it.name}</span>
          </button>
        </li>)}
      </ul>
      <svg className="wires" aria-hidden="true">
        {wires.map(({ id, d }, i) => <path key={`${story}${id}`} d={d} pathLength="1" className={i < lit ? 'is-lit' : ''} style={{ '--c': surface[id].color }} />)}
      </svg>
      <div className="answer">
        <p className="home-pill" ref={home} style={{ '--c': lit ? surface[answer[lit - 1][0]].color : '#4b515e' }}><span key={`${story}${lit}`} />Your computer</p>
        <p className="question">{ask}</p>
        <p className="reply">
          {answer.map(([id, text], i) => <span key={`${story}${id}`} className={i < lit ? 'is-lit' : ''} style={{ '--c': surface[id].color }}>
            {text} <cite><Icon id={id} size={13} />{surface[id].name}</cite>{' '}
          </span>)}
        </p>
        <div className="stories">
          <div role="group" aria-label="Examples">
            {stories.map(({ name }, i) => <button type="button" key={name} aria-pressed={i === story} onClick={() => choose(i)}>{name}</button>)}
          </div>
          {!still && <button type="button" className="pause" onClick={() => setPlaying(now => !now)} aria-label={playing ? 'Pause the examples' : 'Play the examples'}>
            <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d={playing ? 'M4 3h3v10H4zM9 3h3v10H9z' : 'M4 2.500 13 8l-9 5.500z'} /></svg>
          </button>}
        </div>
        <p className="fine">An illustration of an agent reading your files. Telegram, Apple Notes, Reminders and Voice Memos work today. <a href="#sources">See what comes next</a></p>
      </div>
    </div>
  </section>
}
