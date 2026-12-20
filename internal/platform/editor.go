package platform

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// EditorCommand builds the command that opens path in the user's editor.
// It respects $VISUAL then $EDITOR and falls back to vi.
func EditorCommand(path string) (*exec.Cmd, error) {
	editor := strings.TrimSpace(os.Getenv("VISUAL"))
	if editor == "" {
		editor = strings.TrimSpace(os.Getenv("EDITOR"))
	}
	if editor == "" {
		editor = "vi"
	}

	parts := strings.Fields(editor)
	if len(parts) == 0 {
		return nil, fmt.Errorf("no editor configured")
	}

	bin, err := exec.LookPath(parts[0])
	if err != nil {
		return nil, fmt.Errorf("editor %q not found: %w", parts[0], err)
	}

	args := append(parts[1:], path)
	return exec.Command(bin, args...), nil
}
