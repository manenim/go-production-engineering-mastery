# Module 1.3 Experiments

These experiments are small programs or scratch snippets. They are not the project.

Create a `scratch/` directory inside this module if you want to run them.

## Experiment 1 - Array Copy

Write a small program that proves arrays are copied on assignment.

```go
a := [3]int{1, 2, 3}
b := a
b[0] = 99
```

Print or log both arrays.

Expected lesson:

- `a` does not change.
- `b` changes.

## Experiment 2 - Slice Copy Is Not Element Copy

Write a small program that proves slices share backing memory.

```go
a := []int{1, 2, 3}
b := a
b[0] = 99
```

Expected lesson:

- both slices see the change
- assigning a slice copies the slice header, not the elements

## Experiment 3 - Len And Cap

Create a slice with `make`:

```go
items := make([]string, 0, 5)
```

Log `len(items)` and `cap(items)`.

Append values one by one and log length/capacity after each append.

Expected lesson:

- length grows with visible elements
- capacity may stay stable until it must grow

## Experiment 4 - Append Aliasing Surprise

Try this:

```go
base := []int{1, 2, 3, 4}
left := base[:2]
left = append(left, 99)
```

Log both `base` and `left`.

Expected lesson:

- appending to `left` can modify `base`
- capacity is the reason

## Experiment 5 - Prevent Append Aliasing

Use the full slice expression:

```go
base := []int{1, 2, 3, 4}
left := base[:2:2]
left = append(left, 99)
```

Log both `base` and `left`.

Expected lesson:

- append allocates a new backing array
- `base` is not overwritten

## Experiment 6 - Copy For Ownership

Write a helper:

```go
func cloneStrings(src []string) []string {
	dst := make([]string, len(src))
	copy(dst, src)
	return dst
}
```

Modify the clone and prove the original does not change.

Expected lesson:

- copy creates independent element storage
- this is useful when a function must not mutate caller-owned data

## Experiment 7 - Nil Slice Vs Empty Slice

Compare:

```go
var nilItems []string
emptyItems := []string{}
```

Check:

- `len`
- `cap`
- `nilItems == nil`
- JSON output

Expected lesson:

- both have length 0
- only one is nil
- JSON may differ

## Experiment 8 - Preallocation

Build a result slice from 1000 integers in two ways:

```go
var a []int
```

and:

```go
b := make([]int, 0, 1000)
```

For now, just log length and capacity growth.

Later, when we learn benchmarks, we will measure allocations properly.

Expected lesson:

- preallocation can reduce capacity growth
- you should preallocate when you have a good estimate

## Reflection Questions

Write short answers:

1. What is the difference between length and capacity?
2. Why can two slices affect each other?
3. When should you copy a slice?
4. When is preallocation useful?
5. Why can returning a tiny subslice retain a large backing array?
