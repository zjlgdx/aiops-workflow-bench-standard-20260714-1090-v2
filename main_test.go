package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

func TestDoneCompletesExistingTodoAndIsIdempotent(t *testing.T) {
	bin := buildTodo(t)
	database := filepath.Join(t.TempDir(), "todos.json")
	addTodo(t, bin, database, "Buy milk")
	addTodo(t, bin, database, "Walk dog")

	stdout, stderr, err := runTodo(bin, database, "done", "1")
	if err != nil {
		t.Fatalf("complete todo: %v\nstderr: %s", err, stderr)
	}
	if stdout != "completed 1\n" {
		t.Fatalf("done stdout = %q, want %q", stdout, "completed 1\n")
	}
	if stderr != "" {
		t.Fatalf("done stderr = %q, want empty", stderr)
	}

	afterFirstDone, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database after first done: %v", err)
	}
	stdout, stderr, err = runTodo(bin, database, "done", "1")
	if err != nil {
		t.Fatalf("complete already-done todo: %v\nstderr: %s", err, stderr)
	}
	if stdout != "completed 1\n" || stderr != "" {
		t.Fatalf("repeat done stdout/stderr = %q/%q", stdout, stderr)
	}
	afterSecondDone, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database after repeat done: %v", err)
	}
	if !bytes.Equal(afterSecondDone, afterFirstDone) {
		t.Fatalf("repeat done changed database\nfirst: %s\nsecond: %s", afterFirstDone, afterSecondDone)
	}

	stdout, stderr, err = runTodo(bin, database, "list")
	if err != nil {
		t.Fatalf("list after done: %v\nstderr: %s", err, stderr)
	}
	if stdout != "1\tdone\tBuy milk\n2\tactive\tWalk dog\n" {
		t.Fatalf("list after done stdout = %q", stdout)
	}
}

func TestDoneRejectsInvalidIDWithoutModifyingDatabase(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		stderrPart string
	}{
		{name: "missing ID", args: []string{"done"}, stderrPart: "todo done <id>"},
		{name: "malformed ID", args: []string{"done", "not-a-number"}, stderrPart: "invalid todo ID"},
		{name: "missing todo", args: []string{"done", "99"}, stderrPart: "todo 99 not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bin := buildTodo(t)
			database := filepath.Join(t.TempDir(), "todos.json")
			addTodo(t, bin, database, "Existing")
			before, err := os.ReadFile(database)
			if err != nil {
				t.Fatalf("read database before invalid done: %v", err)
			}

			stdout, stderr, err := runTodo(bin, database, tt.args...)
			if err == nil {
				t.Fatal("invalid done succeeded, want non-zero exit")
			}
			if stdout != "" {
				t.Fatalf("invalid done stdout = %q, want empty", stdout)
			}
			if !strings.Contains(stderr, tt.stderrPart) {
				t.Fatalf("invalid done stderr = %q, want it to contain %q", stderr, tt.stderrPart)
			}

			after, err := os.ReadFile(database)
			if err != nil {
				t.Fatalf("read database after invalid done: %v", err)
			}
			if !bytes.Equal(after, before) {
				t.Fatalf("database changed after invalid done\nbefore: %s\nafter: %s", before, after)
			}
		})
	}
}

func TestListFiltersByStatusInIDOrder(t *testing.T) {
	bin := buildTodo(t)
	database := filepath.Join(t.TempDir(), "todos.json")
	addTodo(t, bin, database, "First")
	addTodo(t, bin, database, "Second")
	addTodo(t, bin, database, "Third")
	if _, stderr, err := runTodo(bin, database, "done", "2"); err != nil {
		t.Fatalf("complete second todo: %v\nstderr: %s", err, stderr)
	}

	stdout, stderr, err := runTodo(bin, database, "list", "--status", "active")
	if err != nil {
		t.Fatalf("list active todos: %v\nstderr: %s", err, stderr)
	}
	if stdout != "1\tactive\tFirst\n3\tactive\tThird\n" || stderr != "" {
		t.Fatalf("list active stdout/stderr = %q/%q", stdout, stderr)
	}

	stdout, stderr, err = runTodo(bin, database, "list", "--status", "done")
	if err != nil {
		t.Fatalf("list done todos: %v\nstderr: %s", err, stderr)
	}
	if stdout != "2\tdone\tSecond\n" || stderr != "" {
		t.Fatalf("list done stdout/stderr = %q/%q", stdout, stderr)
	}
}

func TestListRejectsUnsupportedStatusWithoutModifyingDatabase(t *testing.T) {
	bin := buildTodo(t)
	database := filepath.Join(t.TempDir(), "todos.json")
	addTodo(t, bin, database, "Existing")
	before, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database before invalid list: %v", err)
	}

	stdout, stderr, err := runTodo(bin, database, "list", "--status", "archived")
	if err == nil {
		t.Fatal("unsupported status succeeded, want non-zero exit")
	}
	if stdout != "" {
		t.Fatalf("unsupported status stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "unsupported status") {
		t.Fatalf("unsupported status stderr = %q", stderr)
	}
	after, err := os.ReadFile(database)
	if err != nil {
		t.Fatalf("read database after invalid list: %v", err)
	}
	if !bytes.Equal(after, before) {
		t.Fatalf("database changed after invalid list\nbefore: %s\nafter: %s", before, after)
	}
}

func addTodo(t *testing.T, bin, database, title string) {
	t.Helper()
	if _, stderr, err := runTodo(bin, database, "add", title); err != nil {
		t.Fatalf("add todo %q: %v\nstderr: %s", title, err, stderr)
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
