package namecount

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestRunReturnsScannerError(t *testing.T) {
	var output bytes.Buffer

	err := Run(errorReader{}, &output, 1)
	if err == nil {
		t.Fatal("expected scanner error")
	}

	if !strings.Contains(err.Error(), "scanner scan") {
		t.Fatalf("error = %v, want scanner scan context", err)
	}
}

func TestRunReturnsValidationWriteError(t *testing.T) {
	err := Run(strings.NewReader("Anna\n"), failingWriter{}, 1)
	if err == nil {
		t.Fatal("expected validation write error")
	}

	if !strings.Contains(err.Error(), "worker err") {
		t.Fatalf("error = %v, want worker err context", err)
	}
}

type errorReader struct{}

func (errorReader) Read(_ []byte) (int, error) {
	return 0, errors.New("read failed")
}

var _ io.Reader = errorReader{}
