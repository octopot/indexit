import { Footer, Layout, Navbar } from 'nextra-theme-docs'
import { Head } from 'nextra/components'
import { getPageMap } from 'nextra/page-map'
import localFont from 'next/font/local'
import 'nextra-theme-docs/style.css'
import './globals.css'
import { Wordmark } from '../components/brand'
import { siteUrl } from '../site.mjs'
import { groupReleases } from '../navigation.mjs'

const sans = localFont({ src: '../node_modules/@fontsource-variable/mona-sans/files/mona-sans-latin-wght-normal.woff2', weight: '200 900', variable: '--font-sans' })
const mono = localFont({ src: '../node_modules/@fontsource-variable/geist-mono/files/geist-mono-latin-wght-normal.woff2', weight: '100 900', variable: '--font-mono', preload: false })

export const metadata = {
  title: { default: 'indexit: Your life is in the clouds. Bring it home.', template: '%s · indexit' },
  description: 'Bring your messages, notes, tasks and recordings together on your own computer.',
  metadataBase: new URL(siteUrl),
  icons: { icon: `${process.env.BASE_PATH || ''}/icon.svg` },
}

function withExportLinks(items) {
  return items.map(item => ({
    ...item,
    ...('frontMatter' in item && { href: item.href || `${item.route.replace(/\/$/, '')}/` }),
    ...(item.children && { children: withExportLinks(item.children) }),
  }))
}

export default async function RootLayout({ children }) {
  return (
    <html lang="en" dir="ltr" className={`${sans.variable} ${mono.variable}`} suppressHydrationWarning>
      <Head color={{ hue: 226, saturation: { light: 74, dark: 100 }, lightness: { light: 46, dark: 78 } }} backgroundColor={{ light: 'rgb(255, 255, 255)', dark: 'rgb(8, 9, 11)' }}>
        <link rel="describedby" type="text/plain" href={`${siteUrl}llms.txt`} />
      </Head>
      <body>
        <Layout
          navbar={<Navbar logo={<Wordmark />} projectLink="https://github.com/octopot/indexit" />}
          pageMap={withExportLinks(groupReleases(await getPageMap()))}
          docsRepositoryBase="https://github.com/octopot/indexit/tree/main/docs"
          footer={<Footer><div className="site-footer">
            <p className="footer-word"><Wordmark /></p>
            <p><a href={`${siteUrl}llms.txt`}>llms.txt</a> <a href={`${siteUrl}feed.xml`}>Release feed</a> <a href="https://github.com/octopot/indexit">GitHub</a></p>
            <p>MIT © {new Date().getFullYear()} <a href="https://www.octolab.org">OctoLab</a></p>
          </div></Footer>}
          search={null}
          copyPageButton={false}
          feedback={{ content: 'Something unclear?', link: 'https://github.com/octopot/indexit/issues/new' }}
          nextThemes={{ defaultTheme: 'system' }}
        >
          {children}
        </Layout>
      </body>
    </html>
  )
}
