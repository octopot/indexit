// Source scripts return an object or array. A string is a failure code.
// Never pass an application's error text or the input data to stderr.
function run(argv) {
    try {
        return JSON.stringify(read(argv))
    } catch (e) {
        return JSON.stringify(String(e.errorNumber || (e.message === "changed" ? "changed" : "read")))
    }
}
