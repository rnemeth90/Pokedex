package repl

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "trim whitespace and lowercase",
			input:    "       Hello, World!      ",
			expected: []string{"hello,", "world!"},
		},
		{
			name:     "single word",
			input:    "POKEDEX",
			expected: []string{"pokedex"},
		},
		{
			name:     "multiple words",
			input:    "catch pikachu",
			expected: []string{"catch", "pikachu"},
		},
		{
			name:     "empty string",
			input:    "",
			expected: []string{""},
		},
		{
			name:     "only whitespace",
			input:    "   \t  \n  ",
			expected: []string{""},
		},
		{
			name:     "mixed case",
			input:    "CaTcH pIkAcHu",
			expected: []string{"catch", "pikachu"},
		},
		{
			name:     "multiple spaces between words",
			input:    "catch    pikachu    with    pokeball",
			expected: []string{"catch", "", "", "", "pikachu", "", "", "", "with", "", "", "", "pokeball"},
		},
		{
			name:     "command with arguments",
			input:    "map next",
			expected: []string{"map", "next"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := CleanInput(c.input)
			if len(result) != len(c.expected) {
				t.Errorf("CleanInput(%q) = %v; want %v", c.input, result, c.expected)
				return
			}

			for i := range result {
				if result[i] != c.expected[i] {
					t.Errorf("CleanInput(%q)[%d] = %q; want %q", c.input, i, result[i], c.expected[i])
				}
			}
		})
	}
}
