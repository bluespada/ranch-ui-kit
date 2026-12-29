package components

import (
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

func TestMarkdownStaleScratchDoesNotPinPreviousDoc(t *testing.T) {
	t.Run("should_drop_settled_and_visible_scratch_when_the_doc_changes", func(t *testing.T) {
		doc := &Markdown{Content: "# One\n\nHello world.\n"}
		first := doc.ensure(40)
		doc.Frame(40, 1, 45)
		doc.Frame(40, 0, 45)
		doc.Content = "# Two\n\nChanged.\n"
		second := doc.ensure(40)

		doc.resetElements(first)
		doc.resetElements(second)

		if doc.cache.settledDoc != nil && doc.cache.settledDoc == first {
			t.Fatal("settledDoc still points at the previous doc, want cleared")
		}
		if doc.cache.srcDoc != nil && doc.cache.srcDoc == first {
			t.Fatal("srcDoc still points at the previous doc, want cleared")
		}
		if len(doc.cache.visible) != 0 {
			t.Fatalf("visible scratch len = %d, want 0 after the doc changed", len(doc.cache.visible))
		}
	})
}

func TestMarkdownDrainClearsRendererAfterSettledFrame(t *testing.T) {
	t.Run("should_reset_the_renderer_when_a_settled_doc_is_replaced", func(t *testing.T) {
		content := "# Title\n\n" + "A paragraph of text that settles. "
		doc := &Markdown{Content: content}
		_ = doc.Static(40)
		if doc.sync.r.CacheBytes() == 0 {
			t.Fatal("renderer held no document after the settled render, want the pre-drain state")
		}
		next := cacheSample
		doc.Content = next
		before := doc.sync.r.CacheBytes()

		_ = doc.Static(40)

		after := doc.sync.r.CacheBytes()
		if after >= before {
			t.Fatalf("CacheBytes after the drained render = %d, want less than %d", after, before)
		}
	})
}

func TestMarkdownFreshDocumentRendersFromScratchAfterDrain(t *testing.T) {
	t.Run("should_render_a_changed_document_fully_after_the_first_was_drained", func(t *testing.T) {
		doc := &Markdown{Content: "# One\n"}
		_ = doc.Static(40)
		doc.Content = "# Two\n\nBody **bold**.\n"

		box := doc.Static(40).(ranch.Box)

		if got := len(box.Children); got != 3 {
			t.Fatalf("lines after content change = %d, want 3", got)
		}
		if got := box.Children[0].(ranch.Spans).Lines[0][0].Text; got != "Two" {
			t.Fatalf("first line = %q, want Two", got)
		}
	})
}

func TestMarkdownSettledDropKeepsStreamingRendererSource(t *testing.T) {
	t.Run("should_keep_incremental_source_for_a_natively_pushed_stream", func(t *testing.T) {
		doc := &Markdown{}
		doc.Push("# Title\n\nHello")
		_ = doc.Live(40, 0, 45)
		firstVer := doc.lastReq.streamVer

		doc.Push(" world.\n")
		_ = doc.Static(40)

		if doc.lastReq.streamVer <= firstVer {
			t.Fatalf("streamVer = %d, want above %d after Push", doc.lastReq.streamVer, firstVer)
		}
		if doc.lastReq.drop {
			t.Fatal("drop = true for a streamed request, want false so the source survives for the next chunk")
		}
	})
}

func TestMarkdownRendererCacheBytesBoundedAcrossContentChanges(t *testing.T) {
	t.Run("should_not_keep_every_old_document_in_the_renderer", func(t *testing.T) {
		doc := &Markdown{Content: strings.Repeat("alpha beta gamma ", 50)}
		_ = doc.Static(40)
		for i := 0; i < 5; i++ {
			doc.Content = strings.Repeat("changed body ", 50)
			_ = doc.Static(40)
		}
		if got := doc.sync.r.CacheBytes(); got > 4096 {
			t.Fatalf("CacheBytes after repeated changes = %d, want only one document retained", got)
		}
	})
}
