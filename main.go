package main

import (
	"fmt"

	"github.com/heart4.it/codesupport-go/option"

	"github.com/heart4.it/codesupport-go/result"
)

func main() {
	fmt.Println("=== Option examples ===")
	op := option.Some(10)
	fmt.Println("IsSome:", op.IsSome())
	fmt.Println("Unwrap:", op.Unwrap())

	// MapOption
	next := option.MapOption(op, func(x int) int { return x + 1 })
	fmt.Println("Mapped:", next.Unwrap())

	// Zip
	z := option.Zip(op, option.Some("hello"))
	if z.IsSome() {
		pair := z.Unwrap()
		fmt.Println("Zipped:", pair.A, pair.B)
	}

	fmt.Println("\n=== Result examples ===")
	r := result.Ok[int, error](5)
	fmt.Println("IsOk:", r.IsOk())
	fmt.Println("Unwrap:", r.Unwrap())

	// Map
	r2 := result.Map(r, func(x int) int { return x * 2 })
	fmt.Println("Mapped result:", r2.Unwrap())

	// AndThen
	r3 := result.AndThen(r, func(x int) result.Result[string, error] {
		return result.Ok[string, error](fmt.Sprintf("value=%d", x))
	})
	fmt.Println("AndThen:", r3.Unwrap())

	// Convert Option -> Result
	rFromOpt := result.FromOption(option.Some(42), fmt.Errorf("missing"))
	fmt.Println("FromOption:", rFromOpt.Unwrap())
}
