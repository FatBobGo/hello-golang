package main

import "testing"

func Test_modifiedStructFails(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		i int
		s string
		p person
	}{
		// TODO: Add test cases.
		{
			name: "Test case 1",
			i:    10,
			s:    "world",
			p:    person{name: "John", age: 30},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modifiedStructFails(tt.i, tt.s, tt.p)
		})
	}
}




