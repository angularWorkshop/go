package main

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"testing"
	"time"
)

func TestCancelBlockedSend(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- SendAfter(ctx, 0, make(chan int), 4) }()
	cancel()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("sender leaked")
	}
}
func TestNoBusyDefault(t *testing.T) {
	source, e := os.ReadFile("lesson.go")
	if e != nil {
		t.Fatal(e)
	}
	tree, e := parser.ParseFile(token.NewFileSet(), "lesson.go", source, 0)
	if e != nil {
		t.Fatal(e)
	}
	ast.Inspect(tree, func(n ast.Node) bool {
		loop, ok := n.(*ast.ForStmt)
		if !ok || loop.Cond != nil || loop.Init != nil || loop.Post != nil {
			return true
		}
		for _, statement := range loop.Body.List {
			selection, ok := statement.(*ast.SelectStmt)
			if !ok {
				continue
			}
			for _, clauseNode := range selection.Body.List {
				clause := clauseNode.(*ast.CommClause)
				if clause.Comm == nil && len(clause.Body) == 0 {
					t.Error("empty default in an unbounded loop is busy waiting")
				}
			}
		}
		return true
	})
}
func TestDeadlineAndSuccessfulSend(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	if e := SendAfter(ctx, time.Hour, make(chan int), 8); !errors.Is(e, context.DeadlineExceeded) || time.Since(start) > time.Second {
		t.Fatal(e, time.Since(start))
	}
	out := make(chan int, 1)
	if e := SendAfter(context.Background(), 0, out, 9); e != nil {
		t.Fatal(e)
	}
	if got := <-out; got != 9 {
		t.Fatal(got)
	}
}
