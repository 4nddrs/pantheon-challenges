# Hints

One at a time. Each assumes the previous one did not get you there.

---

## 1. Start with correctness, not speed

The first working version should be almost embarrassingly simple: one slice of key-value pairs, linear scan on `Get` and `Delete`. It will pass every test except the ten-thousand-key one. That is the right order — you now have a known-good reference to compare against when the fast version misbehaves.

---

## 2. `Len` should not be computed

If `Len` walks your storage counting entries, you will eventually forget to update it somewhere and the test will fail in a place that has nothing to do with the bug. Keep an integer field and increment/decrement it in exactly two places: insertion of a new key, and removal of an existing one.

The subtle case: `Put` on an existing key must **not** increment `Len`.

---

## 3. The hash function is not the hard part

`hash/fnv` gives you a `uint64` from a string in three lines, and it is good enough for this exercise. The interesting part is what you do with the number:

```go
bucket := hashValue % uint64(len(buckets))
```

Everything else — collisions, growth — follows from how you handle that one line.

---

## 4. Chaining versus open addressing

Both are legitimate.

- **Chaining**: each bucket holds a small list. Collisions are trivial. Deletes are trivial. Resizing is a rebuild. Start here if you are unsure.
- **Open addressing**: probe forward until an empty slot. Faster and more cache-friendly, but `Delete` needs tombstones or backward-shifting, and that is where most people get it wrong.

If you pick chaining, `Delete` is a slice filter. If you pick open addressing, decide *now* how a deleted slot differs from an empty one.

---

## 5. Resizing is a rebuild, not a copy

When the load factor crosses your threshold (0.75 is conventional), allocate a bucket array roughly twice the size and **re-insert every entry**. You cannot copy buckets, because `bucket = hash % newLen` differs from `hash % oldLen` — that is the whole reason the table needed to grow.

Now is when that `Len` field pays off: a rebuild must not double-count.

---

## 6. Ten thousand keys is not a stress test

It is a correctness test for the load factor. With 32 buckets and 10,000 keys you get ~300 entries per bucket, and `Get` becomes a linear scan of 300 — slow but not wrong. What actually fails is when your table has more keys than slots and your probing loop never terminates, or your resize is off by one and drops entries.

If the test hangs rather than fails, look at your probe loop's termination condition. If it fails with missing keys, look at the resize.

---

## 7. Keys must not allocate twice

`Keys` should return each live key exactly once. Building it from buckets is fine; iterating a map to build it is not allowed, and if you accidentally append the same key from two places, the set comparison in the test will catch it.

---

## 8. The honest answer to "did I actually learn this"

Close this file and explain, out loud, why `hash % len(buckets)` must be recomputed on resize rather than reused. If you can, you have the idea. If you cannot, you have a working table and a gap. Both are fine states — but know which one you are in.
