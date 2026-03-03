// The dictionary exposes two independent due properties. Never obtain a
// calendar day by cutting a UTC timestamp: midnight can be the day before.
function day(d) {
    const pad = n => ("0" + n).slice(-2)
    return d && [d.getFullYear(), pad(d.getMonth()+1), pad(d.getDate())].join("-")
}
function check(a, b) {
    if (JSON.stringify(a) !== JSON.stringify(b)) throw Error("changed")
}
function columns(collection, keys) {
    const rows = collection.id().map(id => ({id}))
    if (!rows.length) return rows
    Object.keys(keys).forEach(key => {
        const values = key === "parent" ? collection.container.id() : collection[keys[key]]()
        if (values.length !== rows.length) throw Error("changed")
        rows.forEach((row,i) => { row[key] = values[i] })
    })
    return rows
}
// Fetch a single record in one properties event. A subtask with a
// reminder parent needs the full ancestry to resolve its list.
function single(app, id, lists) {
    const ref = app.reminders.byId(id)
    let p
    try { p = ref.properties() } catch (e) {
        if (e.errorNumber === -1728) return []
        throw e
    }
    check(p.id, id)
    const parent = p.container.id()
    if (!lists.some(list => list.id === parent)) return null
    if (p.completed == null || p.flagged == null || p.priority == null) throw Error("changed")
    return [{id, parent, title:p.name, body:p.body, completed:p.completed, flagged:p.flagged,
        priority:p.priority, due_at:p.dueDate, allday_due_date:day(p.alldayDueDate),
        remind_me_at:p.remindMeDate, completed_at:p.completionDate, created:p.creationDate,
        modified:p.modificationDate}]
}
function catalog(app, mode, id) {
    const accounts = columns(app.accounts, {name:"name"})
    const lists = columns(app.lists, {parent:"", name:"name", color:"color", emblem:"emblem"})
    let items = id ? single(app, id, lists) : null
    if (!items && mode !== "lists") {
        const fields = {modified:"modificationDate", parent:"", title:"name", completed:"completed",
            flagged:"flagged", priority:"priority", due_at:"dueDate", allday_due_date:"alldayDueDate",
            remind_me_at:"remindMeDate", completed_at:"completionDate", created:"creationDate"}
        if (mode === "full") fields.body = "body"
        const r = app.reminders
        items = columns(r, fields)
        items.forEach(item => {
            item.allday_due_date = day(item.allday_due_date)
            if (item.completed == null || item.flagged == null || item.priority == null) throw Error("changed")
        })
        if (items.length) {
            check(items.map(x => x.parent), r.container.id())
            check(items.map(x => x.modified), r.modificationDate())
        }
        check(items.map(x => x.id), r.id())
    }
    // A rename or a move need not change the IDs. Check the fields
    // used for selection again before releasing any records.
    if (lists.length) {
        check(lists.map(x => x.parent), app.lists.container.id())
        check(lists.map(x => x.name), app.lists.name())
    }
    if (accounts.length) check(accounts.map(x => x.name), app.accounts.name())
    check(lists.map(x => x.id), app.lists.id())
    check(accounts.map(x => x.id), app.accounts.id())
    return {accounts, lists, items:items || []}
}
function read(argv) {
    return catalog(Application("Reminders"), argv[0], argv[1])
}
