package iteration

import (
	"fmt"
	"testing"
)

func TestRepeat(t *testing.T) {
	t.Run("repeat with default repeat count 5 if repeat count is set to 0", func(t *testing.T) {
		repeated := Repeat("a", 0)
		expected := "aaaaa"
		assertResult(t, repeated, expected)
	})

	t.Run("repeat with specified repeat count 3", func(t *testing.T) {
		repeated := Repeat("a", 3)
		expected := "aaa"
		assertResult(t, repeated, expected)
	})
}

func assertResult(t testing.TB, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("expected %q but got %q", want, got)
	}
}

func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("a", 0)
	}
}

func ExampleRepeat() {
	result := Repeat("a", 3)
	fmt.Println(result)
	// Output: aaa
}
