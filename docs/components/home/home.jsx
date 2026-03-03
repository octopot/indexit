import { latest } from '../../release.mjs'
import { siteUrl } from '../../site.mjs'
import { Day } from './day'
import { Field } from './field'
import { Hero } from './hero'
import './home.css'
import { Keep } from './keep'
import { Sources } from './sources'
import { Start } from './start'
import { Words } from './words'

export function Home() {
  return <div className="home">
    <noscript><style>{'.home .day, .home .day-stage, .home .field-stage { height: auto; min-height: 0; } .home .day-stage { position: static; padding: 80px 0; } .home :is(.field-canvas, .slices, .field-note, .stories, .copy, .quiet) { display: none; }'}</style></noscript>
    <Hero /><Words /><Day /><Field /><Keep /><Sources /><Start siteUrl={siteUrl} release={latest} />
  </div>
}
