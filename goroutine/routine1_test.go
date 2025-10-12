package main

import "testing"

func TestRandomNumber(t *testing.T) {
	type args struct {
		seed uint64
	}
	tests := []struct {
		name string
		args args
		want uint64
	}{
		// TODO: Add test cases.
		{"test1", args{12345}, 12345 ^ (12345 << 21) ^ ((12345 ^ (12345 << 21)) >> 35) ^ (((12345 ^ (12345 << 21)) ^ ((12345 ^ (12345 << 21)) >> 35)) << 4)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RandomNumber(tt.args.seed); got != tt.want {
				t.Errorf("RandomNumber() = %v, want %v", got, tt.want)
			}
		})
	}
}
