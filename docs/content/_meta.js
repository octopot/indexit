export default {
  '*': { theme: { timestamp: false } },
  index: {
    title: 'Home', type: 'page', display: 'hidden',
    theme: { layout: 'full', sidebar: false, toc: false, breadcrumb: false, pagination: false, copyPage: false },
  },
  documentation: { title: 'Docs', type: 'page', href: '/quick-start/' },
  releases: { title: 'Releases', type: 'page', href: '/changelog/' },
  forAgents: { title: 'For agents', type: 'page', href: '/guide/agents/' },
  'quick-start': 'Quick start',
  guide: { title: 'Documentation', display: 'children' },
  releaseHistory: { title: 'Changelog', type: 'separator' },
  changelog: { title: 'Changelog', display: 'children', theme: { pagination: false } },
}
