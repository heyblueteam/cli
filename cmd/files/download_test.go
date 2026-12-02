package files

import (
	"reflect"
	"testing"

	"github.com/heyblueteam/cli/common"
)

func TestUniqueZipNames(t *testing.T) {
	files := []common.File{
		{Name: "invoice", Extension: "pdf"},
		{Name: "invoice.pdf", Extension: "pdf"},
		{Name: "Invoice", Extension: "pdf"},
		{Name: "notes"},
		{Name: "notes"},
	}
	want := []string{"invoice.pdf", "invoice (1).pdf", "Invoice (2).pdf", "notes", "notes (1)"}
	if got := uniqueZipNames(files); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
