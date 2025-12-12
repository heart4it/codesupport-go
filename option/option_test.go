package option_test

import (
	"fmt"
	"testing"

	. "github.com/heart4.it/codesupport-go/option"
)

func TestSome(t *testing.T) {
	o := Some(42)
	if !o.IsSome() {
		t.Errorf("Some should create a Some Option")
	}
	if o.Unwrap() != 42 {
		t.Errorf("Expected 42, got %v", o.Unwrap())
	}
}

func TestNone(t *testing.T) {
	o := None[int]()
	if !o.IsNone() {
		t.Errorf("None should create a None Option")
	}
}

func TestIsSome(t *testing.T) {
	t.Run("Some returns true", func(t *testing.T) {
		o := Some(1)
		if !o.IsSome() {
			t.Errorf("IsSome() should return true for Some")
		}
	})

	t.Run("None returns false", func(t *testing.T) {
		o := None[int]()
		if o.IsSome() {
			t.Errorf("IsSome() should return false for None")
		}
	})
}

func TestIsNone(t *testing.T) {
	t.Run("None returns true", func(t *testing.T) {
		o := None[int]()
		if !o.IsNone() {
			t.Errorf("IsNone() should return true for None")
		}
	})

	t.Run("Some returns false", func(t *testing.T) {
		o := Some(1)
		if o.IsNone() {
			t.Errorf("IsNone() should return false for Some")
		}
	})
}

func TestIsSomeAnd(t *testing.T) {
	t.Run("Some and predicate true", func(t *testing.T) {
		o := Some(4)
		result := o.IsSomeAnd(func(x int) bool { return x%2 == 0 })
		if !result {
			t.Errorf("IsSomeAnd should return true when predicate matches")
		}
	})

	t.Run("Some and predicate false", func(t *testing.T) {
		o := Some(3)
		result := o.IsSomeAnd(func(x int) bool { return x%2 == 0 })
		if result {
			t.Errorf("IsSomeAnd should return false when predicate doesn't match")
		}
	})

	t.Run("None always returns false", func(t *testing.T) {
		o := None[int]()
		result := o.IsSomeAnd(func(x int) bool { return true })
		if result {
			t.Errorf("IsSomeAnd should return false for None")
		}
	})
}

func TestUnwrap(t *testing.T) {
	t.Run("Some returns value", func(t *testing.T) {
		o := Some(3)
		if o.Unwrap() != 3 {
			t.Errorf("Expected 3, got %v", o.Unwrap())
		}
	})

	t.Run("None panics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("Expected panic for Unwrap on None")
			}
		}()
		o := None[int]()
		_ = o.Unwrap()
	})
}

func TestUnwrapOr(t *testing.T) {
	t.Run("Some returns value", func(t *testing.T) {
		o := Some(5)
		result := o.UnwrapOr(7)
		if result != 5 {
			t.Errorf("Expected 5, got %v", result)
		}
	})

	t.Run("None returns default", func(t *testing.T) {
		o := None[int]()
		result := o.UnwrapOr(7)
		if result != 7 {
			t.Errorf("Expected 7, got %v", result)
		}
	})
}

func TestUnwrapOrElse(t *testing.T) {
	t.Run("Some returns value", func(t *testing.T) {
		o := Some(5)
		result := o.UnwrapOrElse(func() int { return 9 })
		if result != 5 {
			t.Errorf("Expected 5, got %v", result)
		}
	})

	t.Run("None returns function result", func(t *testing.T) {
		o := None[int]()
		called := false
		result := o.UnwrapOrElse(func() int {
			called = true
			return 9
		})
		if !called {
			t.Errorf("Function should have been called for None")
		}
		if result != 9 {
			t.Errorf("Expected 9, got %v", result)
		}
	})
}

func TestUnwrapOrDefault(t *testing.T) {
	t.Run("Some returns value", func(t *testing.T) {
		o := Some(5)
		result := o.UnwrapOrDefault()
		if result != 5 {
			t.Errorf("Expected 5, got %v", result)
		}
	})

	t.Run("None returns zero value", func(t *testing.T) {
		o := None[int]()
		result := o.UnwrapOrDefault()
		if result != 0 {
			t.Errorf("Expected 0, got %v", result)
		}
	})

	t.Run("None returns zero value for string", func(t *testing.T) {
		o := None[string]()
		result := o.UnwrapOrDefault()
		if result != "" {
			t.Errorf("Expected empty string, got %v", result)
		}
	})

	t.Run("None returns zero value for pointer", func(t *testing.T) {
		o := None[*int]()
		result := o.UnwrapOrDefault()
		if result != nil {
			t.Errorf("Expected nil, got %v", result)
		}
	})
}

func TestExpect(t *testing.T) {
	t.Run("Some returns value", func(t *testing.T) {
		o := Some(5)
		result := o.Expect("must be present")
		if result != 5 {
			t.Errorf("Expected 5, got %v", result)
		}
	})

	t.Run("None panics with message", func(t *testing.T) {
		defer func() {
			r := recover()
			if r != "custom error message" {
				t.Errorf("Expected panic with 'custom error message', got %v", r)
			}
		}()
		o := None[int]()
		_ = o.Expect("custom error message")
	})
}

func TestTake(t *testing.T) {
	t.Run("Take from Some", func(t *testing.T) {
		o := Some(4)
		old := o.Take()
		if !old.IsSome() || old.Unwrap() != 4 {
			t.Errorf("Taken value should be Some(4), got %v", old)
		}
		if !o.IsNone() {
			t.Errorf("Original should now be None, got %v", o)
		}
	})

	t.Run("Take from None", func(t *testing.T) {
		o := None[int]()
		old := o.Take()
		if !old.IsNone() {
			t.Errorf("Taken value should be None, got %v", old)
		}
		if !o.IsNone() {
			t.Errorf("Original should still be None, got %v", o)
		}
	})
}

func TestInsert(t *testing.T) {
	t.Run("Insert into None", func(t *testing.T) {
		o := None[int]()
		p := o.Insert(10)
		if !o.IsSome() || o.Unwrap() != 10 {
			t.Errorf("Option should be Some(10), got %v", o)
		}
		if *p != 10 {
			t.Errorf("Pointer should point to 10, got %v", *p)
		}
		*p = 20
		if o.Unwrap() != 20 {
			t.Errorf("Modifying pointer should update Option")
		}
	})

	t.Run("Insert replaces Some", func(t *testing.T) {
		o := Some(5)
		p := o.Insert(10)
		if !o.IsSome() || o.Unwrap() != 10 {
			t.Errorf("Option should be Some(10), got %v", o)
		}
		if *p != 10 {
			t.Errorf("Pointer should point to 10, got %v", *p)
		}
	})
}

func TestReplace(t *testing.T) {
	t.Run("Replace Some", func(t *testing.T) {
		o := Some(1)
		prev := o.Replace(2)
		if !prev.IsSome() || prev.Unwrap() != 1 {
			t.Errorf("Previous value should be Some(1), got %v", prev)
		}
		if !o.IsSome() || o.Unwrap() != 2 {
			t.Errorf("New value should be Some(2), got %v", o)
		}
	})

	t.Run("Replace None", func(t *testing.T) {
		o := None[int]()
		prev := o.Replace(2)
		if !prev.IsNone() {
			t.Errorf("Previous value should be None, got %v", prev)
		}
		if !o.IsSome() || o.Unwrap() != 2 {
			t.Errorf("New value should be Some(2), got %v", o)
		}
	})
}

func TestGetOrInsert(t *testing.T) {
	t.Run("GetOrInsert on None", func(t *testing.T) {
		o := None[int]()
		p := o.GetOrInsert(3)
		if !o.IsSome() || o.Unwrap() != 3 {
			t.Errorf("Option should be Some(3), got %v", o)
		}
		if *p != 3 {
			t.Errorf("Pointer should point to 3, got %v", *p)
		}
	})

	t.Run("GetOrInsert on Some", func(t *testing.T) {
		o := Some(5)
		p := o.GetOrInsert(3)
		if !o.IsSome() || o.Unwrap() != 5 {
			t.Errorf("Option should still be Some(5), got %v", o)
		}
		if *p != 5 {
			t.Errorf("Pointer should point to 5, got %v", *p)
		}
	})
}

func TestGetOrInsertDefault(t *testing.T) {
	t.Run("GetOrInsertDefault on None", func(t *testing.T) {
		o := None[int]()
		p := o.GetOrInsertDefault()
		if !o.IsSome() || o.Unwrap() != 0 {
			t.Errorf("Option should be Some(0), got %v", o)
		}
		if *p != 0 {
			t.Errorf("Pointer should point to 0, got %v", *p)
		}
	})

	t.Run("GetOrInsertDefault on Some", func(t *testing.T) {
		o := Some(5)
		p := o.GetOrInsertDefault()
		if !o.IsSome() || o.Unwrap() != 5 {
			t.Errorf("Option should still be Some(5), got %v", o)
		}
		if *p != 5 {
			t.Errorf("Pointer should point to 5, got %v", *p)
		}
	})
}

func TestGetOrInsertWith(t *testing.T) {
	t.Run("GetOrInsertWith on None", func(t *testing.T) {
		o := None[int]()
		called := false
		p := o.GetOrInsertWith(func() int {
			called = true
			return 8
		})
		if !called {
			t.Errorf("Function should have been called")
		}
		if !o.IsSome() || o.Unwrap() != 8 {
			t.Errorf("Option should be Some(8), got %v", o)
		}
		if *p != 8 {
			t.Errorf("Pointer should point to 8, got %v", *p)
		}
	})

	t.Run("GetOrInsertWith on Some", func(t *testing.T) {
		o := Some(5)
		called := false
		p := o.GetOrInsertWith(func() int {
			called = true
			return 8
		})
		if called {
			t.Errorf("Function should not have been called")
		}
		if !o.IsSome() || o.Unwrap() != 5 {
			t.Errorf("Option should still be Some(5), got %v", o)
		}
		if *p != 5 {
			t.Errorf("Pointer should point to 5, got %v", *p)
		}
	})
}

func TestFilter(t *testing.T) {
	t.Run("Filter keeps when predicate true", func(t *testing.T) {
		o := Some(4)
		filtered := o.Filter(func(x int) bool { return x%2 == 0 })
		if !filtered.IsSome() || filtered.Unwrap() != 4 {
			t.Errorf("Should keep Some(4), got %v", filtered)
		}
	})

	t.Run("Filter discards when predicate false", func(t *testing.T) {
		o := Some(3)
		filtered := o.Filter(func(x int) bool { return x%2 == 0 })
		if !filtered.IsNone() {
			t.Errorf("Should become None, got %v", filtered)
		}
	})

	t.Run("Filter None stays None", func(t *testing.T) {
		o := None[int]()
		filtered := o.Filter(func(x int) bool { return true })
		if !filtered.IsNone() {
			t.Errorf("None should stay None, got %v", filtered)
		}
	})
}

func TestXor(t *testing.T) {
	t.Run("Some and None returns Some", func(t *testing.T) {
		a := Some(1)
		b := None[int]()
		result := Xor(a, b)
		if !result.IsSome() || result.Unwrap() != 1 {
			t.Errorf("Expected Some(1), got %v", result)
		}
	})

	t.Run("None and Some returns Some", func(t *testing.T) {
		a := None[int]()
		b := Some(2)
		result := Xor(a, b)
		if !result.IsSome() || result.Unwrap() != 2 {
			t.Errorf("Expected Some(2), got %v", result)
		}
	})

	t.Run("Both Some returns None", func(t *testing.T) {
		a := Some(1)
		b := Some(2)
		result := Xor(a, b)
		if !result.IsNone() {
			t.Errorf("Expected None, got %v", result)
		}
	})

	t.Run("Both None returns None", func(t *testing.T) {
		a := None[int]()
		b := None[int]()
		result := Xor(a, b)
		if !result.IsNone() {
			t.Errorf("Expected None, got %v", result)
		}
	})
}

func TestZip(t *testing.T) {
	t.Run("Both Some", func(t *testing.T) {
		a := Some(1)
		b := Some("a")
		zipped := Zip(a, b)
		if !zipped.IsSome() {
			t.Errorf("Expected Some, got None")
		}
		value := zipped.Unwrap()
		if value.A != 1 || value.B != "a" {
			t.Errorf("Expected {1, 'a'}, got {%v, %v}", value.A, value.B)
		}
	})

	t.Run("First None", func(t *testing.T) {
		a := None[int]()
		b := Some("a")
		zipped := Zip(a, b)
		if !zipped.IsNone() {
			t.Errorf("Expected None, got Some")
		}
	})

	t.Run("Second None", func(t *testing.T) {
		a := Some(1)
		b := None[string]()
		zipped := Zip(a, b)
		if !zipped.IsNone() {
			t.Errorf("Expected None, got Some")
		}
	})

	t.Run("Both None", func(t *testing.T) {
		a := None[int]()
		b := None[string]()
		zipped := Zip(a, b)
		if !zipped.IsNone() {
			t.Errorf("Expected None, got Some")
		}
	})
}

func TestZipWith(t *testing.T) {
	t.Run("Both Some", func(t *testing.T) {
		a := Some(2)
		b := Some(3)
		zipped := ZipWith(a, b, func(a, b int) int { return a + b })
		if !zipped.IsSome() || zipped.Unwrap() != 5 {
			t.Errorf("Expected Some(5), got %v", zipped)
		}
	})

	t.Run("First None", func(t *testing.T) {
		a := None[int]()
		b := Some(3)
		zipped := ZipWith(a, b, func(a, b int) int { return a + b })
		if !zipped.IsNone() {
			t.Errorf("Expected None, got %v", zipped)
		}
	})

	t.Run("Second None", func(t *testing.T) {
		a := Some(2)
		b := None[int]()
		zipped := ZipWith(a, b, func(a, b int) int { return a + b })
		if !zipped.IsNone() {
			t.Errorf("Expected None, got %v", zipped)
		}
	})
}

func TestUnzip(t *testing.T) {
	t.Run("Some", func(t *testing.T) {
		o := Some(struct {
			A int
			B string
		}{1, "x"})
		a, b := Unzip(o)
		if !a.IsSome() || a.Unwrap() != 1 {
			t.Errorf("Expected Some(1), got %v", a)
		}
		if !b.IsSome() || b.Unwrap() != "x" {
			t.Errorf("Expected Some('x'), got %v", b)
		}
	})

	t.Run("None", func(t *testing.T) {
		o := None[struct {
			A int
			B string
		}]()
		a, b := Unzip(o)
		if !a.IsNone() {
			t.Errorf("Expected None, got %v", a)
		}
		if !b.IsNone() {
			t.Errorf("Expected None, got %v", b)
		}
	})
}

func TestMapOption(t *testing.T) {
	t.Run("Some maps value", func(t *testing.T) {
		o := Some(3)
		mapped := MapOption(o, func(x int) int { return x * 2 })
		if !mapped.IsSome() || mapped.Unwrap() != 6 {
			t.Errorf("Expected Some(6), got %v", mapped)
		}
	})

	t.Run("None stays None", func(t *testing.T) {
		o := None[int]()
		mapped := MapOption(o, func(x int) int { return x * 2 })
		if !mapped.IsNone() {
			t.Errorf("Expected None, got %v", mapped)
		}
	})

	t.Run("Map changes type", func(t *testing.T) {
		o := Some(5)
		mapped := MapOption(o, func(x int) string { return fmt.Sprintf("%d", x) })
		if !mapped.IsSome() || mapped.Unwrap() != "5" {
			t.Errorf("Expected Some('5'), got %v", mapped)
		}
	})
}

func TestAndThenOption(t *testing.T) {
	t.Run("Some chains successfully", func(t *testing.T) {
		o := Some(2)
		chained := AndThenOption(o, func(x int) Option[int] { return Some(x + 1) })
		if !chained.IsSome() || chained.Unwrap() != 3 {
			t.Errorf("Expected Some(3), got %v", chained)
		}
	})

	t.Run("Some chains to None", func(t *testing.T) {
		o := Some(2)
		chained := AndThenOption(o, func(x int) Option[int] { return None[int]() })
		if !chained.IsNone() {
			t.Errorf("Expected None, got %v", chained)
		}
	})

	t.Run("None stays None", func(t *testing.T) {
		o := None[int]()
		chained := AndThenOption(o, func(x int) Option[int] { return Some(x + 1) })
		if !chained.IsNone() {
			t.Errorf("Expected None, got %v", chained)
		}
	})
}

func TestReduceOption(t *testing.T) {
	t.Run("Some reduces with function", func(t *testing.T) {
		o := Some(3)
		result := ReduceOption(o, 10, func(a, b int) int { return a + b })
		if result != 13 {
			t.Errorf("Expected 13, got %v", result)
		}
	})

	t.Run("None returns seed", func(t *testing.T) {
		o := None[int]()
		result := ReduceOption(o, 10, func(a, b int) int { return a + b })
		if result != 10 {
			t.Errorf("Expected 10, got %v", result)
		}
	})

	t.Run("Reduce with multiplication", func(t *testing.T) {
		o := Some(5)
		result := ReduceOption(o, 2, func(a, b int) int { return a * b })
		if result != 10 {
			t.Errorf("Expected 10, got %v", result)
		}
	})
}

func TestFlatten(t *testing.T) {
	t.Run("Some Some", func(t *testing.T) {
		inner := Some(3)
		outer := Some(inner)
		flattened := Flatten(outer)
		if !flattened.IsSome() || flattened.Unwrap() != 3 {
			t.Errorf("Expected Some(3), got %v", flattened)
		}
	})

	t.Run("Some None", func(t *testing.T) {
		inner := None[int]()
		outer := Some(inner)
		flattened := Flatten(outer)
		if !flattened.IsNone() {
			t.Errorf("Expected None, got %v", flattened)
		}
	})

	t.Run("None", func(t *testing.T) {
		outer := None[Option[int]]()
		flattened := Flatten(outer)
		if !flattened.IsNone() {
			t.Errorf("Expected None, got %v", flattened)
		}
	})
}

func TestInspect(t *testing.T) {
	t.Run("Some calls function", func(t *testing.T) {
		called := false
		value := 0
		o := Some(5)
		result := Inspect(o, func(v int) {
			called = true
			value = v
		})
		if !called {
			t.Errorf("Inspect function should have been called")
		}
		if value != 5 {
			t.Errorf("Expected 5, got %v", value)
		}
		if !result.IsSome() || result.Unwrap() != 5 {
			t.Errorf("Result should be unchanged")
		}
	})

	t.Run("None does not call function", func(t *testing.T) {
		called := false
		o := None[int]()
		result := Inspect(o, func(v int) {
			called = true
		})
		if called {
			t.Errorf("Inspect function should not have been called")
		}
		if !result.IsNone() {
			t.Errorf("Result should be unchanged")
		}
	})
}

func TestReplaceIf(t *testing.T) {
	t.Run("Replace when predicate true", func(t *testing.T) {
		o := Some(2)
		prev := o.ReplaceIf(func(v int) bool { return v%2 == 0 }, 10)
		if !prev.IsSome() || prev.Unwrap() != 2 {
			t.Errorf("Previous should be Some(2), got %v", prev)
		}
		if !o.IsSome() || o.Unwrap() != 10 {
			t.Errorf("Option should be Some(10), got %v", o)
		}
	})

	t.Run("Don't replace when predicate false", func(t *testing.T) {
		o := Some(3)
		prev := o.ReplaceIf(func(v int) bool { return v%2 == 0 }, 10)
		if !prev.IsSome() || prev.Unwrap() != 3 {
			t.Errorf("Previous should be Some(3), got %v", prev)
		}
		if !o.IsSome() || o.Unwrap() != 3 {
			t.Errorf("Option should still be Some(3), got %v", o)
		}
	})

	t.Run("None stays None", func(t *testing.T) {
		o := None[int]()
		prev := o.ReplaceIf(func(v int) bool { return true }, 10)
		if !prev.IsNone() {
			t.Errorf("Previous should be None, got %v", prev)
		}
		if !o.IsNone() {
			t.Errorf("Option should stay None, got %v", o)
		}
	})
}

func TestToSlice(t *testing.T) {
	t.Run("Some to slice", func(t *testing.T) {
		o := Some(2)
		slice := ToSlice(o)
		if len(slice) != 1 {
			t.Errorf("Expected slice of length 1, got %v", slice)
		}
		if slice[0] != 2 {
			t.Errorf("Expected [2], got %v", slice)
		}
	})

	t.Run("None to empty slice", func(t *testing.T) {
		o := None[int]()
		slice := ToSlice(o)
		if slice != nil {
			t.Errorf("Expected nil, got %v", slice)
		}
	})

	t.Run("Some string to slice", func(t *testing.T) {
		o := Some("hello")
		slice := ToSlice(o)
		if len(slice) != 1 || slice[0] != "hello" {
			t.Errorf("Expected ['hello'], got %v", slice)
		}
	})
}
