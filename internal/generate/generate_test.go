package generate_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/amulyavarshney/LLM_Evaluation_Go/internal/generate"
	"github.com/amulyavarshney/LLM_Evaluation_Go/pkg/eval"
)

func TestFromFixtureTrace(t *testing.T) {
	fixture := filepath.Join("..", "..", "testdata", "langfuse", "trace_fixture.json")
	c, err := generate.FromTrace(context.Background(), generate.Options{
		TraceID: "trace-fixture-001", FixturePath: fixture,
	})
	if err != nil {
		t.Fatalf("from trace: %v", err)
	}
	if c.ID == "" {
		t.Fatal("expected case ID")
	}
	if c.Metadata["source_trace_id"] != "trace-fixture-001" {
		t.Fatalf("metadata: %v", c.Metadata)
	}
}

func TestFromFixtureMultiTurn(t *testing.T) {
	fixture := filepath.Join("..", "..", "testdata", "langfuse", "trace_fixture.json")
	c, err := generate.FromTrace(context.Background(), generate.Options{
		TraceID: "trace-fixture-001", FixturePath: fixture,
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.Mode != eval.ModeMultiTurn {
		t.Fatalf("expected multi_turn, got %s", c.Mode)
	}
	if len(c.Turns) < 2 {
		t.Fatalf("expected multiple turns, got %d", len(c.Turns))
	}
}

func TestWriteCaseYAML(t *testing.T) {
	c := &eval.Case{ID: "test", Mode: eval.ModeSingleTurn, Input: "hello"}
	path := t.TempDir() + "/case.yaml"
	if err := generate.WriteCase(c, path, "yaml"); err != nil {
		t.Fatal(err)
	}
}
