package doc

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

const nightTrain = "../../testdata/docs/books/the-night-train.pdf"

func needPoppler(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		t.Skip("needs pdftoppm (poppler)")
	}
}

// Two renders of the same page at once (a preview asked again while the first
// is still drawing, or the prerender of a page being opened) must both get the
// whole page, never a half-written PNG.
func TestRenderPDFConcurrent(t *testing.T) {
	needPoppler(t)
	cache := t.TempDir()
	var wg sync.WaitGroup
	errs := make(chan error, 12)
	for i := range 12 {
		time.Sleep(time.Duration(i%4) * 15 * time.Millisecond) // later ones start while the first writes
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := RenderPDF(cache, nightTrain, 1, 3000); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

// A page cut short in the cache (darshan killed while pdftoppm wrote it, from
// before renders were atomic) is drawn again, not shown as an error forever.
func TestRenderPDFHealsTruncatedCache(t *testing.T) {
	needPoppler(t)
	cache := t.TempDir()
	if _, err := RenderPDF(cache, nightTrain, 1, 600); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(cache, "pages", "*.png"))
	if len(files) != 1 {
		t.Fatalf("want one cached page, got %v", files)
	}
	b, _ := os.ReadFile(files[0])
	if err := os.WriteFile(files[0], b[:len(b)/2], 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := RenderPDF(cache, nightTrain, 1, 600); err != nil {
		t.Fatalf("truncated cache not healed: %v", err)
	}
}
