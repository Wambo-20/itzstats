package main

import (
	"path/filepath"
	"testing"

	bolt "go.etcd.io/bbolt"
)

func TestBuddyMarksAreShared(t *testing.T) {
	old := db
	defer func() { db = old }()
	var e error
	db, e = bolt.Open(filepath.Join(t.TempDir(), "db"), 0600, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	a, b := "10:00000000000000aa", "11:00000000000000bb"
	if m, e := markBuddy("shown", a); e != nil || !m.Fresh {
		t.Fatal("first window may show it", m, e)
	}
	if m, _ := markBuddy("shown", a); m.Fresh {
		t.Fatal("second window shows it again")
	}
	markBuddy("read", a)
	markBuddy("gone", b)
	if m, e := markBuddy("", ""); e != nil || len(m.Read) != 1 || m.Read[0] != a || len(m.Gone) != 1 || m.Gone[0] != b {
		t.Fatal(m, e)
	}
	for _, bad := range [][2]string{{"read", "x"}, {"other", a}, {"shown", a + ",<b>"}} {
		if _, e := markBuddy(bad[0], bad[1]); e == nil {
			t.Fatal("accepted", bad)
		}
	}
}

// The page calculates the same key in eventKey.
func TestBuddyKeyMatchesPage(t *testing.T) {
	if k := buddyKey(Notification{"Serie \"gerettet\" & <mehr>", "Das war knapp, du Sack! 🔥", 1798851504}); k != "1798851504:f675b85a410a9467" {
		t.Fatal(k)
	}
}
