package result_test

import (
	"fmt"
	"testing"

	"github.com/heart4.it/codesupport-go/option"
	. "github.com/heart4.it/codesupport-go/result"
)

func TestOk(t *testing.T) {
	r := Ok[int, string](42)
	if !r.IsOk() {
		t.Errorf("Ok should create a successful Result")
	}
	if r.Unwrap() != 42 {
		t.Errorf("Expected 42, got %v", r.Unwrap())
	}
}

func TestErr(t *testing.T) {
	r := Err[int]("error message")
	if !r.IsErr() {
		t.Errorf("Err should create a failed Result")
	}
	if r.UnwrapErr() != "error message" {
		t.Errorf("Expected 'error message', got %v", r.UnwrapErr())
	}
}

func TestIsOk(t *testing.T) {
	t.Run("Ok returns true", func(t *testing.T) {
		r := Ok[int, string](1)
		if !r.IsOk() {
			t.Errorf("IsOk() should return true for Ok")
		}
	})

	t.Run("Err returns false", func(t *testing.T) {
		r := Err[int]("bad")
		if r.IsOk() {
			t.Errorf("IsOk() should return false for Err")
		}
	})
}

func TestIsErr(t *testing.T) {
	t.Run("Err returns true", func(t *testing.T) {
		r := Err[int]("bad")
		if !r.IsErr() {
			t.Errorf("IsErr() should return true for Err")
		}
	})

	t.Run("Ok returns false", func(t *testing.T) {
		r := Ok[int, string](1)
		if r.IsErr() {
			t.Errorf("IsErr() should return false for Ok")
		}
	})
}

func TestUnwrap(t *testing.T) {
	t.Run("Ok returns value", func(t *testing.T) {
		r := Ok[int, string](3)
		if r.Unwrap() != 3 {
			t.Errorf("Expected 3, got %v", r.Unwrap())
		}
	})

	t.Run("Err panics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("Expected panic for Unwrap on Err")
			}
		}()
		r := Err[int]("oops")
		_ = r.Unwrap()
	})
}

func TestUnwrapErr(t *testing.T) {
	t.Run("Err returns error", func(t *testing.T) {
		r := Err[int]("oops")
		if r.UnwrapErr() != "oops" {
			t.Errorf("Expected 'oops', got %v", r.UnwrapErr())
		}
	})

	t.Run("Ok panics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("Expected panic for UnwrapErr on Ok")
			}
		}()
		r := Ok[int, string](3)
		_ = r.UnwrapErr()
	})
}

func TestUnwrapOr(t *testing.T) {
	t.Run("Ok returns value", func(t *testing.T) {
		r := Ok[int, string](5)
		result := r.UnwrapOr(7)
		if result != 5 {
			t.Errorf("Expected 5, got %v", result)
		}
	})

	t.Run("Err returns default", func(t *testing.T) {
		r := Err[int]("x")
		result := r.UnwrapOr(7)
		if result != 7 {
			t.Errorf("Expected 7, got %v", result)
		}
	})
}

func TestUnwrapOrElse(t *testing.T) {
	t.Run("Ok returns value", func(t *testing.T) {
		r := Ok[int, string](5)
		result := r.UnwrapOrElse(func(e string) int { return -1 })
		if result != 5 {
			t.Errorf("Expected 5, got %v", result)
		}
	})

	t.Run("Err returns function result", func(t *testing.T) {
		r := Err[int]("x")
		result := r.UnwrapOrElse(func(e string) int {
			if e == "x" {
				return -2
			}
			return -1
		})
		if result != -2 {
			t.Errorf("Expected -2, got %v", result)
		}
	})
}

func TestExpect(t *testing.T) {
	t.Run("Ok returns value", func(t *testing.T) {
		r := Ok[int, string](2)
		result := r.Expect("must be present")
		if result != 2 {
			t.Errorf("Expected 2, got %v", result)
		}
	})

	t.Run("Err panics with message", func(t *testing.T) {
		defer func() {
			r := recover()
			if r != "custom error message" {
				t.Errorf("Expected panic with 'custom error message', got %v", r)
			}
		}()
		r := Err[int]("nope")
		_ = r.Expect("custom error message")
	})
}

func TestExpectErr(t *testing.T) {
	t.Run("Err returns error", func(t *testing.T) {
		r := Err[int]("nope")
		result := r.ExpectErr("expected err")
		if result != "nope" {
			t.Errorf("Expected 'nope', got %v", result)
		}
	})

	t.Run("Ok panics with message", func(t *testing.T) {
		defer func() {
			r := recover()
			if r != "should have error" {
				t.Errorf("Expected panic with 'should have error', got %v", r)
			}
		}()
		r := Ok[int, string](2)
		_ = r.ExpectErr("should have error")
	})
}

func TestIntoOption(t *testing.T) {
	t.Run("Ok becomes Some", func(t *testing.T) {
		r := Ok[int, string](3)
		opt := IntoOption(r)
		if !opt.IsSome() {
			t.Errorf("Expected Some, got None")
		}
		if opt.Unwrap() != 3 {
			t.Errorf("Expected 3, got %v", opt.Unwrap())
		}
	})

	t.Run("Err becomes None", func(t *testing.T) {
		r := Err[int]("error")
		opt := IntoOption(r)
		if !opt.IsNone() {
			t.Errorf("Expected None, got Some")
		}
	})
}

func TestFromOption(t *testing.T) {
	t.Run("Some becomes Ok", func(t *testing.T) {
		opt := option.Some(4)
		r := FromOption(opt, fmt.Errorf("no"))
		if !r.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if r.Unwrap() != 4 {
			t.Errorf("Expected 4, got %v", r.Unwrap())
		}
	})

	t.Run("None becomes Err", func(t *testing.T) {
		opt := option.None[int]()
		err := fmt.Errorf("no value")
		r := FromOption(opt, err)
		if !r.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if r.UnwrapErr() != err {
			t.Errorf("Expected 'no value' error, got %v", r.UnwrapErr())
		}
	})
}

func TestMap(t *testing.T) {
	t.Run("Ok maps value", func(t *testing.T) {
		r := Ok[int, string](2)
		mapped := Map(r, func(x int) int { return x * 3 })
		if !mapped.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if mapped.Unwrap() != 6 {
			t.Errorf("Expected 6, got %v", mapped.Unwrap())
		}
	})

	t.Run("Err propagates unchanged", func(t *testing.T) {
		r := Err[int]("original error")
		mapped := Map(r, func(x int) int { return x * 3 })
		if !mapped.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if mapped.UnwrapErr() != "original error" {
			t.Errorf("Expected 'original error', got %v", mapped.UnwrapErr())
		}
	})

	t.Run("Map changes type", func(t *testing.T) {
		r := Ok[int, string](5)
		mapped := Map(r, func(x int) string { return fmt.Sprintf("value: %d", x) })
		if !mapped.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if mapped.Unwrap() != "value: 5" {
			t.Errorf("Expected 'value: 5', got %v", mapped.Unwrap())
		}
	})
}

func TestMapErr(t *testing.T) {
	t.Run("Ok propagates unchanged", func(t *testing.T) {
		r := Ok[int, string](2)
		mapped := MapErr(r, func(s string) error { return fmt.Errorf("wrapped: %s", s) })
		if !mapped.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if mapped.Unwrap() != 2 {
			t.Errorf("Expected 2, got %v", mapped.Unwrap())
		}
	})

	t.Run("Err maps error", func(t *testing.T) {
		r := Err[int]("e")
		mapped := MapErr(r, func(s string) error { return fmt.Errorf("wrapped: %s", s) })
		if !mapped.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		err := mapped.UnwrapErr()
		if err.Error() != "wrapped: e" {
			t.Errorf("Expected 'wrapped: e', got %v", err)
		}
	})
}

func TestMapOr(t *testing.T) {
	t.Run("Ok uses function", func(t *testing.T) {
		r := Ok[int, string](3)
		result := MapOr(r, 0, func(x int) int { return x * 2 })
		if result != 6 {
			t.Errorf("Expected 6, got %v", result)
		}
	})

	t.Run("Err returns default", func(t *testing.T) {
		r := Err[int]("e")
		result := MapOr(r, 10, func(x int) int { return x * 2 })
		if result != 10 {
			t.Errorf("Expected 10, got %v", result)
		}
	})

	t.Run("MapOr with type conversion", func(t *testing.T) {
		r := Ok[int, string](5)
		result := MapOr(r, "default", func(x int) string { return fmt.Sprintf("%d", x) })
		if result != "5" {
			t.Errorf("Expected '5', got %v", result)
		}
	})
}

func TestMapOrElse(t *testing.T) {
	t.Run("Ok uses function", func(t *testing.T) {
		r := Ok[int, string](3)
		result := MapOrElse(r, func(s string) int { return -1 }, func(x int) int { return x * 2 })
		if result != 6 {
			t.Errorf("Expected 6, got %v", result)
		}
	})

	t.Run("Err uses default function", func(t *testing.T) {
		r := Err[int]("error")
		result := MapOrElse(r, func(s string) int {
			if s == "error" {
				return -2
			}
			return -1
		}, func(x int) int { return x * 2 })
		if result != -2 {
			t.Errorf("Expected -2, got %v", result)
		}
	})
}

func TestAndThen(t *testing.T) {
	t.Run("Ok chains successfully", func(t *testing.T) {
		r := Ok[int, string](2)
		chained := AndThen(r, func(x int) Result[int, string] { return Ok[int, string](x * 5) })
		if !chained.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if chained.Unwrap() != 10 {
			t.Errorf("Expected 10, got %v", chained.Unwrap())
		}
	})

	t.Run("Err propagates", func(t *testing.T) {
		r := Err[int]("chain error")
		chained := AndThen(r, func(x int) Result[int, string] { return Ok[int, string](x * 5) })
		if !chained.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if chained.UnwrapErr() != "chain error" {
			t.Errorf("Expected 'chain error', got %v", chained.UnwrapErr())
		}
	})

	t.Run("Chain can produce Err", func(t *testing.T) {
		r := Ok[int, string](2)
		chained := AndThen(r, func(x int) Result[int, string] {
			if x < 0 {
				return Ok[int, string](x * 5)
			}
			return Err[int]("x must be negative")
		})
		if !chained.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if chained.UnwrapErr() != "x must be negative" {
			t.Errorf("Expected 'x must be negative', got %v", chained.UnwrapErr())
		}
	})
}

func TestOr(t *testing.T) {
	t.Run("Ok returns itself", func(t *testing.T) {
		r1 := Ok[int, string](1)
		r2 := Ok[int, string](2)
		result := Or(r1, r2)
		if !result.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if result.Unwrap() != 1 {
			t.Errorf("Expected 1, got %v", result.Unwrap())
		}
	})

	t.Run("Err returns other", func(t *testing.T) {
		r1 := Err[int]("a")
		r2 := Ok[int, string](2)
		result := Or(r1, r2)
		if !result.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if result.Unwrap() != 2 {
			t.Errorf("Expected 2, got %v", result.Unwrap())
		}
	})

	t.Run("Both Err returns second", func(t *testing.T) {
		r1 := Err[int]("first")
		r2 := Err[int]("second")
		result := Or(r1, r2)
		if !result.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if result.UnwrapErr() != "second" {
			t.Errorf("Expected 'second', got %v", result.UnwrapErr())
		}
	})
}

func TestOrElse(t *testing.T) {
	t.Run("Ok returns itself", func(t *testing.T) {
		r := Ok[int, string](1)
		result := OrElse(r, func(err string) Result[int, string] { return Ok[int, string](0) })
		if !result.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if result.Unwrap() != 1 {
			t.Errorf("Expected 1, got %v", result.Unwrap())
		}
	})

	t.Run("Err uses function", func(t *testing.T) {
		r := Err[int]("e")
		result := OrElse(r, func(err string) Result[int, string] {
			if err == "e" {
				return Ok[int, string](99)
			}
			return Err[int]("unhandled")
		})
		if !result.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if result.Unwrap() != 99 {
			t.Errorf("Expected 99, got %v", result.Unwrap())
		}
	})
}

func TestFlatten(t *testing.T) {
	t.Run("Ok inner Ok", func(t *testing.T) {
		inner := Ok[int, string](42)
		outer := Ok[Result[int, string], string](inner)
		flattened := Flatten(outer)
		if !flattened.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if flattened.Unwrap() != 42 {
			t.Errorf("Expected 42, got %v", flattened.Unwrap())
		}
	})

	t.Run("Ok inner Err", func(t *testing.T) {
		inner := Err[int]("inner error")
		outer := Ok[Result[int, string], string](inner)
		flattened := Flatten(outer)
		if !flattened.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if flattened.UnwrapErr() != "inner error" {
			t.Errorf("Expected 'inner error', got %v", flattened.UnwrapErr())
		}
	})

	t.Run("Err outer", func(t *testing.T) {
		outer := Err[Result[int, string]]("outer error")
		flattened := Flatten(outer)
		if !flattened.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if flattened.UnwrapErr() != "outer error" {
			t.Errorf("Expected 'outer error', got %v", flattened.UnwrapErr())
		}
	})
}

func TestTranspose(t *testing.T) {
	t.Run("Ok Some", func(t *testing.T) {
		r := Ok[option.Option[int], string](option.Some(7))
		opt := Transpose(r)
		if !opt.IsSome() {
			t.Errorf("Expected Some, got None")
		}
		inner := opt.Unwrap()
		if !inner.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if inner.Unwrap() != 7 {
			t.Errorf("Expected 7, got %v", inner.Unwrap())
		}
	})

	t.Run("Ok None", func(t *testing.T) {
		r := Ok[option.Option[int], string](option.None[int]())
		opt := Transpose(r)
		if !opt.IsNone() {
			t.Errorf("Expected None, got Some")
		}
	})

	t.Run("Err", func(t *testing.T) {
		r := Err[option.Option[int]]("transpose error")
		opt := Transpose(r)
		if !opt.IsSome() {
			t.Errorf("Expected Some, got None")
		}
		inner := opt.Unwrap()
		if !inner.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if inner.UnwrapErr() != "transpose error" {
			t.Errorf("Expected 'transpose error', got %v", inner.UnwrapErr())
		}
	})
}

func TestInspect(t *testing.T) {
	t.Run("Ok calls function", func(t *testing.T) {
		called := false
		value := 0
		r := Ok[int, string](4)
		result := Inspect(r, func(x int) {
			called = true
			value = x
		})
		if !called {
			t.Errorf("Inspect function should have been called")
		}
		if value != 4 {
			t.Errorf("Expected 4, got %v", value)
		}
		if !result.IsOk() || result.Unwrap() != 4 {
			t.Errorf("Result should be unchanged")
		}
	})

	t.Run("Err does not call function", func(t *testing.T) {
		called := false
		r := Err[int]("e")
		result := Inspect(r, func(x int) {
			called = true
		})
		if called {
			t.Errorf("Inspect function should not have been called for Err")
		}
		if !result.IsErr() || result.UnwrapErr() != "e" {
			t.Errorf("Result should be unchanged")
		}
	})
}

func TestInspectErr(t *testing.T) {
	t.Run("Err calls function", func(t *testing.T) {
		called := false
		errMsg := ""
		r := Err[int]("e")
		result := InspectErr(r, func(e string) {
			called = true
			errMsg = e
		})
		if !called {
			t.Errorf("InspectErr function should have been called")
		}
		if errMsg != "e" {
			t.Errorf("Expected 'e', got %v", errMsg)
		}
		if !result.IsErr() || result.UnwrapErr() != "e" {
			t.Errorf("Result should be unchanged")
		}
	})

	t.Run("Ok does not call function", func(t *testing.T) {
		called := false
		r := Ok[int, string](4)
		result := InspectErr(r, func(e string) {
			called = true
		})
		if called {
			t.Errorf("InspectErr function should not have been called for Ok")
		}
		if !result.IsOk() || result.Unwrap() != 4 {
			t.Errorf("Result should be unchanged")
		}
	})
}

func TestOkOr(t *testing.T) {
	t.Run("Some becomes Ok", func(t *testing.T) {
		opt := option.Some(5)
		r := OkOr(opt, fmt.Errorf("no"))
		if !r.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if r.Unwrap() != 5 {
			t.Errorf("Expected 5, got %v", r.Unwrap())
		}
	})

	t.Run("None becomes Err", func(t *testing.T) {
		opt := option.None[int]()
		err := fmt.Errorf("no value")
		r := OkOr(opt, err)
		if !r.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if r.UnwrapErr() != err {
			t.Errorf("Expected error, got %v", r.UnwrapErr())
		}
	})
}

func TestOkOrElse(t *testing.T) {
	t.Run("Some becomes Ok", func(t *testing.T) {
		opt := option.Some(5)
		r := OkOrElse(opt, func() error { return fmt.Errorf("no") })
		if !r.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if r.Unwrap() != 5 {
			t.Errorf("Expected 5, got %v", r.Unwrap())
		}
	})

	t.Run("None uses function", func(t *testing.T) {
		opt := option.None[int]()
		r := OkOrElse(opt, func() error {
			return fmt.Errorf("custom error from function")
		})
		if !r.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		err := r.UnwrapErr()
		if err.Error() != "custom error from function" {
			t.Errorf("Expected 'custom error from function', got %v", err)
		}
	})
}

func TestZip(t *testing.T) {
	t.Run("Both Ok", func(t *testing.T) {
		a := Ok[int, string](1)
		b := Ok[string, string]("hi")
		zipped := Zip(a, b)
		if !zipped.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		value := zipped.Unwrap()
		if value.A != 1 || value.B != "hi" {
			t.Errorf("Expected {1, 'hi'}, got {%v, %v}", value.A, value.B)
		}
	})

	t.Run("First Err", func(t *testing.T) {
		a := Err[int]("first error")
		b := Ok[string, string]("hi")
		zipped := Zip(a, b)
		if !zipped.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if zipped.UnwrapErr() != "first error" {
			t.Errorf("Expected 'first error', got %v", zipped.UnwrapErr())
		}
	})

	t.Run("Second Err", func(t *testing.T) {
		a := Ok[int, string](1)
		b := Err[string]("second error")
		zipped := Zip(a, b)
		if !zipped.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if zipped.UnwrapErr() != "second error" {
			t.Errorf("Expected 'second error', got %v", zipped.UnwrapErr())
		}
	})

	t.Run("Both Err returns first error", func(t *testing.T) {
		a := Err[int]("first error")
		b := Err[string]("second error")
		zipped := Zip(a, b)
		if !zipped.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if zipped.UnwrapErr() != "first error" {
			t.Errorf("Expected 'first error', got %v", zipped.UnwrapErr())
		}
	})
}

func TestUnzip(t *testing.T) {
	t.Run("Ok", func(t *testing.T) {
		r := Ok[struct {
			A int
			B string
		}, string](struct {
			A int
			B string
		}{1, "x"})
		a, b := Unzip(r)
		if !a.IsOk() || a.Unwrap() != 1 {
			t.Errorf("Expected Ok(1), got %v", a)
		}
		if !b.IsOk() || b.Unwrap() != "x" {
			t.Errorf("Expected Ok('x'), got %v", b)
		}
	})

	t.Run("Err", func(t *testing.T) {
		r := Err[struct {
			A int
			B string
		}]("unzip error")
		a, b := Unzip(r)
		if !a.IsErr() || a.UnwrapErr() != "unzip error" {
			t.Errorf("Expected Err('unzip error'), got %v", a)
		}
		if !b.IsErr() || b.UnwrapErr() != "unzip error" {
			t.Errorf("Expected Err('unzip error'), got %v", b)
		}
	})
}

func TestXor(t *testing.T) {
	t.Run("Ok and Err returns Ok", func(t *testing.T) {
		a := Ok[int, string](1)
		b := Err[int]("e")
		result := Xor(a, b)
		if !result.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if result.Unwrap() != 1 {
			t.Errorf("Expected 1, got %v", result.Unwrap())
		}
	})

	t.Run("Err and Ok returns Ok", func(t *testing.T) {
		a := Err[int]("e")
		b := Ok[int, string](2)
		result := Xor(a, b)
		if !result.IsOk() {
			t.Errorf("Expected Ok, got Err")
		}
		if result.Unwrap() != 2 {
			t.Errorf("Expected 2, got %v", result.Unwrap())
		}
	})

	t.Run("Both Ok returns Err", func(t *testing.T) {
		a := Ok[int, string](1)
		b := Ok[int, string](2)
		result := Xor(a, b)
		if !result.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		// Should return Err from first when both are Ok
	})

	t.Run("Both Err returns first Err", func(t *testing.T) {
		a := Err[int]("first")
		b := Err[int]("second")
		result := Xor(a, b)
		if !result.IsErr() {
			t.Errorf("Expected Err, got Ok")
		}
		if result.UnwrapErr() != "first" {
			t.Errorf("Expected 'first', got %v", result.UnwrapErr())
		}
	})
}

func TestReplace(t *testing.T) {
	t.Run("Replace Ok", func(t *testing.T) {
		r := Ok[int, string](1)
		old := Replace(&r, 2)
		if !old.IsOk() || old.Unwrap() != 1 {
			t.Errorf("Old value should be Ok(1), got %v", old)
		}
		if !r.IsOk() || r.Unwrap() != 2 {
			t.Errorf("New value should be Ok(2), got %v", r)
		}
	})

	t.Run("Replace Err", func(t *testing.T) {
		r := Err[int]("original")
		old := Replace(&r, 2)
		if !old.IsErr() || old.UnwrapErr() != "original" {
			t.Errorf("Old value should be Err('original'), got %v", old)
		}
		if !r.IsOk() || r.Unwrap() != 2 {
			t.Errorf("New value should be Ok(2), got %v", r)
		}
	})
}

func TestTake(t *testing.T) {
	t.Run("Take Ok", func(t *testing.T) {
		r := Ok[int, string](3)
		old := Take(&r)
		if !old.IsOk() || old.Unwrap() != 3 {
			t.Errorf("Taken value should be Ok(3), got %v", old)
		}
		if !r.IsErr() {
			t.Errorf("Original should now be Err, got %v", r)
		}
	})

	t.Run("Take Err", func(t *testing.T) {
		r := Err[int]("error")
		old := Take(&r)
		if !old.IsErr() || old.UnwrapErr() != "error" {
			t.Errorf("Taken value should be Err('error'), got %v", old)
		}
		if !r.IsErr() {
			t.Errorf("Original should still be Err, got %v", r)
		}
	})
}

func TestReduce(t *testing.T) {
	t.Run("Reduce Ok", func(t *testing.T) {
		r := Ok[int, string](2)
		result := Reduce(r, 10, func(a, b int) int { return a + b })
		if result != 12 {
			t.Errorf("Expected 12, got %v", result)
		}
	})

	t.Run("Reduce Err returns seed", func(t *testing.T) {
		r := Err[int]("error")
		result := Reduce(r, 10, func(a, b int) int { return a + b })
		if result != 10 {
			t.Errorf("Expected 10, got %v", result)
		}
	})

	t.Run("Reduce with multiplication", func(t *testing.T) {
		r := Ok[int, string](5)
		result := Reduce(r, 2, func(a, b int) int { return a * b })
		if result != 10 {
			t.Errorf("Expected 10, got %v", result)
		}
	})
}
