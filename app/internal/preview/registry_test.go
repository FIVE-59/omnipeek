package preview

import (
	"context"
	"testing"
)

type fakePreviewer struct {
	id       string
	priority int
	match    bool
}

func (f *fakePreviewer) ID() string             { return f.id }
func (f *fakePreviewer) Priority() int          { return f.priority }
func (f *fakePreviewer) CanHandle(Request) bool { return f.match }
func (f *fakePreviewer) Render(context.Context, Request) (Result, error) {
	return Result{Kind: KindText}, nil
}

func TestRegistryResolveByPriority(t *testing.T) {
	low := &fakePreviewer{id: "low", priority: 10, match: true}
	high := &fakePreviewer{id: "high", priority: 100, match: true}
	reg := NewRegistry(low, high)

	got := reg.Resolve(Request{})
	if got == nil || got.ID() != "high" {
		t.Fatalf("want high, got %#v", got)
	}
}

func TestRegistrySkipsNonMatching(t *testing.T) {
	no := &fakePreviewer{id: "no", priority: 100, match: false}
	yes := &fakePreviewer{id: "yes", priority: 10, match: true}
	reg := NewRegistry(no, yes)

	if got := reg.Resolve(Request{}); got == nil || got.ID() != "yes" {
		t.Fatalf("want yes, got %#v", got)
	}
}
