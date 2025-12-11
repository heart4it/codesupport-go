// Package result provides a generic Result[T, E] type for Go with a rich
// set of helper functions and methods. The API is influenced by common
// functional patterns and provides utilities for error-aware value handling.
//
// Each method includes a short example showing common usage.
package result

import (
	"fmt"

	"github.com/heart4.it/codesupport-go/option"
)

// Result represents a value that is either a success (Ok) containing a T
// or a failure (Err) containing an E. The ok flag disambiguates zero values.
//
// Example:
//
//	r := Ok[int, string](42)
//	fmt.Println(r.IsOk()) // true
type Result[T any, E any] struct {
	ok  bool
	val T
	err E
}

// Ok constructs a successful Result containing v.
//
// Example:
//
//	r := Ok[int, error](5)
func Ok[T any, E any](v T) Result[T, E] {
	var zero E
	return Result[T, E]{ok: true, val: v, err: zero}
}

// Err constructs a failed Result containing e.
//
// Example:
//
//	r := Err[int](fmt.Errorf("fail"))
func Err[T any, E any](e E) Result[T, E] {
	var zero T
	return Result[T, E]{ok: false, val: zero, err: e}
}

// IsOk returns true if the Result is a success.
//
// Example:
//
//	Ok[int, string](1).IsOk() // true
func (r Result[T, E]) IsOk() bool { return r.ok }

// IsErr returns true if the Result is a failure.
//
// Example:
//
//	Err[int]("bad").IsErr() // true
func (r Result[T, E]) IsErr() bool { return !r.ok }

// Unwrap returns the success value or panics if the Result is an error.
//
// Example:
//
//	v := Ok[int, string](3).Unwrap() // 3
func (r Result[T, E]) Unwrap() T {
	if !r.ok {
		panic(fmt.Sprintf("called Unwrap on Err: %v", r.err))
	}
	return r.val
}

// UnwrapErr returns the error value or panics if the Result is a success.
//
// Example:
//
//	e := Err[int]("oops").UnwrapErr() // "oops"
func (r Result[T, E]) UnwrapErr() E {
	if r.ok {
		panic("called UnwrapErr on Ok")
	}
	return r.err
}

// UnwrapOr returns the success value or the provided default if Err.
//
// Example:
//
//	Err[int]("x").UnwrapOr(7) // 7
func (r Result[T, E]) UnwrapOr(d T) T {
	if r.ok {
		return r.val
	}
	return d
}

// UnwrapOrElse returns the success value or the result of f(err) if Err.
//
// Example:
//
//	Err[int]("x").UnwrapOrElse(func(e string) int { return -1 }) // -1
func (r Result[T, E]) UnwrapOrElse(f func(E) T) T {
	if r.ok {
		return r.val
	}
	return f(r.err)
}

// Expect returns the success value or panics with the provided message.
//
// Example:
//
//	Ok[int, string](2).Expect("must be present") // 2
func (r Result[T, E]) Expect(msg string) T {
	if !r.ok {
		panic(msg)
	}
	return r.val
}

// ExpectErr returns the error value or panics with the provided message.
//
// Example:
//
//	Err[int]("nope").ExpectErr("expected err") // "nope"
func (r Result[T, E]) ExpectErr(msg string) E {
	if r.ok {
		panic(msg)
	}
	return r.err
}

// IntoOption converts Result[T,E] into option.Option[T] by dropping the error.
//
// Example:
//
//	opt := IntoOption(Ok[int, string](3)) // Some(3)
func IntoOption[T any, E any](r Result[T, E]) option.Option[T] {
	if r.ok {
		return option.Some(r.val)
	}
	return option.None[T]()
}

// FromOption converts option.Option[T] into Result[T,E], using err when None.
//
// Example:
//
//	r := FromOption(option.Some(4), fmt.Errorf("no")) // Ok(4)
func FromOption[T any, E any](o option.Option[T], err E) Result[T, E] {
	if o.IsSome() {
		return Ok[T, E](o.Unwrap())
	}
	return Err[T, E](err)
}

// Map applies f to the success value producing Result[U,E]. If Err, the
// error is propagated unchanged.
//
// Example:
//
//	r := Map(Ok[int, string](2), func(x int) int { return x * 3 }) // Ok(6)
func Map[T any, U any, E any](r Result[T, E], f func(T) U) Result[U, E] {
	if r.ok {
		return Ok[U, E](f(r.val))
	}
	return Err[U, E](r.err)
}

// MapErr maps the error value using f producing Result[T,F]. If Ok, value is
// propagated unchanged.
//
// Example:
//
//	r := MapErr(Err[int]("e"), func(s string) error { return fmt.Errorf(s) })
func MapErr[T any, E any, F any](r Result[T, E], f func(E) F) Result[T, F] {
	if r.ok {
		return Ok[T, F](r.val)
	}
	return Err[T, F](f(r.err))
}

// MapOr returns f(ok) if Ok, otherwise defaultValue.
//
// Example:
//
//	v := MapOr(Ok[int, string](3), 0, func(x int) int { return x*2 }) // 6
func MapOr[T any, U any, E any](r Result[T, E], defaultValue U, f func(T) U) U {
	if r.ok {
		return f(r.val)
	}
	return defaultValue
}

// MapOrElse returns f(ok) if Ok, otherwise defaultFn(err).
//
// Example:
//
//	v := MapOrElse(Err[int]("e"), func(s string) int { return -1 }, func(x int) int { return x*2 })
func MapOrElse[T any, U any, E any](r Result[T, E], defaultFn func(E) U, f func(T) U) U {
	if r.ok {
		return f(r.val)
	}
	return defaultFn(r.err)
}

// AndThen chains Result-producing functions. If Ok, applies f.
//
// Example:
//
//	r := AndThen(Ok[int, string](2), func(x int) Result[int, string] { return Ok[int, string](x*5) }) // Ok(10)
func AndThen[T any, U any, E any](r Result[T, E], f func(T) Result[U, E]) Result[U, E] {
	if r.ok {
		return f(r.val)
	}
	return Err[U, E](r.err)
}

// Or returns r if Ok otherwise r2.
//
// Example:
//
//	Or(Err[int]("a"), Ok[int, string](2)) // Ok(2)
func Or[T any, E any](r Result[T, E], r2 Result[T, E]) Result[T, E] {
	if r.ok {
		return r
	}
	return r2
}

// OrElse calls f(err) if Err, otherwise returns r.
//
// Example:
//
//	OrElse(Err[int]("e"), func(err string) Result[int, string] { return Ok[int, string](0) })
func OrElse[T any, E any](r Result[T, E], f func(E) Result[T, E]) Result[T, E] {
	if r.ok {
		return r
	}
	return f(r.err)
}

// Flatten collapses Result[Result[T,E],E] -> Result[T,E].
//
// Example:
//
//	Flatten(Ok[Result[int,string],string](Ok[int,string](3))) // Ok(3)
func Flatten[T any, E any](r Result[Result[T, E], E]) Result[T, E] {
	if r.ok {
		return r.val
	}
	return Err[T, E](r.err)
}

// Transpose converts Result[option.Option[T], E] -> option.Option[Result[T,E]].
//
// Example:
//
//	opt := Transpose(Ok[option.Option[int], string](option.Some(7))) // Some(Ok(7))
func Transpose[T any, E any](r Result[option.Option[T], E]) option.Option[Result[T, E]] {
	if r.IsErr() {
		return option.Some(Err[T, E](r.err))
	}
	opt := r.val
	if opt.IsNone() {
		return option.None[Result[T, E]]()
	}
	return option.Some(Ok[T, E](opt.Unwrap()))
}

// Inspect runs f with the Ok value and returns r unmodified.
//
// Example:
//
//	Inspect(Ok[int,string](4), func(x int){ fmt.Println(x) })
func Inspect[T any, E any](r Result[T, E], f func(T)) Result[T, E] {
	if r.ok {
		f(r.val)
	}
	return r
}

// InspectErr runs f with the Err value and returns r unmodified.
//
// Example:
//
//	InspectErr(Err[int]("e"), func(e string){ fmt.Println(e) })
func InspectErr[T any, E any](r Result[T, E], f func(E)) Result[T, E] {
	if !r.ok {
		f(r.err)
	}
	return r
}

// OkOr converts option.Option[T] to Result[T,E] using err when None.
//
// Example:
//
//	OkOr(option.Some(5), fmt.Errorf("no")) // Ok(5)
func OkOr[T any, E any](o option.Option[T], err E) Result[T, E] {
	if o.IsSome() {
		return Ok[T, E](o.Unwrap())
	}
	return Err[T, E](err)
}

// OkOrElse converts option.Option[T] to Result[T,E] using f() to produce error when None.
//
// Example:
//
//	OkOrElse(option.None[int](), func() error { return fmt.Errorf("no") })
func OkOrElse[T any, E any](o option.Option[T], f func() E) Result[T, E] {
	if o.IsSome() {
		return Ok[T, E](o.Unwrap())
	}
	return Err[T, E](f())
}

// Zip pairs two Ok results into a struct {A,B}. If either Err, returns Err.
//
// Example:
//
//	Zip(Ok[int,string](1), Ok[string,string]("hi")) // Ok({1, "hi"})
func Zip[T any, U any, E any](a Result[T, E], b Result[U, E]) Result[struct {
	A T
	B U
}, E] {
	if a.IsErr() {
		return Err[struct {
			A T
			B U
		}, E](a.err)
	}
	if b.IsErr() {
		return Err[struct {
			A T
			B U
		}, E](b.err)
	}
	return Ok[struct {
		A T
		B U
	}, E](struct {
		A T
		B U
	}{a.val, b.val})
}

// Unzip converts Result of pair into two Results.
//
// Example:
//
//	Unzip(Ok({1, "x"})) // (Ok(1), Ok("x"))
func Unzip[T any, U any, E any](r Result[struct {
	A T
	B U
}, E]) (Result[T, E], Result[U, E]) {
	if r.IsErr() {
		return Err[T, E](r.err), Err[U, E](r.err)
	}
	return Ok[T, E](r.val.A), Ok[U, E](r.val.B)
}

// Xor returns Ok if exactly one of the two Results is Ok.
//
// Example:
//
//	Xor(Ok(1), Err("e")) // Ok(1)
func Xor[T any, E any](a Result[T, E], b Result[T, E]) Result[T, E] {
	if a.IsOk() && !b.IsOk() {
		return a
	}
	if !a.IsOk() && b.IsOk() {
		return b
	}
	if a.IsErr() {
		return a
	}
	return Err[T, E](a.err)
}

// Replace replaces the value in Ok with v returning previous Result.
//
// Example:
//
//	r := Ok[int, string](1); old := Replace(&r, 2)
func Replace[T any, E any](r *Result[T, E], v T) Result[T, E] {
	old := *r
	*r = Ok[T, E](v)
	return old
}

// Take consumes r returning the original Result and leaving an Err inside r.
//
// Example:
//
//	r := Ok[int, string](3); old := Take(&r)
func Take[T any, E any](r *Result[T, E]) Result[T, E] { old := *r; *r = Err[T, E](r.err); return old }

// Reduce reduces the Result with seed and f when Ok; if Err returns seed.
//
// Example:
//
//	Reduce(Ok[int,string](2), 10, func(a,b int) int { return a+b }) // 12
func Reduce[T any, E any](r Result[T, E], seed T, f func(T, T) T) T {
	if r.ok {
		return f(seed, r.val)
	}
	return seed
}
