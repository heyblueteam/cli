package forms

import "testing"

func TestCopyInputIncludesProjectID(t *testing.T) {
	in := copyInput("f1", "p1", "")
	if in["formId"] != "f1" || in["projectId"] != "p1" {
		t.Fatalf("unexpected input: %#v", in)
	}
	if _, ok := in["title"]; ok {
		t.Fatal("empty title must be omitted")
	}
	if copyInput("f1", "p1", "T")["title"] != "T" {
		t.Fatal("title lost")
	}
}
