package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAddPersistsTodosAndListPrintsThemInIDOrder(t *testing.T) {
	bin := buildTodo(t)
	database := filepath.Join(t.TempDir(), "todos.json")

	stdout, stderr, err := runTodo(bin, database, "add", "  Buy milk \t")
	if err != nil {
		t.Fatalf("add first todo: %v\nstderr: %s", err, stderr)
	}
	if stdout != "added 1\n" {
		t.Fatalf("first add stdout = %q, want %q", stdout, "added 1\n")
	}
	if stderr != "" {
		t.Fatalf("first add stderr = %q, want empty", stderr)
	}

	stdout, stderr, err = runTodo(bin, database, "add", "Walk dog")
	if err != nil {
		t.Fatalf("add second todo: %v\nstderr: %s", err, stderr)
	}
	if stdout != "added 2\n" {
		t.Fatalf("second add stdout = %q, want %q", stdout, "added 2\n")
	}
	if stderr != "" {
		t.Fatalf("second add stderr = %q, want empty", stderr)
	}

	stdout, stderr, err = runTodo(bin, database, "list")
	if err != nil {
		t.Fatalf("list todos: %v\nstderr: %s", err, stderr)
	}
	if stdout != "1\tactive\tBuy milk\n2\tactive\tWalk dog\n" {
		t.Fatalf("list stdout = %q", stdout)
	}
	if stderr != "" {
		t.Fatalf("list stderr = %q, want empty", stderr)
	}
}

func TestAddRejectsEmptyTitleWithoutModifyingDatabase(t *testing.T) {
	bin := buildTodo(t)
	database := filepath.Join(t.TempDir(), "todos.json")

	_, stderr, err := runTodo(bin, database, "add", "Existing")
	if err != nil {
		t.Fatalf("seed database: %v\nstderr: %s", err, stderr)
	}
	before, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database before invalid add: %v", err)
	}

	stdout, stderr, err := runTodo(bin, database, "add", " \t\n ")
	if err == nil {
		t.Fatal("empty title add succeeded, want non-zero exit")
	}
	if stdout != "" {
		t.Fatalf("empty title stdout = %q, want empty", stdout)
	}
	if stderr != "title must not be empty\n" {
		t.Fatalf("empty title stderr = %q, want %q", stderr, "title must not be empty\n")
	}

	after, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database after invalid add: %v", err)
	}
	if !bytes.Equal(after, before) {
		t.Fatalf("database changed after invalid add\nbefore: %s\nafter: %s", before, after)
	}
}

func buildTodo(t *testing.T) string {
	t.Helper()

	bin := filepath.Join(t.TempDir(), "todo")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build todo: %v\n%s", err, output)
	}
	return bin
}

func runTodo(bin, database string, args ...string) (string, string, error) {
	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(), "TODO_DB="+database)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}
