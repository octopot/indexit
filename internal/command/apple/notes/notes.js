// JXA. Read the flat folder collection. A folder may also occur under its parent.
function catalog(app) {
    const check = (a, b) => {
        if (JSON.stringify(a) !== JSON.stringify(b)) throw Error("changed")
    }
    const accounts = app.accounts
    const accountIDs = accounts.id()
    const names = accounts.name()
    check(accountIDs.length, names.length)
    const groups = accountIDs.map((id, i) => ({id, name: names[i]}))

    const folders = app.folders
    const ids = folders.id()
    const titles = folders.name()
    // Notes can return null IDs for notes.container.id(). Resolve each reference.
    const containers = collection => collection.container().map(parent => parent.id())
    const parents = containers(folders)
    check(ids.length, titles.length)
    check(ids.length, parents.length)
    ids.forEach((id, i) => groups.push({id, name: titles[i], parent: parents[i]}))

    const notes = app.notes
    const keys = notes.id()
    let rows = []
    if (keys.length) {
        const locations = containers(notes)
        const locked = notes.passwordProtected()
        check(keys.length, locations.length)
        check(keys.length, locked.length)
        // A missing protection flag must never authorize a title or body read.
        if (keys.some((_, i) => typeof locked[i] !== "boolean")) throw Error("changed")
        const created = notes.creationDate()
        const modified = notes.modificationDate()
        const shared = notes.shared()
        const titlesByIndex = locked.some(Boolean) ? null : notes.name()
        if (titlesByIndex) check(keys.length, titlesByIndex.length)
        for (const column of [created, modified, shared]) {
            check(keys.length, column.length)
        }
        rows = keys.map((id, i) => ({
            id, folder_id: locations[i],
            title: locked[i] ? "" : (titlesByIndex ? titlesByIndex[i] : notes.byId(id).name()),
            created: created[i].toISOString(), modified: modified[i].toISOString(),
            locked: locked[i], shared: shared[i]
        }))
        check(locations, containers(notes))
        check(locked, notes.passwordProtected())
        check(modified, notes.modificationDate())
    }
    // Bulk property reads are positional. A move or rename can leave IDs intact.
    check(keys, notes.id())
    check(parents, containers(folders))
    check(titles, folders.name())
    check(ids, folders.id())
    check(names, accounts.name())
    check(accountIDs, accounts.id())
    return {groups, notes: rows}
}

function read(argv) {
    const app = Application("Notes")
    if (!argv.length) return catalog(app)
    return argv.map(id => {
        const n = app.notes.byId(id)
        const snapshot = () => {
            if (n.passwordProtected() !== false) throw Error("changed")
            return {id: n.id(), folder: n.container().id(), modified: n.modificationDate().toISOString()}
        }
        const before = snapshot()
        const html = n.body(), text = n.plaintext()
        if (JSON.stringify(before) !== JSON.stringify(snapshot())) throw Error("changed")
        return Object.assign(before, {html, text})
    })
}
