package metricsprometheus

import (
	"bytes"
	"io"
	"strings"
	"testing"

	logging "github.com/ipfs/go-log/v2"
	metrics "github.com/ipfs/go-metrics-interface"
)

func TestSummaryDuplicateRegistrationLogFormatting(t *testing.T) {
	logging.SetLogLevel("metrics-prometheus", "warn")
	pr := logging.NewPipeReader()

	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = io.Copy(&buf, pr)
	}()

	c := newCreator("test.summary.dup", "test summary help")
	s1 := c.Summary(metrics.SummaryOpts{})
	s2 := c.Summary(metrics.SummaryOpts{})
	if s1 != s2 {
		t.Fatal("expected duplicate Summary registration to return existing collector")
	}

	_ = pr.Close()
	<-done

	logged := buf.String()
	if strings.Contains(logged, "%s") {
		t.Fatalf("expected formatted warning without literal %%s, got: %s", logged)
	}
	if !strings.Contains(logged, "using existing prometheus collector: test_summary_dup") {
		t.Fatalf("expected warning with collector name, got: %s", logged)
	}
}
