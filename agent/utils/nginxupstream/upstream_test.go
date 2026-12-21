package nginxupstream

import (
	"strings"
	"testing"
)

func TestToggleServerDownRoundTrip(t *testing.T) {
	src := `upstream order_backend {
    server 127.0.0.1:8080 weight=5 max_fails=3; # primary
    server 127.0.0.1:8081 weight=5;
}
`
	drained, changed, err := ToggleServerDown(src, "127.0.0.1:8080", true)
	if err != nil || !changed {
		t.Fatalf("expected drain change, changed=%v err=%v", changed, err)
	}
	if !strings.Contains(drained, "server 127.0.0.1:8080 weight=5 max_fails=3 down; # primary") {
		t.Fatalf("unexpected drained config:\n%s", drained)
	}
	if strings.Contains(drained, "127.0.0.1:8081 weight=5 down") {
		t.Fatalf("must not touch unrelated backend")
	}

	// Idempotent drain
	drainedAgain, changedAgain, err := ToggleServerDown(drained, "127.0.0.1:8080", true)
	if err != nil || changedAgain || drainedAgain != drained {
		t.Fatalf("expected idempotent drain, changed=%v err=%v", changedAgain, err)
	}

	// Restore traffic
	restored, changedRestore, err := ToggleServerDown(drained, "127.0.0.1:8080", false)
	if err != nil || !changedRestore {
		t.Fatalf("expected restore change, changed=%v err=%v", changedRestore, err)
	}
	if restored != src {
		t.Fatalf("expected exact restoration:\ngot:\n%s\nwant:\n%s", restored, src)
	}
}

func TestToggleServerDownNotFound(t *testing.T) {
	src := "upstream app { server 127.0.0.1:9000; }\n"
	if _, _, err := ToggleServerDown(src, "127.0.0.1:8080", true); err == nil {
		t.Fatalf("expected not found error")
	}
}
