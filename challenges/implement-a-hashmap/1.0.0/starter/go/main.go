package main

import "fmt"

// HashMap is a string-keyed map with string values.
//
// Implement it yourself. Do not use Go's built-in map for storage: the point of
// the exercise is the table, the hash, and the resize. See README.md.
type HashMap struct {
	// TODO: add the fields you need.
}

// New returns an empty, ready-to-use HashMap.
func New() *HashMap {
	return &HashMap{}
}

// Put inserts or replaces the value for key.
//
// TODO: implement.
func (m *HashMap) Put(key, value string) {}

// Get returns the value for key and whether it was present.
//
// TODO: implement.
func (m *HashMap) Get(key string) (string, bool) {
	return "", false
}

// Delete removes key, reporting whether anything was removed.
//
// TODO: implement.
func (m *HashMap) Delete(key string) bool {
	return false
}

// Len returns the number of live key-value pairs.
//
// TODO: implement.
func (m *HashMap) Len() int {
	return 0
}

// Keys returns every live key, in any order.
//
// TODO: implement.
func (m *HashMap) Keys() []string {
	return nil
}

// main is a small scratchpad. It is not graded; use it to poke at your
// implementation by hand.
func main() {
	m := New()
	m.Put("hello", "world")

	if v, ok := m.Get("hello"); ok {
		fmt.Println("hello =", v)
	} else {
		fmt.Println("hello is missing - Put and Get are still stubs")
	}
	fmt.Println("len =", m.Len())
}
