# Module 1.3 - Arrays, Slices, And Backing Memory

## Goal

This module teaches one of the most important Go fundamentals: how arrays and slices work, and how slice behavior is tied to backing memory.

Slices look simple, but many real Go bugs come from misunderstanding them:

- appending to a slice that shares memory with another slice
- modifying one slice and accidentally changing another
- retaining a huge backing array through a tiny slice
- allocating too much because capacity was not planned
- treating nil and empty slices as always equivalent

By the end, you should be able to look at slice code and reason about both behavior and memory.

## Arrays

An array has a fixed length, and the length is part of its type.

```go
var a [3]int
a[0] = 10
a[1] = 20
a[2] = 30
```

This is an array of exactly three `int` values:

```go
[3]int{10, 20, 30}
```

This is a different type:

```go
[4]int{10, 20, 30, 40}
```

`[3]int` and `[4]int` are not the same type.

Arrays are values. If you assign one array to another, Go copies the whole array.

```go
a := [3]int{1, 2, 3}
b := a
b[0] = 99

// a is still [1 2 3]
// b is [99 2 3]
```

In everyday Go, you will use slices much more often than arrays.

## Slices

A slice is a view over an array.

```go
numbers := []int{1, 2, 3}
```

This creates a slice with:

- length `3`
- capacity `3`
- a backing array containing `1, 2, 3`

You can ask for length and capacity:

```go
len(numbers) // number of visible elements
cap(numbers) // number of elements available before append must allocate
```

The length is how many elements are currently in the slice.

The capacity is how far the slice can grow before Go needs a new backing array.

## Slice Header

Under the hood, a slice is a small descriptor:

```text
pointer -> backing array
len     -> visible length
cap     -> available capacity from the start position
```

The slice value itself is small. The elements live somewhere else.

That means copying a slice does not copy the elements.

```go
a := []int{1, 2, 3}
b := a
b[0] = 99

// a is now [99 2 3]
// b is now [99 2 3]
```

Both slices point to the same backing array.

This is the central slice lesson.

## Making Slices

You can create slices with a literal:

```go
names := []string{"ada", "grace", "rob"}
```

Or with `make`:

```go
items := make([]string, 0, 10)
```

This means:

- length `0`
- capacity `10`

This is useful when you know roughly how many elements you will append.

```go
items = append(items, "cpu")
items = append(items, "memory")
```

Preallocating capacity can avoid repeated allocations.

## Nil Slices

A nil slice has no backing array:

```go
var items []string
```

It is safe to append to:

```go
items = append(items, "cpu")
```

Its length is zero:

```go
len(items) == 0
```

An empty but non-nil slice looks like this:

```go
items := []string{}
```

Most code can treat nil and empty slices the same, but JSON encoding can expose the difference:

```go
var nilSlice []string    // encodes as null
emptySlice := []string{} // encodes as []
```

This distinction matters when designing APIs.

## Slicing Expressions

You can create a slice from part of another slice:

```go
numbers := []int{10, 20, 30, 40, 50}
middle := numbers[1:4]
```

`middle` contains:

```text
20, 30, 40
```

But it still points into the same backing array as `numbers`.

```go
middle[0] = 99
```

Now `numbers` is:

```text
10, 99, 30, 40, 50
```

This is aliasing.

## Append And Shared Backing Arrays

`append` may reuse the existing backing array if capacity allows.

```go
base := []int{1, 2, 3, 4}
left := base[:2]

left = append(left, 99)
```

Because `left` may still have capacity into `base`, the append can mutate the backing array shared with `base`.

This can surprise you.

When capacity is not enough, `append` allocates a new backing array:

```go
items := []int{1, 2, 3}
items = append(items, 4)
```

Whether append reuses memory or allocates is an implementation detail you must reason about through `cap`.

## Safe Copy Patterns

If you need an independent slice, copy it.

```go
src := []int{1, 2, 3}
dst := make([]int, len(src))
copy(dst, src)
```

Now modifying `dst` will not change `src`.

Common compact pattern:

```go
dst := append([]int(nil), src...)
```

This creates a new backing array.

In production code, choose clarity first. `make` plus `copy` is often easier to read while learning.

## Full Slice Expression

Go has a three-index slicing form:

```go
limited := src[start:end:max]
```

The capacity becomes:

```text
max - start
```

Example:

```go
base := []int{1, 2, 3, 4}
left := base[:2:2]
```

Now `left` has:

- length `2`
- capacity `2`

Appending to `left` must allocate a new backing array, so it cannot overwrite later elements in `base`.

This is useful when you want to prevent accidental append aliasing.

You will not use it every day, but you should recognize it.

## Memory Retention

Slices can accidentally keep large arrays alive.

Imagine reading a huge file into memory and returning a small slice from it:

```go
func smallView(data []byte) []byte {
	return data[:10]
}
```

The returned slice only has length 10, but it may still reference the huge backing array.

If you only need the small part, copy it:

```go
func smallCopy(data []byte) []byte {
	out := make([]byte, 10)
	copy(out, data[:10])
	return out
}
```

This allows the large backing array to be garbage collected.

## The Go Way

Go slice code should be explicit and boring in the best way:

- use `append` when growing
- preallocate when size is predictable
- copy when ownership must be independent
- avoid hidden aliasing between caller and callee
- do not optimize capacity blindly
- write tests for mutation behavior when slices cross boundaries

## Common Review Smells

Watch for:

- returning subslices of huge buffers
- appending to a slice that came from a caller without understanding capacity
- modifying slices in helper functions without documenting that mutation
- unnecessary copies in hot paths
- no preallocation when building a large result
- tests that only check length, not mutation/aliasing behavior

## Mental Model

When you see a slice, ask:

1. What backing array does this point to?
2. Does anyone else point to the same backing array?
3. What is its length?
4. What is its capacity?
5. Could `append` mutate shared memory?
6. Do I need a copy?

That mental model is the module.
