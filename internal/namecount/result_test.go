package namecount

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestShowResultsSortsByCountDescThenRussianName(t *testing.T) {
	counts := sync.Map{}
	counts.Store("Яна", newAtomicInt64(2))
	counts.Store("Анна", newAtomicInt64(2))
	counts.Store("Борис", newAtomicInt64(3))
	counts.Store("Вера", newAtomicInt64(1))

	var output bytes.Buffer
	if err := ShowResults(&output, &counts); err != nil {
		t.Fatalf("ShowResults returned error: %v", err)
	}

	want := "Борис:3\nАнна:2\nЯна:2\nВера:1\n"
	if output.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", output.String(), want)
	}
}

func TestShowResultsReturnsWriterError(t *testing.T) {
	counts := sync.Map{}
	counts.Store("Анна", newAtomicInt64(1))

	err := ShowResults(failingWriter{}, &counts)
	if err == nil {
		t.Fatal("expected writer error")
	}

	if !strings.Contains(err.Error(), "writer write") {
		t.Fatalf("error = %v, want writer write context", err)
	}
}

func TestBuildReversedMapReturnsErrorForMissingKey(t *testing.T) {
	counts := sync.Map{}

	_, _, err := buildReversedMap([]string{"Анна"}, &counts)
	if err == nil {
		t.Fatal("expected missing key error")
	}
}

func TestBuildReversedMapReturnsErrorForInvalidCountType(t *testing.T) {
	counts := sync.Map{}
	counts.Store("Анна", int64(1))

	_, _, err := buildReversedMap([]string{"Анна"}, &counts)
	if err == nil {
		t.Fatal("expected invalid count type error")
	}
}

type failingWriter struct{}

func (failingWriter) Write(_ []byte) (int, error) {
	return 0, errors.New("write failed")
}
