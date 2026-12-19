package workspace

import (
	"bytes"
	"strings"
	"testing"
)

func TestStripRustNonProdSpans(t *testing.T) {
	src := strings.Join([]string{
		"pub fn live() -> i32 {",
		"    let s = \"// not a comment\";",
		"    let r = r#\"#[cfg(test)] mod fake { todo!() }\"#;",
		"    42",
		"}",
		"/// async fn doc_example() { todo!() }",
		"pub fn macro_gen() {",
		"    let _ = quote! {",
		"        fn dummy() { unimplemented!() }",
		"    };",
		"}",
		"#[cfg(test)]",
		"#[allow(clippy::todo)]",
		"mod tests {",
		"    fn helper() {",
		"        todo!()",
		"    }",
		"}",
	}, "\n")
	out := string(StripRustNonProdSpans([]byte(src)))
	if bytes.Count([]byte(out), []byte{'\n'}) != bytes.Count([]byte(src), []byte{'\n'}) {
		t.Fatal("expected newline count to be preserved 1:1")
	}
	if strings.Count(out, "todo!()") != 1 || strings.Contains(out, "unimplemented!()") {
		t.Fatalf("expected only raw string literal todo!() preserved, got:\n%s", out)
	}
	if !strings.Contains(out, "pub fn live() -> i32") || !strings.Contains(out, "let s = \"// not a comment\"") {
		t.Fatalf("expected production code and string literal preserved, got:\n%s", out)
	}
	if !strings.Contains(out, "mod fake") {
		t.Fatalf("expected raw string literal preserved, got:\n%s", out)
	}
}
