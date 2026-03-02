// Package selection validates command filters and resolves names to IDs.
package selection

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"go.octolab.org/toolset/indexit/internal/exitcode"
)

// Validate rejects empty local string flags. In particular, cancelling
// fzf must never turn --id "" into an unfiltered export. Global flags such as
// --env-file retain their own rules.
func Validate(cmd *cobra.Command) error {
	var err error
	cmd.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) {
		if err == nil && f.Changed && f.Value.Type() == "string" && f.Value.String() == "" {
			err = exitcode.New(exitcode.Usage, fmt.Errorf("--%s cannot be empty", f.Name))
		}
	})
	return err
}

// Choice identifies an account, list or folder within the selected scope.
type Choice struct{ ID, Name string }

// Resolve prefers an exact ID. Names must be unique before any limit applies.
func Resolve(choices []Choice, selector, kind string) (string, error) {
	if selector == "" {
		return "", nil
	}
	var match string
	var ambiguous bool
	for _, c := range choices {
		if c.ID == selector {
			return c.ID, nil
		}
		if c.Name == selector {
			ambiguous = match != ""
			match = c.ID
		}
	}
	if match == "" {
		return "", fmt.Errorf("no matching %s", kind)
	}
	if ambiguous {
		return "", fmt.Errorf("ambiguous %s, use an ID from tree -d --ids", kind)
	}
	return match, nil
}
