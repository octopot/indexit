package reminders

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Exercise the embedded JXA bridge without contacting the real application.
func TestAutomationChanges(t *testing.T) {
	const mock = `
function run() {
    const checkChange = field => {
        let pass = 0
        const read = (key, value) => () => pass && key === field ? ["changed"] : [value]
        const app = {
            accounts:{id:read("accountID","a"),name:read("account","Cloud")},
            lists:{id:read("listID","l"), name:read("list","Tasks"),
                color:()=>["red"],emblem:()=>{pass++;return [null]},
                container:{id:read("parent","a")}}
        }
        try {catalog(app,"lists"); return "ok"} catch(e) {return e.message}
    }
    function moved() {
        let reads = 0
        const reminders = {container:{id:()=>[++reads===1 ? "l" : "m"]}}
        for (const key of ["id","name","modificationDate","completed","flagged","priority",
                "dueDate","alldayDueDate","remindMeDate","completionDate","creationDate","body"]) {
            reminders[key] = () => [({id:"r",name:"task",completed:false,flagged:false,priority:0})[key] ?? null]
        }
        const app = {
            accounts:{id:()=>["a"],name:()=>["Cloud"]},
            lists:{id:()=>["l","m"],name:()=>["First","Other"],
                color:()=>[null,null],emblem:()=>[null,null],container:{id:()=>["a","a"]}},
            reminders
        }
        try {catalog(app,"full"); return "ok"} catch(e) {return e.message}
    }
    return ["none","accountID","account","listID","list","parent"].map(checkChange).concat(moved()).join(",")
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
	require.Equal(t, "ok,changed,changed,changed,changed,changed,changed", strings.TrimSpace(string(out)))
}
