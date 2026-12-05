package testutil

import "testing"

type PartCase struct {
	Name string
	Give string
	Want int
}

func RunPartCases(
	t *testing.T,
	solver func(string) (int, error),
	cases []PartCase,
) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			got, err := solver(tc.Give)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.Want {
				t.Errorf("solver() = %d, want %d", got, tc.Want)
			}
		})
	}
}
