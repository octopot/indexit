import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import { ImageResponse } from 'next/og'
import { bolt } from '../../components/brand'
import { latest } from '../../release.mjs'

export const dynamic = 'force-static'

const file = name => readFile(join(process.cwd(), 'app/og.png', name))

export async function GET() {
  const sky = `data:image/jpeg;base64,${(await file('sky.jpg')).toString('base64')}`
  const line = { display: 'flex', fontSize: 96, lineHeight: 1, letterSpacing: '-0.05em', whiteSpace: 'nowrap' }
  return new ImageResponse(
    <div style={{ width: '100%', height: '100%', display: 'flex', flexDirection: 'column', justifyContent: 'space-between', background: '#08090b', color: '#f6f7f9', padding: '64px 72px', fontFamily: 'Mona Sans' }}>
      <img src={sky} width={1200} height={630} style={{ position: 'absolute', top: 0, left: 0 }} />
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', fontSize: 34 }}>
        <div style={{ display: 'flex', alignItems: 'center', letterSpacing: '-0.04em' }}>
          <svg width="46" height="46" viewBox="0 0 64 64" style={{ marginRight: 8 }}><circle cx="41" cy="10" r="7.5" fill="#ffb067" /><path d={bolt} fill="#f6f7f9" /></svg>
          indexit
        </div>
        <div style={{ display: 'flex', fontSize: 28, color: '#c5cad5' }}>{latest.tag}</div>
      </div>
      <div style={{ display: 'flex', flexDirection: 'column' }}>
        <div style={{ ...line, color: '#b9bfcd' }}>Your life is in the clouds.</div>
        <div style={{ ...line, marginTop: 10 }}>Bring it home.</div>
      </div>
    </div>,
    { width: 1200, height: 630, fonts: [{ name: 'Mona Sans', data: await file('mona-sans-500.woff'), weight: 500 }] },
  )
}
