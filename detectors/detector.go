package detectors

import (
	"context"

	"github.com/yourorg/gorview/core"
	"github.com/yourorg/gorview/languages/golang"
)

// Detector analyses parsed Go files and returns architectural findings.
type Detector interface {
	Name() string
	Detect(files []golang.ParsedFile) []core.Finding
}

// RunAll executes all detectors concurrently and merges findings.
// Respects ctx cancellation — cancelled detectors contribute no findings.
func RunAll(ctx context.Context, ds []Detector, files []golang.ParsedFile) []core.Finding {
	type result struct {
		index int
		findings []core.Finding
	}
	ch := make(chan result, len(ds))
	for i, d := range ds {
		go func(i int, d Detector) {
			select {
			case <-ctx.Done():
				ch <- result{index: i}
			default:
				ch <- result{index: i, findings: d.Detect(files)}
			}
		}(i, d)
	}
	ordered := make([][]core.Finding, len(ds))
	for range ds {
		select {
		case <-ctx.Done():
			return nil
		case r := <-ch:
			ordered[r.index] = r.findings
		}
	}
	var all []core.Finding
	for _, findings := range ordered {
		all = append(all, findings...)
	}
	return all
}
