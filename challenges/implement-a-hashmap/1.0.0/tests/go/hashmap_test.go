package main

import (
	"fmt"
	"sort"
	"testing"
)

func TestPutAndGet(t *testing.T) {
	m := New()
	m.Put("alpha", "1")
	m.Put("beta", "2")

	if v, ok := m.Get("alpha"); !ok || v != "1" {
		t.Errorf(`Get("alpha") = (%q, %v), want ("1", true)`, v, ok)
	}
	if v, ok := m.Get("beta"); !ok || v != "2" {
		t.Errorf(`Get("beta") = (%q, %v), want ("2", true)`, v, ok)
	}
}

func TestGetMissingKey(t *testing.T) {
	m := New()
	m.Put("alpha", "1")

	v, ok := m.Get("missing")
	if ok {
		t.Error(`Get on a missing key reported present`)
	}
	if v != "" {
		t.Errorf("Get on a missing key returned %q, want the zero value", v)
	}

	// Positive control: a lookup that works must also answer correctly, so this
	// test cannot pass on an implementation that always reports absent.
	if v, ok := m.Get("alpha"); !ok || v != "1" {
		t.Errorf(`Get("alpha") = (%q, %v), want ("1", true)`, v, ok)
	}
}

func TestPutOverwrites(t *testing.T) {
	m := New()
	m.Put("key", "first")
	m.Put("key", "second")

	if v, ok := m.Get("key"); !ok || v != "second" {
		t.Errorf(`Get("key") = (%q, %v), want ("second", true)`, v, ok)
	}
	if got := m.Len(); got != 1 {
		t.Errorf("Len() = %d after overwriting one key, want 1", got)
	}
}

func TestDeleteReportsWhatHappened(t *testing.T) {
	m := New()
	m.Put("key", "value")

	if !m.Delete("key") {
		t.Error("Delete on an existing key returned false")
	}
	if m.Delete("key") {
		t.Error("Delete on an absent key returned true")
	}
	if _, ok := m.Get("key"); ok {
		t.Error("the key is still present after Delete")
	}
}

func TestLenTracksEveryOperation(t *testing.T) {
	m := New()
	if got := m.Len(); got != 0 {
		t.Fatalf("Len() on a new map = %d, want 0", got)
	}

	m.Put("a", "1")
	m.Put("b", "2")
	m.Put("c", "3")
	if got := m.Len(); got != 3 {
		t.Fatalf("Len() = %d after three inserts, want 3", got)
	}

	m.Put("a", "updated")
	if got := m.Len(); got != 3 {
		t.Fatalf("Len() = %d after overwriting, want 3", got)
	}

	m.Delete("b")
	if got := m.Len(); got != 2 {
		t.Fatalf("Len() = %d after one delete, want 2", got)
	}

	m.Delete("not-there")
	if got := m.Len(); got != 2 {
		t.Fatalf("Len() = %d after a failed delete, want 2", got)
	}
}

func TestKeysMatchesTheLiveSet(t *testing.T) {
	m := New()
	m.Put("one", "1")
	m.Put("two", "2")
	m.Put("three", "3")
	m.Put("two", "replaced")
	m.Delete("three")

	got := m.Keys()
	sort.Strings(got)

	want := []string{"one", "two"}
	if len(got) != len(want) {
		t.Fatalf("Keys() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Keys() = %v, want %v", got, want)
		}
	}
}

func TestEmptyStringKey(t *testing.T) {
	m := New()
	m.Put("", "empty")
	if v, ok := m.Get(""); !ok || v != "empty" {
		t.Errorf(`Get("") = (%q, %v), want ("empty", true)`, v, ok)
	}
	if got := m.Len(); got != 1 {
		t.Errorf("Len() = %d, want 1", got)
	}
}

func TestCollidingKeysAreAllRetrievable(t *testing.T) {
	m := New()

	// Keys chosen so that a naive implementation with few buckets is likely to
	// place several of them together.
	const n = 64
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("collision-%02d", i)
		m.Put(key, fmt.Sprintf("value-%02d", i))
	}

	for i := 0; i < n; i++ {
		key := fmt.Sprintf("collision-%02d", i)
		want := fmt.Sprintf("value-%02d", i)
		if v, ok := m.Get(key); !ok || v != want {
			t.Fatalf("Get(%q) = (%q, %v), want (%q, true)", key, v, ok, want)
		}
	}
}

func TestTenThousandKeys(t *testing.T) {
	const n = 10_000
	m := New()

	for i := 0; i < n; i++ {
		m.Put(fmt.Sprintf("key-%d", i), fmt.Sprintf("value-%d", i))
	}
	if got := m.Len(); got != n {
		t.Fatalf("Len() = %d after %d inserts, want %d", got, n, n)
	}

	for i := 0; i < n; i++ {
		key := fmt.Sprintf("key-%d", i)
		want := fmt.Sprintf("value-%d", i)
		if v, ok := m.Get(key); !ok || v != want {
			t.Fatalf("Get(%q) = (%q, %v), want (%q, true)", key, v, ok, want)
		}
	}

	for i := 0; i < n; i += 2 {
		m.Delete(fmt.Sprintf("key-%d", i))
	}
	if got := m.Len(); got != n/2 {
		t.Fatalf("Len() = %d after deleting half, want %d", got, n/2)
	}

	for i := 0; i < n; i++ {
		key := fmt.Sprintf("key-%d", i)
		_, ok := m.Get(key)
		wantPresent := i%2 != 0
		if ok != wantPresent {
			t.Fatalf("Get(%q) present = %v, want %v", key, ok, wantPresent)
		}
	}
}
