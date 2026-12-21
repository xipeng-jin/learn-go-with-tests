// 01-fundamentals/02-integers/adder.go

// Unlike 01-hello-world/, this chapter is a library package rather than a runnable CLI,
// so it uses package `integers` instead of package `main`.
package integers

// Add takes two integers and returns the sum of them.
func Add(x, y int) int {
	return x + y
}
