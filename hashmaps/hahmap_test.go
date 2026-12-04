package hashmaps

import (
	"slices"
	"testing"
)

func TestReturnIntersection(t *testing.T) {

	for _, tc := range intersectionTestData {
		t.Run(tc.name, func(t *testing.T) {
			got := ReturnIntersection(tc.arr1, tc.arr2)

			// Normalize empty slice so nil vs []int{} does not cause false failures
			if len(got) == 0 && len(tc.expected) == 0 {
				return
			}

			if !slices.Equal(got, tc.expected) {
				t.Errorf("%s: ReturnIntersection(%v, %v) = %v, expected %v",
					tc.name, tc.arr1, tc.arr2, got, tc.expected)
			}
		})
	}
}

func TestReturnDuplicates(t *testing.T) {

	for _, tc := range duplicateTestData {
		t.Run(tc.name, func(t *testing.T) {
			gotByte, gotErr := ReturnFirstDuplicate(tc.input)
			t.Logf("Inhere\n")

			if tc.wantErr {
				if gotErr == nil {
					t.Fatalf("expected an error for input %v, got nil (byte %q)", tc.input, gotByte)
				}
				return
			}

			if gotErr != nil {
				t.Fatalf("unexpected error for input %v: %v", tc.input, gotErr)
			}

			if gotByte != tc.wantByte {
				t.Errorf("ReturnFirstDuplicate(%v) = %q (%#x), want %q (%#x)",
					tc.input, gotByte, gotByte, tc.wantByte, tc.wantByte)
			}
		})
	}
}

func TestFirstSingleCharacter(t *testing.T) {
	testWord := []byte("minimum")
	var expected byte = 'n'

	result := PrintFirstNonDuplicate(testWord)

	if result != expected {
		t.Errorf("Found %c: expected %c", result, expected)
	}
}
