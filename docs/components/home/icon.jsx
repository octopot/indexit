import { icons } from './icons.mjs'

export function Icon({ id, size = 24 }) {
  return <svg className="icon" viewBox="0 0 24 24" width={size} height={size} aria-hidden="true"><path d={icons[id]} /></svg>
}
