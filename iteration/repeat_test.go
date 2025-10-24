package iteration

import (
	"fmt"
	"testing"
)

func TestRepeat(t *testing.T) {
	repeated := Repeated("a", 2)
	expected := "aa"
	if repeated != expected {
		t.Errorf("expected %q but got %q", expected, repeated)
	}
}

func BenchmarkReport(b *testing.B) {
	for b.Loop() {
		Repeated("a", 4)
	}
}

func ExampleRepeat( ) {
	res := Repeated("a", 2)
	fmt.Println(res)
	// Output: aa
}
