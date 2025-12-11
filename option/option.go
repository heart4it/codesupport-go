// Package option provides a generic Option[T] type: Some(T) or None.
// Each method includes a short inline example showing common usage.
//
// Note: This package intentionally does NOT reference a Result type to avoid
// import cycles. If you need conversions between Option and Result, implement
// them in the package that owns Result (call it result.FromOption / result.IntoOption).
package option

// Option represents an optional value: Some(T) or None.
type Option[T any] struct {
	val T
	ok  bool
}

// Some creates an Option containing v.
//
// Example:
//   o := Some(42)
//   _ = o // Some(42)
func Some[T any](v T) Option[T] { return Option[T]{val: v, ok: true} }

// None creates an empty Option.
//
// Example:
//   o := None[int]()
//   _ = o // None
func None[T any]() Option[T] { var zero T; return Option[T]{val: zero, ok: false} }

// IsSome returns true if the Option contains a value.
//
// Example:
//   Some(1).IsSome() // true
func (o Option[T]) IsSome() bool { return o.ok }

// IsNone returns true if the Option is empty.
//
// Example:
//   None[int]().IsNone() // true
func (o Option[T]) IsNone() bool { return !o.ok }

// IsSomeAnd returns true if Option is Some and predicate returns true.
//
// Example:
//   Some(4).IsSomeAnd(func(x int) bool { return x%2 == 0 }) // true
func (o Option[T]) IsSomeAnd(pred func(T) bool) bool { return o.ok && pred(o.val) }

// Unwrap returns the contained value or panics if None.
//
// Example:
//   v := Some(3).Unwrap() // 3
func (o Option[T]) Unwrap() T {
	if !o.ok {
		panic("called Unwrap on None")
	}
	return o.val
}

// UnwrapOr returns the contained value or defaultVal if None.
//
// Example:
//   v := None[int]().UnwrapOr(7) // 7
func (o Option[T]) UnwrapOr(defaultVal T) T {
	if o.ok {
		return o.val
	}
	return defaultVal
}

// UnwrapOrElse returns the value or computes it with f when None.
//
// Example:
//   v := None[int]().UnwrapOrElse(func() int { return 9 }) // 9
func (o Option[T]) UnwrapOrElse(f func() T) T {
	if o.ok {
		return o.val
	}
	return f()
}

// UnwrapOrDefault returns the contained value or zero value of T.
//
// Example:
//   v := None[int]().UnwrapOrDefault() // 0
func (o Option[T]) UnwrapOrDefault() T {
	if o.ok {
		return o.val
	}
	var zero T
	return zero
}

// Expect returns the value or panics with msg if None.
//
// Example:
//   v := Some(5).Expect("must be present") // 5
func (o Option[T]) Expect(msg string) T {
	if !o.ok {
		panic(msg)
	}
	return o.val
}

// Take removes the value from the Option, returning it as Some and leaving None.
//
// Example:
//   o := Some(4)
//   old := o.Take() // old = Some(4); o becomes None
func (o *Option[T]) Take() Option[T] {
	old := *o
	*o = None[T]()
	return old
}

// Insert inserts v into the option, returning a pointer to the stored value.
// If option was Some, its value is replaced.
//
// Example:
//   o := None[int]()
//   p := o.Insert(10)
//   *p == 10
func (o *Option[T]) Insert(v T) *T {
	*o = Some(v)
	return &o.val
}

// Replace replaces the current value with v, returning the previous Option.
//
// Example:
//   o := Some(1)
//   prev := o.Replace(2) // prev = Some(1); o = Some(2)
func (o *Option[T]) Replace(v T) Option[T] {
	old := *o
	*o = Some(v)
	return old
}

// GetOrInsert returns pointer to value; if None, inserts v and returns pointer.
//
// Example:
//   o := None[int]()
//   p := o.GetOrInsert(3) // *p == 3
func (o *Option[T]) GetOrInsert(v T) *T {
	if !o.ok {
		*o = Some(v)
	}
	return &o.val
}

// GetOrInsertDefault inserts and returns pointer to zero value when None.
//
// Example:
//   o := None[int]()
//   p := o.GetOrInsertDefault() // *p == 0
func (o *Option[T]) GetOrInsertDefault() *T {
	if !o.ok {
		var zero T
		*o = Some(zero)
	}
	return &o.val
}

// GetOrInsertWith inserts f() when None and returns pointer to value.
//
// Example:
//   o := None[int]()
//   p := o.GetOrInsertWith(func() int { return 8 }) // *p == 8
func (o *Option[T]) GetOrInsertWith(f func() T) *T {
	if !o.ok {
		*o = Some(f())
	}
	return &o.val
}

// Filter keeps the Option if pred(value) is true, otherwise returns None.
//
// Example:
//   Some(4).Filter(func(x int) bool { return x%2==0 }) // Some(4)
//   Some(3).Filter(func(x int) bool { return x%2==0 }) // None
func (o Option[T]) Filter(pred func(T) bool) Option[T] {
	if o.ok && pred(o.val) {
		return o
	}
	return None[T]()
}

// Xor returns Some if exactly one of the options is Some, otherwise None.
//
// Example:
//   Xor(Some(1), None[int]()) // Some(1)
//   Xor(Some(1), Some(2)) // None
func Xor[T any](a, b Option[T]) Option[T] {
	if a.ok && !b.ok {
		return a
	}
	if !a.ok && b.ok {
		return b
	}
	return None[T]()
}

// Zip combines two Options into one Option of pair if both are Some.
//
// Example:
//   Zip(Some(1), Some(\"a\")) // Some({1, \"a\"})
func Zip[T any, U any](a Option[T], b Option[U]) Option[struct {
	A T
	B U
}] {
	if a.ok && b.ok {
		return Some(struct {
			A T
			B U
		}{a.val, b.val})
	}
	return None[struct {
		A T
		B U
	}]()
}

// ZipWith combines two Options with function f when both are Some.
//
// Example:
//   ZipWith(Some(2), Some(3), func(a,b int) int { return a+b }) // Some(5)
func ZipWith[T any, U any, R any](a Option[T], b Option[U], f func(T, U) R) Option[R] {
	if a.ok && b.ok {
		return Some(f(a.val, b.val))
	}
	return None[R]()
}

// Unzip converts Option of pair into two Options.
//
// Example:
//   a,b := Unzip(Some(struct{A int; B string}{1, \"x\"}))
//   // a = Some(1); b = Some(\"x\")
func Unzip[T any, U any](o Option[struct {
	A T
	B U
}]) (Option[T], Option[U]) {
	if !o.ok {
		return None[T](), None[U]()
	}
	return Some(o.val.A), Some(o.val.B)
}

// MapOption applies f to the value when Some producing Option[U].
//
// Example:
//   MapOption(Some(3), func(x int) int { return x*2 }) // Some(6)
func MapOption[T any, U any](o Option[T], f func(T) U) Option[U] {
	if o.ok {
		return Some(f(o.val))
	}
	return None[U]()
}

// AndThenOption applies f to the value when Some producing Option[U].
//
// Example:
//   AndThenOption(Some(2), func(x int) Option[int] { return Some(x+1) }) // Some(3)
func AndThenOption[T any, U any](o Option[T], f func(T) Option[U]) Option[U] {
	if o.ok {
		return f(o.val)
	}
	return None[U]()
}

// ReduceOption reduces Option with seed and f when Some; if None returns seed.
//
// Example:
//   ReduceOption(Some(3), 10, func(a,b int) int { return a+b }) // 13
func ReduceOption[T any](o Option[T], seed T, f func(T, T) T) T {
	if o.ok {
		return f(seed, o.val)
	}
	return seed
}

// Flatten removes one level of Option nesting: Option[Option[T]] -> Option[T].
//
// Example:
//   Flatten(Some(Some(3))) // Some(3)
func Flatten[T any](o Option[Option[T]]) Option[T] {
	if o.ok {
		return o.val
	}
	return None[T]()
}

// Inspect runs f for side-effects when Some and returns the original Option.
//
// Example:
//   Inspect(Some(5), func(v int){ fmt.Println(v) }) // prints 5
func Inspect[T any](o Option[T], f func(T)) Option[T] {
	if o.ok {
		f(o.val)
	}
	return o
}

// ReplaceIf replaces the value only when pred returns true. Returns previous Option.
//
// Example:
//   o := Some(2)
//   prev := o.ReplaceIf(func(v int) bool { return v%2==0 }, 10)
//   // prev = Some(2); o = Some(10)
func (o *Option[T]) ReplaceIf(pred func(T) bool, v T) Option[T] {
	old := *o
	if o.ok && pred(o.val) {
		*o = Some(v)
	}
	return old
}

// ToSlice converts Option to a slice of 0 or 1 elements.
//
// Example:
//   ToSlice(Some(2)) // []int{2}
//   ToSlice(None[int]()) // []int{}
func ToSlice[T any](o Option[T]) []T {
	if o.ok {
		return []T{o.val}
	}
	return nil
}
