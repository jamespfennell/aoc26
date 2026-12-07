package day5

import (
	"fmt"
	"testing"
)

func TestApply(t *testing.T) {
	for i, tc := range []struct {
		op    Op
		arg1  int
		arg2  int
		start int
		want  int
	}{

		{
			Replace,
			1,
			8,
			101,
			808,
		},
		{
			Replace,
			0,
			8,
			0,
			8,
		},
		{
			Octal,
			0,
			0,
			123,
			173,
		},
		{
			Octal,
			0,
			0,
			173,
			255,
		},
		{
			TrimRight,
			0,
			0,
			26,
			2,
		},
		{
			TrimRight,
			0,
			0,
			2,
			0,
		},
		{
			TrimRight,
			0,
			0,
			0,
			0,
		},
	} {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			got := apply(tc.start, tc.op, tc.arg1, tc.arg2)
			if tc.want != got {
				t.Errorf("got = %d != want = %d", tc.want, got)
			}
		})
	}
}
func TestProblem1(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	if got, want := problem1(input), 4268; got != want {
		t.Errorf("got = %d != want = %d", got, want)
	}
}

func TestProblem2(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	if got, want := problem2(input), 35332647; got != want {
		t.Errorf("got = %d != want = %d", got, want)
	}

}
