// SPDX-License-Identifier: MIT
package atomicfile

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestReadersSeeCompleteReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	first := bytes.Repeat([]byte("a"), 8192)
	second := bytes.Repeat([]byte("b"), 16384)
	if err := os.WriteFile(path, first, 0600); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	done := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Error(err)
				return
			}
			if !bytes.Equal(data, first) && !bytes.Equal(data, second) {
				t.Errorf("reader saw partial state (%d bytes)", len(data))
				return
			}
		}
	}()
	for i := 0; i < 30; i++ {
		data := second
		if i%2 == 1 {
			data = first
		}
		if err := Write(path, data, 0644); err != nil {
			t.Error(err)
			break
		}
	}
	close(done)
	wg.Wait()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("permissions=%v", info.Mode())
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("temporary files leaked: %v %v", entries, err)
	}
}

func TestFailedReplacementPreservesDestinationAndCleansTemporaryFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "state")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(path, "previous")
	if err := os.WriteFile(sentinel, []byte("old state"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, []byte("replacement"), 0644); err == nil {
		t.Fatal("replacement of directory succeeded")
	}
	data, err := os.ReadFile(sentinel)
	if err != nil || string(data) != "old state" {
		t.Fatalf("old state lost: %q %v", data, err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 {
		t.Fatalf("temporary files leaked: %v %v", entries, err)
	}
	if err := Write(filepath.Join(root, "missing", "state"), nil, 0644); err == nil {
		t.Fatal("missing parent accepted")
	}
}
