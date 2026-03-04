import { generateStaticParamsFor, importPage } from 'nextra/pages'
import { useMDXComponents } from '../../mdx-components'
import { latest } from '../../release.mjs'
import { siteUrl } from '../../site.mjs'

export const generateStaticParams = generateStaticParamsFor('mdxPath')

const pathOf = mdxPath => mdxPath?.length ? `${mdxPath.join('/')}/` : ''

export async function generateMetadata({ params }) {
  const { mdxPath } = await params
  const page = await importPage(mdxPath)
  const { title, description } = page.metadata
  const path = pathOf(mdxPath)
  const url = `${siteUrl}${path}`
  const images = [{ url: `${siteUrl}thumb.png`, width: 1200, height: 630, alt: 'Lightning in dark clouds. Your life is in the clouds. Bring it home with indexit.' }]
  return {
    ...page.metadata,
    ...(!path && { title: { absolute: 'indexit: your data from every app, on your own computer' } }),
    alternates: {
      canonical: url,
      types: {
        'text/markdown': `${url}index.md`,
        'application/json': `${url}index.json`,
        'application/rss+xml': `${siteUrl}feed.xml`,
      },
    },
    openGraph: { title, description, url, siteName: 'indexit', type: 'website', images },
    twitter: { card: 'summary_large_image', title, description, images },
  }
}

function structuredData(path, { title, description, date }) {
  const app = {
    '@type': 'SoftwareApplication', '@id': `${siteUrl}#indexit`, name: 'indexit', url: siteUrl,
    image: `${siteUrl}thumb.png`, applicationCategory: 'UtilitiesApplication', operatingSystem: 'macOS, Linux', softwareVersion: latest.version,
    license: 'https://opensource.org/license/mit', offers: { '@type': 'Offer', price: 0, priceCurrency: 'USD' },
    downloadUrl: `https://github.com/octopot/indexit/releases/tag/${latest.tag}`,
    author: { '@type': 'Organization', name: 'OctoLab', url: 'https://www.octolab.org' },
    sameAs: ['https://github.com/octopot/indexit'],
  }
  if (!path) return { '@context': 'https://schema.org', ...app, description }
  const section = path.startsWith('changelog/') ? ['Releases', 'changelog/'] : ['Docs', 'quick-start/']
  const crumbs = [['indexit', ''], section, ...(path === section[1] ? [] : [[title, path]])]
  return {
    '@context': 'https://schema.org',
    '@graph': [
      { '@type': 'TechArticle', headline: title, description, url: `${siteUrl}${path}`, inLanguage: 'en', ...(date && { datePublished: date }), about: { '@id': app['@id'] } },
      app,
      { '@type': 'BreadcrumbList', itemListElement: crumbs.map(([name, item], i) => ({ '@type': 'ListItem', position: i + 1, name, item: `${siteUrl}${item}` })) },
    ],
  }
}

const { wrapper: Wrapper, h1: H1 } = useMDXComponents()

export default async function Page({ params }) {
  const resolvedParams = await params
  const { default: Content, toc, metadata, sourceCode } = await importPage(resolvedParams.mdxPath)
  const path = pathOf(resolvedParams.mdxPath)

  return (
    <Wrapper toc={toc} metadata={metadata} sourceCode={sourceCode}>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(structuredData(path, metadata)).replace(/</g, '\\u003c') }} />
      <Content params={resolvedParams} components={{
        h1: props => <div className="page-head">
          <H1 {...props} />
          <p>{metadata.description}</p>
          <p className="page-formats">{metadata.date && <time dateTime={metadata.date}>{new Date(metadata.date).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' })}</time>}<a href={`${siteUrl}${path}index.md`}>Markdown</a><a href={`${siteUrl}${path}index.json`}>JSON</a></p>
        </div>,
      }} />
    </Wrapper>
  )
}
