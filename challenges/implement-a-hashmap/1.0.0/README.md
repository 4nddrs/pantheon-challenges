# Implement a hash map

Every language ships a hash map. Almost nobody writes one after university. That is a shame, because it is the rare data structure where you can see the whole idea at once: **turn a key into a number, use the number to find a slot, and have a plan for when two keys land in the same slot.**

This challenge asks you to write one that survives ten thousand keys.

## The contract

```go
type HashMap struct { /* your fields */ }

func New() *HashMap
func (m *HashMap) Put(key, value string)
func (m *HashMap) Get(key string) (string, bool)
func (m *HashMap) Delete(key string) bool
func (m *HashMap) Len() int
func (m *HashMap) Keys() []string
```

| Method | Required behaviour |
| --- | --- |
| `Put` | Insert `key`→`value`, or replace the existing value for `key` |
| `Get` | Return the value and `true`, or `""` and `false` if absent |
| `Delete` | Remove the key; return whether something was actually removed |
| `Len` | Number of live key-value pairs |
| `Keys` | Every live key, in **any** order, with no duplicates |

All operations must be correct for **any** string key, including the empty string, keys with unusual bytes, and keys that hash to the same value.

## The rule that makes this a challenge

> **Do not use Go's built-in `map` for storage.**

No `map[string]string` field. No `map[string]*entry`. Not even a `sync.Map`. If you do, the tests will still pass — they cannot smell it — and you will have learned nothing. That is between you and the point of the exercise.

You may use `hash/fnv`, `hash/maphash`, or write your own hash. Using a hash function is the whole idea; using a map is skipping it.

## What "works" means

```
pantheon test
```

Nine tests. They cover:

- storing and retrieving,
- a missing key,
- overwriting an existing key,
- deleting a key that exists and one that does not,
- `Len` tracking every operation,
- `Keys` matching the live set exactly,
- ten thousand keys — which is where a table that never grows runs into a wall.

The last one is the point of the exercise. A fixed-size bucket array with `n` keys degrades to a linked list, and the test is sized so you notice.

## Ground rules

- Standard library only.
- Do not change the method signatures; the tests compile against them.
- Do not edit anything under `tests/`. Those files are replaced at grading time.
- Order of `Keys` is unspecified. The tests treat it as a set, and so should you.

## How to get there without flailing

1. Make `Put`/`Get`/`Len` work with a single bucket. Correct, fast for one key, wrong for ten thousand.
2. Add buckets and a hash. Correct until two keys collide.
3. Handle collisions. Correct until the table fills.
4. Add resizing. Correct everywhere.

Each step is testable on its own. Do not skip step 3 hoping step 4 hides it — it does not.

## Stretch goals (not graded)

- Generic over value type (`HashMap[V any]`).
- A `ForEach` callback that avoids allocating in `Keys`.
- Open addressing with linear probing instead of chaining, and a note in a comment about which you found harder to get right.
- `Delete` without tombstones in the open-addressing variant, and the honest answer to whether you managed it.
