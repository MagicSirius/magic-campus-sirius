package item

import "testing"

func TestReadSublimationState(t *testing.T) {
	tests := []struct {
		name string
		flag interface{}
		want SublimationState
	}{
		{name: "json string", flag: `{"sublimeId":12,"sublimeElement":4,"sublimeAdd":7}`, want: SublimationState{Level: 12, Element: 4, AddRate: 7}},
		{name: "decoded map", flag: map[string]interface{}{"sublimeId": float64(50), "sublimeElement": float64(2)}, want: SublimationState{Level: 50, Element: 2}},
		{name: "malformed", flag: "{bad", want: SublimationState{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ReadSublimationState(map[string]interface{}{"flag": tt.flag})
			if got != tt.want {
				t.Fatalf("ReadSublimationState() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
