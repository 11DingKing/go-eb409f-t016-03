package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoadMalformedJSONErrorUnwraps checks that a malformed config file yields
// an error that callers can classify with errors.As instead of matching on the
// message text.
func TestLoadMalformedJSONErrorUnwraps(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected an error for a malformed config file")
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("expected the message to name the config path %q, got %q", path, err.Error())
	}
	if errors.Unwrap(err) == nil {
		t.Fatalf("expected the returned error to wrap its cause, got a flat error: %q", err.Error())
	}
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("expected the error to unwrap to *json.SyntaxError, got %T: %q", err, err.Error())
	}
	if syntaxErr.Offset <= 0 {
		t.Fatalf("expected a positive syntax error offset, got %d", syntaxErr.Offset)
	}
}

// TestLoadTypeMismatchErrorUnwraps checks the same classification works when a
// field in the config file has the wrong JSON type.
func TestLoadTypeMismatchErrorUnwraps(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"port": "58393"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected an error for a type mismatch in the config file")
	}
	var typeErr *json.UnmarshalTypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("expected the error to unwrap to *json.UnmarshalTypeError, got %T: %q", err, err.Error())
	}
	if typeErr.Field != "port" {
		t.Fatalf("expected the offending field to be reported as port, got %q", typeErr.Field)
	}
}

// TestLoadUnreadableFileErrorUnwraps checks that I/O failures stay classifiable
// too, so callers can tell them apart from malformed content.
func TestLoadUnreadableFileErrorUnwraps(t *testing.T) {
	dir := t.TempDir()

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected an error when the config path is not a regular file")
	}
	var pathErr *fs.PathError
	if !errors.As(err, &pathErr) {
		t.Fatalf("expected the error to unwrap to *fs.PathError, got %T: %q", err, err.Error())
	}
}
