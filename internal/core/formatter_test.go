package core

import (
	"strings"
	"testing"
)

func TestFormatTranscript(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"empty", "", ""},
		{"blank", "\n \t\n\n", ""},
		{"comments", "\n #foo  \n \n\n# \n\n", "# foo\n\n#\n"},
		{
			"adjacent commands",
			"$ true\n$ echo hi\n1 hi\n$ true\n\n\n$ true",
			"$ true\n\n$ echo hi\n1 hi\n\n$ true\n\n$ true\n",
		},
		{
			"command assertions",
			"% dep fixture\n$ check\n2 error\n% no-newline\n1< out\n? 1\n$ next",
			"% dep fixture\n$ check\n2 error\n% no-newline\n1< out\n? 1\n\n$ next\n",
		},
		{
			"comment associations",
			"# first\n$ a\n# output\n1 a\n# second\n# details\n$ b\n# trailing\n\n$ c\n# end",
			"# first\n$ a\n# output\n1 a\n\n# second\n# details\n$ b\n# trailing\n\n$ c\n# end\n",
		},
		{
			"literal output",
			"$  echo hi  \n2 \t err  \n%   no-newline   \n1 \n1    \n1  hi \t\n% no-newline\n?  001  ",
			"$ echo hi\n2 \t err  \n% no-newline\n1\n1    \n1  hi \t\n% no-newline\n? 1\n",
		},
		{
			"file names",
			"$ cat\n2<  err.txt \n1< a b.txt\n",
			"$ cat\n2<  err.txt \n1< a b.txt\n",
		},
		{
			"dependencies",
			"%  dep   'a b' < deps.txt  \n% dep file\\ \n",
			"% dep 'a b' < deps.txt\n% dep file\\ \n",
		},
		{
			"continuations",
			"$ cat <<EOF\n>  hi \t\n>\n> $ literal\n> EOF\n1  hi \t\n1\n1 $ literal\n$ next\n",
			"$ cat <<EOF\n>  hi \t\n>\n> $ literal\n> EOF\n1  hi \t\n1\n1 $ literal\n\n$ next\n",
		},
		{"escaped space", "$ echo x\\ \n", "$ echo x\\ \n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := tt.input
			for pass := 1; pass <= 2; pass++ {
				got, err := FormatTranscript(t.Context(), strings.NewReader(input))
				if err != nil {
					t.Fatal(err)
				}
				if got.String() != tt.want {
					t.Fatalf("pass %d: got %q, want %q", pass, got, tt.want)
				}
				input = got.String()
			}
		})
	}
}
