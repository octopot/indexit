'use client'

import { useEffect, useState } from 'react'

export const isStill = () => matchMedia('(prefers-reduced-motion: reduce)').matches

// Runs `enter` when the element comes into view and the function it returns when it leaves.
export function useVisible(ref, enter, deps = []) {
  useEffect(() => {
    let leave
    const watch = new IntersectionObserver(([entry]) => {
      if (entry.isIntersecting) leave ??= enter() || (() => {})
      else { leave?.(); leave = undefined }
    }, { threshold: 0 })
    watch.observe(ref.current)
    return () => { watch.disconnect(); leave?.() }
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps)
}

// Calls `move` with the position of the element on every scroll frame while it is in view.
export function useScroll(ref, move) {
  useVisible(ref, () => {
    if (isStill()) return
    let frame = 0
    const read = () => { frame = 0; if (ref.current) move(ref.current.getBoundingClientRect(), innerHeight) }
    const ask = () => { frame ||= requestAnimationFrame(read) }
    read()
    addEventListener('scroll', ask, { passive: true })
    addEventListener('resize', ask)
    return () => { cancelAnimationFrame(frame); removeEventListener('scroll', ask); removeEventListener('resize', ask) }
  })
}

export function useStill() {
  const [still, setStill] = useState(false)
  useEffect(() => {
    const query = matchMedia('(prefers-reduced-motion: reduce)')
    const read = () => setStill(query.matches)
    read(); query.addEventListener('change', read)
    return () => query.removeEventListener('change', read)
  }, [])
  return still
}
