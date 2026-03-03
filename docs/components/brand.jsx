// An i struck from the clouds: the stem is a bolt, the dot is the record it brings.
export const bolt = 'M37 23 20 45h11l-5 17 20-25H34l9-14z'

export function Mark({ className = 'mark' }) {
  return <svg className={className} viewBox="0 0 64 64" aria-hidden="true"><circle cx="41" cy="10" r="7.500" /><path d={bolt} /></svg>
}

export function Wordmark() {
  return <span className="wordmark"><Mark />indexit</span>
}
