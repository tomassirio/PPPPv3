package internal_test

import (
	"os/exec"
	"strings"
	"testing"
)

const mod = "github.com/tomassirio/PPPPv3/backend/"

// The module rules of docs/architecture.md. Each entry: packages under this path may import, from this
// module, only packages under one of the listed paths. Go already forbids cycles; this keeps the direction.
var rules = []struct {
	pkg string
	may []string
}{
	// Infrastructure knows no game words.
	{"internal/platform/", []string{"internal/platform/"}},
	// Leaves: pure, testable with nothing else around.
	{"internal/gen3", nil},
	{"internal/gen4", nil},
	{"internal/gen12", []string{"internal/gen3"}},
	{"internal/emu", []string{"internal/wire", "internal/gen3"}},
	{"internal/wire", nil},
	{"internal/worker", []string{"internal/platform/", "internal/wire", "internal/gen3"}},
	{"internal/fleet", []string{"internal/platform/", "internal/wire", "internal/gen3", "internal/worker"}},
	{"internal/feed", []string{"internal/platform/", "internal/gen3"}},
	{"internal/turf", []string{"internal/platform/", "internal/gen3", "internal/runs", "internal/pibs"}},
	{"internal/score", []string{"internal/platform/", "internal/gen3", "internal/runs", "internal/pibs"}},
	{"internal/dex", []string{"internal/platform/", "internal/gen3", "internal/runs", "internal/pibs", "internal/carts"}},
	{"internal/ground", []string{"internal/platform/", "internal/gen3", "internal/runs", "internal/pibs", "internal/carts"}},
	{"internal/chat", []string{"internal/platform/", "internal/pibs", "internal/runs"}},
	{"internal/alerts", []string{"internal/platform/", "internal/pibs"}},
	{"internal/report", []string{"internal/platform/", "internal/runs", "internal/pibs"}},
	{"internal/carts", []string{"internal/platform/", "internal/gen3", "internal/gen4"}},
	{"internal/watch", []string{"internal/platform/", "internal/runs", "internal/pibs", "internal/carts"}},
	{"internal/guide", []string{"internal/platform/", "internal/gen3"}},
	{"internal/help", []string{"internal/platform/", "internal/pibs", "internal/runs"}},
	{"internal/mentor", []string{"internal/platform/", "internal/pibs", "internal/runs"}},
	{"internal/nuzlocke", []string{"internal/platform/", "internal/gen3", "internal/runs"}},
	{"internal/link", []string{"internal/platform/", "internal/gen3"}},
	{"internal/veterans", []string{"internal/platform/", "internal/gen3", "internal/gen12"}},
}

// Go's test cache does not see `go list`'s input: run with -count=1 locally after moving imports (CI always does).
func TestModuleRules(t *testing.T) {
	out, err := exec.Command("go", "list", "-f", `{{.ImportPath}}{{range .Imports}} {{.}}{{end}}`, mod+"...").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		pkg := strings.TrimPrefix(fields[0], mod)
		for _, imp := range fields[1:] {
			if !strings.HasPrefix(imp, mod) {
				continue // stdlib and third party are free
			}
			imp = strings.TrimPrefix(imp, mod)
			if imp == "internal/app" && !strings.HasPrefix(pkg, "cmd/") {
				t.Errorf("%s imports internal/app: only cmd/ may (app is the composition root)", pkg)
			}
			for _, r := range rules {
				if strings.HasPrefix(pkg, r.pkg) && !allowed(imp, r.may) {
					t.Errorf("%s imports %s: %s may import only %v", pkg, imp, r.pkg, r.may)
				}
			}
		}
	}
}

func allowed(imp string, may []string) bool {
	for _, m := range may {
		if strings.HasPrefix(imp, m) {
			return true
		}
	}
	return false
}
