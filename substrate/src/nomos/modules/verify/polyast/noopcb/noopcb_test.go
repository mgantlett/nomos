package noopcb

import "testing"

func TestIsEmptyFuncNoOp_PolymorphicCallbacks(t *testing.T) {
	ktSrc := []byte("object : TextWatcher {\n  override fun beforeTextChanged(s: CharSequence?, a: Int, b: Int, c: Int) {}\n  override fun bad() { TODO(\"later\") }\n}\n")
	if !IsEmptyFuncNoOp("kotlin", ktSrc, 2, 1) {
		t.Fatal("expected Kotlin override empty Unit callback to be exempt")
	}
	if IsEmptyFuncNoOp("kotlin", ktSrc, 3, 1) {
		t.Fatal("expected Kotlin override TODO stub to remain flagged")
	}

	javaSrc := []byte("class W {\n  @Override\n  public void onClose() {}\n  public void emptyHelper() {}\n}\n")
	if !IsEmptyFuncNoOp("java", javaSrc, 3, 1) {
		t.Fatal("expected Java @Override void no-op to be exempt")
	}
	if IsEmptyFuncNoOp("java", javaSrc, 4, 1) {
		t.Fatal("expected non-override Java empty method to remain flagged")
	}

	rsSrc := []byte("impl CompositorHandler for Feedback {\n  fn surface_enter(&mut self) {}\n  fn bad(&mut self) { todo!() }\n}\nimpl Service {\n  fn stub(&mut self) {}\n}\nfn free_stub() {}\n")
	if !IsEmptyFuncNoOp("rust", rsSrc, 2, 1) {
		t.Fatal("expected Rust trait impl unit no-op to be exempt")
	}
	if IsEmptyFuncNoOp("rust", rsSrc, 3, 1) {
		t.Fatal("expected Rust trait impl todo!() stub to remain flagged")
	}
	if IsEmptyFuncNoOp("rust", rsSrc, 6, 1) {
		t.Fatal("expected Rust inherent impl empty stub to remain flagged")
	}
	if IsEmptyFuncNoOp("rust", rsSrc, 8, 1) {
		t.Fatal("expected Rust free empty stub to remain flagged")
	}
}
