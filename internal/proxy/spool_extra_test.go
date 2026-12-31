package proxy

import (
	"os"
	"testing"
)

func TestSpoolRecordsReadAndWriteErrors(t *testing.T) {
	sp := newSpool()
	big := make([]byte, spoolMemLimit+1)
	if err := sp.write(big); err != nil {
		t.Fatalf("spill write failed: %v", err)
	}
	if !sp.spilled || sp.tmpPath == "" {
		t.Fatalf("expected spool to spill to disk: %+v", sp)
	}
	if err := sp.finish(); err != nil {
		t.Fatalf("finish failed: %v", err)
	}
	path := sp.tmpPath
	if err := os.Remove(path); err != nil {
		t.Fatalf("remove spilled file: %v", err)
	}
	if got := sp.Bytes(); got != nil {
		t.Fatalf("missing spill file should yield nil, got %d bytes", len(got))
	}
	if sp.err == nil {
		t.Fatal("spool read error was not recorded")
	}
	sp.Cleanup()

	sp2 := newSpool()
	if err := sp2.write(big); err != nil {
		t.Fatalf("second spill write failed: %v", err)
	}
	defer sp2.Cleanup()
	if err := sp2.f.Close(); err != nil {
		t.Fatalf("close spilled file: %v", err)
	}
	if err := sp2.write([]byte("more")); err == nil {
		t.Fatal("write to closed spill file should error")
	}
	if sp2.err == nil {
		t.Fatal("spool write error was not recorded")
	}
}
