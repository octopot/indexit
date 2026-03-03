import releases from './content/changelog/_meta.js'

// The newest stable note in the changelog is the current release: the home
// page, the social preview and the files for agents all read it from here.
const tag = Object.keys(releases).find(name => /^v\d+\.\d+\.\d+$/.test(name))
const label = typeof releases[tag] === 'string' ? releases[tag] : releases[tag].title

export const latest = { tag, version: tag.slice(1), slogan: label.replace(/^\S+\s+—\s+/, '') }
