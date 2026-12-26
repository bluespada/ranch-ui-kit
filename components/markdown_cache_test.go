package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

const cacheSample = "# Title\n\nHello **world** with `code`.\n\n- one\n- two\n"

func TestMarkdownStaticCachesSnapshotForSameInputs(t *testing.T) {
	doc := &Markdown{Content: cacheSample}
	first := doc.Static(60)
	second := doc.Static(60)
	if first.(ranch.Box).Children[0].(ranch.Spans).Lines[0][0].Text != "Title" {
		t.Fatalf("first line = %q, want Title", first.(ranch.Box).Children[0].(ranch.Spans).Lines[0][0].Text)
	}
	if len(second.(ranch.Box).Children) != len(first.(ranch.Box).Children) {
		t.Fatalf("second render has %d lines, want %d", len(second.(ranch.Box).Children), len(first.(ranch.Box).Children))
	}
	allocs := testing.AllocsPerRun(10, func() { _ = doc.Static(60) })
	if allocs > 40 {
		t.Fatalf("cached Static allocated %v times, want the cached snapshot path", allocs)
	}
}

func TestMarkdownContentChangeRefreshesSnapshot(t *testing.T) {
	doc := &Markdown{Content: cacheSample}
	before := doc.Static(60).(ranch.Box)
	doc.Content = "# Changed\n"
	after := doc.Static(60).(ranch.Box)
	got := after.Children[0].(ranch.Spans).Lines[0][0].Text
	if got != "Changed" {
		t.Fatalf("first line = %q, want Changed after Content change", got)
	}
	if len(before.Children) != 6 {
		t.Fatalf("before lines = %d, want 6", len(before.Children))
	}
}

func TestMarkdownWidthChangeRefreshesSnapshot(t *testing.T) {
	doc := &Markdown{Content: strings.Repeat("word ", 20)}
	narrow := doc.Static(10).(ranch.Box)
	wide := doc.Static(80).(ranch.Box)
	if len(narrow.Children) <= len(wide.Children) {
		t.Fatalf("narrow lines = %d, wide = %d, want narrow wrapping to more lines", len(narrow.Children), len(wide.Children))
	}
}
func TestMarkdownConcurrentStaticIsRaceFree(t *testing.T) {
	done := make(chan ranch.Element, 4)
	for i := 0; i < 4; i++ {
		go func() {
			done <- (&Markdown{Content: cacheSample}).Static(60)
		}()
	}
	for i := 0; i < 4; i++ {
		if el := <-done; el == nil {
			t.Fatal("concurrent Static returned nil")
		}
	}
}
