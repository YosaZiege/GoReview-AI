package python

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWalkPyFilesSkipsSymlink(t *testing.T) {
	root := t.TempDir()
	external := filepath.Join(t.TempDir(), "external.py")
	if err := os.WriteFile(external, []byte("pass\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, filepath.Join(root, "link.py")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	local := filepath.Join(root, "local.py")
	if err := os.WriteFile(local, []byte("pass\n"), 0600); err != nil {
		t.Fatal(err)
	}
	files, err := WalkPyFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0] != local {
		t.Fatalf("unexpected files: %v", files)
	}
}
