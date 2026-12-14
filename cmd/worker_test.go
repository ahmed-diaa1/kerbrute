package cmd

import (
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/ropnop/kerbrute/util"
)

// The skew warning is per run, not per attempt: a spray against a skewed KDC
// produces one line, not one per username.
func TestClockSkewWarnsOnce(t *testing.T) {
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	logger = util.NewLogger(false, "")
	clockSkewOnce = sync.Once{}

	warnClockSkew()
	warnClockSkew()

	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	if got := strings.Count(string(out), "CLOCK SKEW"); got != 1 {
		t.Errorf("clock skew warning printed %d times, want 1\n%s", got, out)
	}
	if !strings.Contains(string(out), "chronyc") {
		t.Errorf("warning does not say how to fix the skew:\n%s", out)
	}
}
