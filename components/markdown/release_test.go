package markdown

import (
	"strings"
	"testing"
)

func TestReleaseDropsScratchAndCache(t *testing.T) {
	big := strings.Repeat("word **bold** plain text here\n\n", 2000)
	r := testRenderer(t, Palette{}, false)
	r.RenderOutput(big, 80)
	r.Reset()
	if cap(r.scratch.outSpans) == 0 {
		t.Fatal("precondition: scratch retained after Reset")
	}
	r.Release()
	if cap(r.scratch.outSpans) != 0 || cap(r.scratch.spanArena) != 0 || cap(r.scratch.emitter.lines) != 0 {
		t.Fatalf("Release left scratch caps: %d/%d/%d", cap(r.scratch.outSpans), cap(r.scratch.spanArena), cap(r.scratch.emitter.lines))
	}
	out := r.RenderOutput("back again\n", 80)
	if len(out.Plain) != 1 || out.Plain[0] != "back again" {
		t.Fatalf("after Release = %q", out.Plain)
	}
}
func TestCodeCacheStaysWithinByteBudget(t *testing.T) {
	var sb strings.Builder
	for f := 0; f < 10; f++ {
		sb.WriteString("```go\n")
		for i := 0; i < 2000; i++ {
			sb.WriteString("func f(){} // filler comment line\n")
		}
		sb.WriteString("```\n\n")
	}
	r := testRenderer(t, Palette{}, false)
	r.RenderOutput(sb.String(), 80)
	if r.codeCacheBytes > codeCacheMaxBytes {
		t.Fatalf("bytes=%d budget=%d", r.codeCacheBytes, codeCacheMaxBytes)
	}
	r.Release()
	if len(r.codeCache) != 0 || r.codeCacheBytes != 0 {
		t.Fatalf("after Release entries=%d bytes=%d", len(r.codeCache), r.codeCacheBytes)
	}
}
