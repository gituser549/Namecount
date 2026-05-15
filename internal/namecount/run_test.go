package namecount

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunCountNames(t *testing.T) {
	input := strings.NewReader("Анна\nАнна\nБорис\n")
	var output bytes.Buffer

	err := Run(input, &output, 2)
	if err != nil {
		t.Fatal(err)
	}

	want := "Анна:2\nБорис:1\n"
	if output.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", output.String(), want)
	}
}
