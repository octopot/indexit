'use client'

import { useEffect, useImperativeHandle, useRef } from 'react'
import { createStorm } from './storm.mjs'
import { isStill, useVisible } from './use-scene'

// The two canvases of the storm. It rests while it is out of view and draws one
// frame when the system asks for reduced motion.
export function Sky({ ref, ...look }) {
  const sky = useRef(null), sheet = useRef(null), storm = useRef(null)
  useImperativeHandle(ref, () => ({
    look: (x, y) => storm.current?.look(x, y),
    strike: (...at) => { if (!isStill()) storm.current?.strike(...at) },
  }), [])

  useEffect(() => {
    const watch = new ResizeObserver(() => { isStill() ? storm.current?.still() : storm.current?.resize() })
    watch.observe(sky.current)
    return () => { watch.disconnect(); storm.current?.destroy(); storm.current = null }
  }, [])

  useVisible(sky, () => {
    try { storm.current ??= createStorm(sky.current, sheet.current, look) } catch { return }
    if (!storm.current) return
    if (isStill()) return storm.current.still()
    storm.current.resize(); storm.current.start()
    return () => storm.current?.stop()
  })

  return <div className="sky" aria-hidden="true"><canvas ref={sky} /><canvas ref={sheet} /></div>
}
