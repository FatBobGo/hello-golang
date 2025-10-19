package testdemo

import (
	"reflect"
	"testing"
)

func Test_GetAlphabet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		key     string
		want    []string
		wantErr bool
	}{
		{
			name: "Test US alphabet",
			key:  "US",	
			want: []string {"A","B","C","D","E","F","G","H","I","J","K","L","M","N","O","P","Q","R","S","T","U","V","W","X","Y","Z"},
			wantErr: false,
		},
		{
			name: "Test UK alphabet",
			key:  "UK",	
			want: []string {"A","B","C","D","E","F","G","H","I","J","K","L","M","N","O","P","Q","R","S","T","U","V","W","X","Y","Z"},
			wantErr: false,
		},
		{
			name: "Test invalid key",
			key:  "CA",	
			want: nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		// got, err := GetAlphabet(tt.key)
		// if (err != nil) != tt.wantErr {
		// 	t.Errorf("GetAlphabet() error = %v, wantErr %v", err, tt.wantErr)
		// 	continue
		// }
		// if !tt.wantErr {
		// 	if len(got) != len(tt.want) {
		// 		t.Errorf("GetAlphabet() got length = %v, want %v", len(got), len(tt.want))
		// 		continue
		// 	}
		// 	for i := range got {
		// 		if got[i] != tt.want[i] {
		// 			t.Errorf("GetAlphabet() got[%d] = %v, want %v", i, got[i], tt.want[i])
		// 		}
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetAlphabet(tt.key)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetAlphabet() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetAlphabet() got = %v, want %v", got, tt.want)
			}
		})
	}
}