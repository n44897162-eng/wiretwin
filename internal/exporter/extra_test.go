package exporter

import (
	"strings"
	"testing"
)

func TestK6SessionNameSanitized(t *testing.T) {
	f := newExportFixture(t)
	if err := f.store.RenameSession(f.session.ID, "evil\n// injected"); err != nil {
		t.Fatal(err)
	}
	files, err := GenerateFiles(f.store, f.session.ID, nil, nil, "k6")
	if err != nil {
		t.Fatal(err)
	}
	js := files["wiretwin_load_test.js"]
	firstLine := strings.Split(js, "\n")[0]
	if !strings.Contains(firstLine, "evil // injected") {
		t.Fatalf("session name newline not sanitized into first line: %q", firstLine)
	}
	if strings.Contains(js, "\n// injected\n") {
		t.Fatalf("session name injected a new comment line:\n%s", strings.Join(strings.Split(js, "\n")[:4], "\n"))
	}
}
