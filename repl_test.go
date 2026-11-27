package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " hello world",
			expected: []string{"hello", "world"},
		}, {
			input:    "foo bar",
			expected: []string{"foo", "bar"},
		}, {
			input:    "   spaced   out   ",
			expected: []string{"spaced", "out"},
		}, {
			input:    "with-punctuation and CAPS",
			expected: []string{"with-punctuation", "and", "caps"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("CleanInput(%q) == %q, expected %q", c.input, actual, c.expected)
			continue
		}
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("CleanInput(%q) == %q, expected %q", c.input, actual, c.expected)
			}
		}
	}
}
