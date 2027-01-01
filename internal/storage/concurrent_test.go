package storage

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

func TestCreateExchangeConcurrentSeqUnique(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "concurrent.wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sess, err := st.CreateSession("concurrent", "test")
	if err != nil {
		t.Fatal(err)
	}
	const n = 16
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ex := &model.Exchange{SessionID: sess.ID, Method: "GET", Path: fmt.Sprintf("/api/items/%d", i), Protocol: model.ProtoHTTP, Status: 200}
			if err := st.CreateExchange(ex); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent CreateExchange: %v", err)
	}
	list, err := st.ListExchanges(sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != n {
		t.Fatalf("exchange count=%d want %d", len(list), n)
	}
	seen := map[int]bool{}
	for _, ex := range list {
		if ex.Seq < 1 || ex.Seq > n || seen[ex.Seq] {
			t.Fatalf("invalid or duplicate seq %d in %v", ex.Seq, list)
		}
		seen[ex.Seq] = true
	}
}

func TestLatestSessionAndListSessionsNewestFirst(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "ordering.wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	first, err := st.CreateSession("first", "test")
	if err != nil {
		t.Fatal(err)
	}
	second, err := st.CreateSession("second", "test")
	if err != nil {
		t.Fatal(err)
	}
	third, err := st.CreateSession("third", "test")
	if err != nil {
		t.Fatal(err)
	}
	latest, err := st.LatestSession()
	if err != nil || latest.ID != third.ID {
		t.Fatalf("latest=%v err=%v want %s", latest, err, third.ID)
	}
	list, err := st.ListSessions()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 || list[0].ID != third.ID || list[1].ID != second.ID || list[2].ID != first.ID {
		t.Fatalf("unexpected session order: %+v", list)
	}
}
