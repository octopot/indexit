// Package automation runs the read-only JavaScript bridges for Apple apps.
package automation

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

//go:embed run.js
var runner string

// Read runs an embedded script with arguments passed as data. The caller
// owns the deadline and the shape of the returned catalog or record list.
func Read(ctx context.Context, app, script string, dst any, args ...string) error {
	if runtime.GOOS != "darwin" {
		return fmt.Errorf("reading Apple %s requires macOS (try --demo)", app)
	}
	argv := append([]string{"-l", "JavaScript", "-"}, args...)
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", argv...)
	cmd.Stdin = strings.NewReader(script + "\n" + runner)
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return fmt.Errorf("reading %s: %w", app, ctx.Err())
	}
	if err != nil {
		return fmt.Errorf("cannot run %s automation: %w", app, err)
	}
	return decode(app, data, dst)
}

func decode(app string, data []byte, dst any) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && (data[0] == '{' || data[0] == '[') {
		return json.Unmarshal(data, dst)
	}
	var code string
	if json.Unmarshal(data, &code) != nil || code == "" {
		return fmt.Errorf("invalid response from %s automation", app)
	}
	switch code {
	case "-1743":
		return fmt.Errorf("allow this terminal to control %s in System Settings → Privacy & Security → Automation", app)
	case "changed":
		return fmt.Errorf("the %s library changed during read, refresh and retry", app)
	default:
		return fmt.Errorf("cannot read %s (%s), check Automation permission and retry with %s open", app, code, app)
	}
}
