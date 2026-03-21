package cpf

import "testing"

func TestValidate(t *testing.T) {
	v := New()

	valid := []struct {
		name  string
		input string
	}{
		{"plain digits", "11144477735"},
		{"formatted", "111.444.777-35"},
		{"another valid", "52998224725"},
	}

	invalid := []struct {
		name  string
		input string
	}{
		{"all zeros", "00000000000"},
		{"all ones", "11111111111"},
		{"bad check digit 1", "11144477730"},
		{"bad check digit 2", "52998224720"},
		{"too short", "1234567890"},
		{"too long", "123456789000"},
		{"empty", ""},
		{"letters", "abc.def.ghi-jk"},
	}

	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			if !v.Validate(tc.input) {
				t.Errorf("expected %q to be valid", tc.input)
			}
		})
	}

	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			if v.Validate(tc.input) {
				t.Errorf("expected %q to be invalid", tc.input)
			}
		})
	}
}
