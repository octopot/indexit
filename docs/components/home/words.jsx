'use client'

import { useRef } from 'react'
import { surface } from './data.mjs'
import { Icon } from './icon'
import { useScroll } from './use-scene'

const text = 'Your flight is in {gmail}. The door code is in {notes}. The friend picking you up is in {telegram}. How you slept is in {health}, and what you said about it is in {memos}. Every app knows a piece of you. You should have all of it.'

export function Words() {
  const root = useRef(null)
  useScroll(root, (box, height) => {
    const parts = root.current.children, at = (height * .86 - box.top) / (box.height + height * .30) * parts.length
    for (let i = 0; i < parts.length; i++) parts[i].style.setProperty('--on', Math.min(1, Math.max(.16, at - i)))
  })
  return <section className="words"><p ref={root}>
    {text.split(' ').map((word, i) => {
      const [, id, tail] = word.match(/^\{(\w+)\}(.*)$/) || []
      return <span key={i}>{id ? <><b style={{ '--c': surface[id].color }}><Icon id={id} />{surface[id].name.replace('Apple ', '')}</b>{tail}</> : word}{' '}</span>
    })}
  </p></section>
}
