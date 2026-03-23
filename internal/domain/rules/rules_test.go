package rules

import "testing"

func TestNormalize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantTyp RuleType
		wantVal string
		wantErr bool
	}{
		{name: "global", input: "*.*", wantTyp: RuleTypeGlobal, wantVal: "*.*"},
		{name: "domain", input: "YouTube.com.", wantTyp: RuleTypeDomain, wantVal: "youtube.com"},
		{name: "ip", input: "1.1.1.1", wantTyp: RuleTypeIP, wantVal: "1.1.1.1"},
		{name: "cidr", input: "10.0.0.0/24", wantTyp: RuleTypeCIDR, wantVal: "10.0.0.0/24"},
		{name: "pattern", input: "^.*example\\.com$", wantTyp: RuleTypePattern, wantVal: "^.*example\\.com$"},
		{name: "invalid", input: "(", wantErr: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Normalize(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Type != tt.wantTyp {
				t.Fatalf("type mismatch: got %s want %s", got.Type, tt.wantTyp)
			}
			if got.Value != tt.wantVal {
				t.Fatalf("value mismatch: got %q want %q", got.Value, tt.wantVal)
			}
		})
	}
}
