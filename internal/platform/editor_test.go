package platform

import (
	"path/filepath"
	"testing"
)

func TestEditorCommandUsesVisual(t *testing.T) {
	t.Setenv("VISUAL", "sh")
	t.Setenv("EDITOR", "vi")

	cmd, err := EditorCommand("/tmp/logs.txt")
	if err != nil {
		t.Fatalf("EditorCommand: %v", err)
	}
	if filepath.Base(cmd.Path) != "sh" {
		t.Fatalf("expected sh, got %q", cmd.Path)
	}
	if got := cmd.Args[len(cmd.Args)-1]; got != "/tmp/logs.txt" {
		t.Fatalf("expected path arg, got %q", got)
	}
}

func TestEditorCommandFallsBackToEditor(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "sh -c")

	cmd, err := EditorCommand("/tmp/logs.txt")
	if err != nil {
		t.Fatalf("EditorCommand: %v", err)
	}
	if filepath.Base(cmd.Path) != "sh" {
		t.Fatalf("expected sh, got %q", cmd.Path)
	}
	if len(cmd.Args) < 3 || cmd.Args[1] != "-c" || cmd.Args[2] != "/tmp/logs.txt" {
		t.Fatalf("unexpected args: %v", cmd.Args)
	}
}

func TestEditorCommandMissingBinary(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "definitely-not-a-real-editor-binary")

	_, err := EditorCommand("/tmp/logs.txt")
	if err == nil {
		t.Fatal("expected error")
	}
}
