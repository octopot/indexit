package notes

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Run the real bridge against a synthetic collection. No Notes permission needed.
func TestCatalogChanges(t *testing.T) {
	const mock = `
function run() {
    function attempt(field) {
        let second = false
        const read = (key, v) => () => [second && key === field ? "changed" : v]
        const parent = key => () => [{id: () => second && field === key ? "changed" : key}]
        const app = {
            accounts: {id:read("accountID","a"),name:read("account","Cloud")},
            folders: {id:read("folderID","f"),name:read("folder","Tasks"),container:parent("a")},
            notes: {id:read("id","n"),container:parent("f"),
                passwordProtected:()=>field==="short" ? [] : [field==="unknown" ? null : field==="locked"],
                creationDate:()=>[new Date(0)], modificationDate:()=>[new Date(0)],
                shared:()=>{second=true;return [false]},
                name:()=>{if (["short","unknown","locked"].includes(field)) throw Error("title read"); return ["example"]}
            }
        }
        try {return catalog(app).notes[0].title || "hidden"} catch(e) {return e.message}
    }
    return ["ok","locked","short","unknown","accountID","account","folder","a","f"].map(attempt).join(",")
}`
	bridge := script
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.CommandContext(t.Context(), "/usr/bin/osascript", "-l", "JavaScript", "-")
	} else {
		if _, err := exec.LookPath("node"); err != nil {
			t.Skip("requires Node or JXA")
		}
		cmd = exec.CommandContext(t.Context(), "node")
		bridge += "\nconsole.log(run())\n"
	}
	cmd.Stdin = strings.NewReader(bridge + mock)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	require.Equal(t, "example,hidden,changed,changed,changed,changed,changed,changed,changed", strings.TrimSpace(string(out)))
}
