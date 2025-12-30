Welcome
===

This code support library is a approach to mimic the rust implementations for Result and Option
as close as possible into the Go world. If you look for something in the java world, you will find it [here](https://github.com/heart4it/codesupport-java)

To get things started, please read the documentation or have a look into the test folder.

It helps to handle errors in a more idiomatic way. Since go code looks all over the place like this:

```go
content, err := readFile("file.txt")
if err != nil {
log.Fatal(err)
}
```

Some love it, some hate it. Passing errors as value is not always the best way to handle errors.
With this library you can write code which looks similar to the rust implementation.
Since the rust implementation is more idiomatic, not all features are usable in go.
Switching between languages is not that hard, since usage of the api is very similar.

Example for result:
```go
r := result.Ok[int, error](5)
fmt.Println("IsOk:", r.IsOk())
fmt.Println("IsErr:", r.IsErr())
fmt.Println("Unwrap:", r.Unwrap())
fmt.Println("UnwrapErr:", r.UnwrapErr())
```

Example for option:
```go
op := option.Some(10)
fmt.Println("IsSome:", op.IsSome())
fmt.Println("IsNone:", op.isNone())
fmt.Println("Unwrap:", op.Unwrap())
```

At the end, it still needs effort and discipline to use it properly.
Unwrap on error value crashes the program. 
(Which is wanted and behaves the same in rust and is intended)
You have to always check for errors! This library does not do that automatically.