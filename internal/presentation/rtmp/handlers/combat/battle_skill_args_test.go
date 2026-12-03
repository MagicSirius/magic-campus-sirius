package combat

import "testing"

func TestParseSkillRPCInt(t *testing.T) {
	tests := []struct {
		name  string
		value interface{}
		want  int
		ok    bool
	}{
		{name: "AMF float64", value: float64(1087), want: 1087, ok: true},
		{name: "int32", value: int32(1087), want: 1087, ok: true},
		{name: "int64", value: int64(1087), want: 1087, ok: true},
		{name: "numeric string", value: "1087", want: 1087, ok: true},
		{name: "fraction rejected", value: float64(1087.5), ok: false},
		{name: "invalid string rejected", value: "skill-1087", ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseSkillRPCInt(tt.value)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("parseSkillRPCInt(%T(%v)) = (%d, %v), want (%d, %v)", tt.value, tt.value, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestParseSkillLearnPositionDoesNotRejectOptionalMetadata(t *testing.T) {
	tests := []struct {
		name     string
		args     []interface{}
		want     int
		provided bool
	}{
		{name: "numeric position", args: []interface{}{float64(1087), float64(4)}, want: 4, provided: true},
		{name: "null position", args: []interface{}{float64(1087), nil}, provided: true},
		{name: "string position", args: []interface{}{float64(1087), "4"}, want: 4, provided: true},
		{name: "unknown optional metadata ignored", args: []interface{}{float64(1087), map[string]interface{}{"slot": 4}}, provided: false},
		{name: "position omitted", args: []interface{}{float64(1087)}, provided: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, provided, err := parseSkillLearnPosition(tt.args)
			if err != nil {
				t.Fatalf("parseSkillLearnPosition() error = %v", err)
			}
			if provided != tt.provided {
				t.Fatalf("position provided = %v, want %v", provided, tt.provided)
			}
			if tt.want == 0 && got != nil {
				t.Fatalf("position = %v, want nil", *got)
			}
			if tt.want != 0 && (got == nil || *got != tt.want) {
				t.Fatalf("position = %v, want %d", got, tt.want)
			}
		})
	}
}
