// 01-fundamentals/02-integers/adder_test.go
package integers

import (
	"fmt"
	"testing"
)

func TestAdder(t *testing.T) {
	sum := Add(2, 2)
	expected := 4

	if sum != expected {
		t.Errorf("expected '%d' but got '%d'", expected, sum)
	}
}

/*
 * This chapter also introduces Testable Examples (ExampleAdd).
 * Go executes `ExampleAdd` as part of go test
 * and verifies that its printed output matches the // Output: comment.
 */
func ExampleAdd() {
	sum := Add(1, 5)
	fmt.Println(sum)
	// Output: 6
}
