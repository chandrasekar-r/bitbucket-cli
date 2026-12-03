package cmdutil

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// EditorCommand builds the command that opens path in the user's editor.
//
// $EDITOR may carry arguments ("code --wait"), so it is split on whitespace —
// which also keeps a value like "/usr/bin/env bash -c payload" from being
// passed as a single argument.
//
// A whitespace-only $EDITOR produces no fields at all; that has to be
// reported as an error rather than panicking on an empty slice.
func EditorCommand(editor, path string) (*exec.Cmd, error) {
	parts := strings.Fields(editor)
	if len(parts) == 0 {
		return nil, fmt.Errorf("$EDITOR is set but contains no command")
	}
	cmd := exec.Command(parts[0], append(parts[1:], path)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd, nil
}
