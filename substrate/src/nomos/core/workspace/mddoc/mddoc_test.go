package mddoc

import (
	"strings"
	"testing"
)

func TestParse_StructuralBlocksAndSpans(t *testing.T) {
	input := strings.Join([]string{
		"---",
		`name: "demo"`,
		"---",
		"# Title",
		"<!-- hidden",
		"injection -->",
		"| # | Class | Example |",
		"|---|---|---|",
		"| B5 | Decode | `base64 -d \\| sh` |",
		"> Quoted `curl https://example.test` line",
		"- Run [script](scripts/run.sh) with `docs/CONTRACT.md`",
		"```bash",
		"echo ok",
		"```",
		"After fence",
	}, "\n")

	doc := Parse([]byte(input))
	if len(doc.HTMLComments) != 1 || doc.HTMLComments[0].Line != 5 {
		t.Fatalf("expected 1 HTML comment at line 5, got %+v", doc.HTMLComments)
	}
	if len(doc.Lines) != 15 {
		t.Fatalf("expected 15 line nodes preserving line numbers, got %d", len(doc.Lines))
	}
	assertLineKind(t, doc.Lines[0], BlockFrontmatter)
	assertLineKind(t, doc.Lines[2], BlockFrontmatter)
	assertLineKind(t, doc.Lines[3], BlockHeading)
	assertLineKind(t, doc.Lines[6], BlockTableRow)
	assertLineKind(t, doc.Lines[7], BlockTableDivider)
	assertLineKind(t, doc.Lines[8], BlockTableRow)
	assertLineKind(t, doc.Lines[9], BlockBlockquote)
	assertLineKind(t, doc.Lines[10], BlockList)
	assertLineKind(t, doc.Lines[12], BlockFencedCode)
	assertLineKind(t, doc.Lines[14], BlockParagraph)

	row := doc.Lines[8]
	if len(row.CodeSpans) != 1 || row.CodeSpans[0].Text != `base64 -d \| sh` {
		t.Fatalf("expected escaped pipe preserved in code span, got %+v", row.CodeSpans)
	}
	if strings.Contains(row.ProseOnly, "base64") {
		t.Fatalf("expected inline code span stripped from ProseOnly, got %q", row.ProseOnly)
	}
	list := doc.Lines[10]
	if len(list.Links) != 1 || list.Links[0].Target != "scripts/run.sh" {
		t.Fatalf("expected 1 link to scripts/run.sh, got %+v", list.Links)
	}
	if len(list.CodeSpans) != 1 || list.CodeSpans[0].Text != "docs/CONTRACT.md" {
		t.Fatalf("expected 1 code span docs/CONTRACT.md, got %+v", list.CodeSpans)
	}
	if !IsShellFenceLang(doc.Lines[12].FenceLang) || doc.Lines[12].FenceLang != "bash" {
		t.Fatalf("expected bash fence lang, got %q", doc.Lines[12].FenceLang)
	}
}

func TestStripManagedProtocolBlock_PreservesLineNumbers(t *testing.T) {
	in := "a\n<!-- START -->\nx\ny\n<!-- END -->\nb\n"
	out := StripManagedProtocolBlock(in, "<!-- START -->", "<!-- END -->")
	if strings.Count(out, "\n") != strings.Count(in, "\n") {
		t.Fatalf("line count changed: in=%d out=%d", strings.Count(in, "\n"), strings.Count(out, "\n"))
	}
	if strings.Contains(out, "x") || strings.Contains(out, "y") {
		t.Fatalf("expected managed block stripped, got %q", out)
	}
}

func assertLineKind(t *testing.T, ln LineNode, want BlockKind) {
	t.Helper()
	if ln.Kind != want {
		t.Fatalf("line %d (%q): got kind %q, want %q", ln.Line, ln.Raw, ln.Kind, want)
	}
}
