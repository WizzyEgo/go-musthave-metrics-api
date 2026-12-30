package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	files["go.mod"] = "module example.com/fixture\n\ngo 1.24\n"
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const depSource = `package dep

type Count int
type List []string

// Dep — структура из другого пакета.
// generate:reset
type Dep struct {
	N int
}

type Plain struct {
	N int
}

type Manual struct {
	Calls int
}

func (m *Manual) Reset() { m.Calls++ }
`

const appSource = `package app

import (
	"bytes"
	"time"

	"example.com/fixture/dep"
)

// generate:reset
type ResetableStruct struct {
	i     int
	str   string
	strP  *string
	s     []int
	m     map[string]string
	child *ResetableStruct
}

type (
	// generate:reset
	Other struct {
		dep.Dep
		ok       bool
		f        float64
		d        time.Duration
		c        dep.Count
		l        dep.List
		ps       *[]int
		pm       *map[int]int
		pp       **int
		manual   dep.Manual
		plain    dep.Plain
		buf      bytes.Buffer
		arr      [2]int
		arrDeps  [2]dep.Dep
		iface    any
		ch       chan int
		_        int
	}
	Skipped struct{ X int }
)

// generate:reset
type Box[T any, S ~[]T] struct {
	V T
	S S
}

// generate:reset
type Empty struct{}

func use(r *ResetableStruct) { r.Reset() }
`

const appTest = `package app

import (
	"testing"

	"example.com/fixture/dep"
)

func TestReset(t *testing.T) {
	var nilPtr *ResetableStruct
	nilPtr.Reset()

	str := "x"
	r := &ResetableStruct{i: 1, str: "a", strP: &str, s: []int{1, 2}, m: map[string]string{"a": "b"},
		child: &ResetableStruct{i: 5}}
	r.Reset()
	if r.i != 0 || r.str != "" || r.strP == nil || *r.strP != "" {
		t.Errorf("primitives not reset: %+v", r)
	}
	if len(r.s) != 0 || cap(r.s) != 2 {
		t.Errorf("slice: len=%d cap=%d", len(r.s), cap(r.s))
	}
	if r.m == nil || len(r.m) != 0 {
		t.Errorf("map not cleared: %v", r.m)
	}
	if r.child == nil || r.child.i != 0 {
		t.Errorf("child not reset: %+v", r.child)
	}

	n := 3
	pn := &n
	ps := []int{1}
	pm := map[int]int{1: 1}
	held := &dep.Dep{N: 9}
	o := &Other{Dep: dep.Dep{N: 1}, ok: true, f: 1.5, d: 2, c: 3, l: dep.List{"a"},
		ps: &ps, pm: &pm, pp: &pn, plain: dep.Plain{N: 7}, arr: [2]int{1, 2},
		arrDeps: [2]dep.Dep{{N: 1}, {N: 2}}, iface: held}
	o.buf.WriteString("abc")
	o.Reset()
	if o.N != 0 || o.ok || o.f != 0 || o.d != 0 || o.c != 0 || len(o.l) != 0 {
		t.Errorf("named types not reset: %+v", o)
	}
	if len(ps) != 0 || cap(ps) != 1 || len(pm) != 0 || n != 0 {
		t.Errorf("pointers not reset")
	}
	if o.manual.Calls != 1 || o.plain.N != 7 || o.buf.Len() != 0 || held.N != 0 {
		t.Errorf("nested structs handled incorrectly: %+v", o)
	}
	if o.arr != [2]int{} || o.arrDeps != [2]dep.Dep{} {
		t.Errorf("arrays not reset")
	}

	b := &Box[dep.Dep, []dep.Dep]{V: dep.Dep{N: 1}, S: []dep.Dep{{}}}
	b.Reset()
	if b.V.N != 0 || len(b.S) != 0 {
		t.Errorf("generic struct not reset: %+v", b)
	}
}
`

func TestGenerate(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"dep/dep.go":            depSource,
		"app/app.go":            appSource,
		"app/app_test.go":       appTest,
		"plain/plain.go":        "package plain\n\ntype P struct{ X int }\n",
		"testdata/skip/skip.go": "package skip\n\n// generate:reset\ntype S struct{}\n",
	})

	written, err := generate(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 2 {
		t.Fatalf("expected 2 generated files, got %v", written)
	}

	out := filepath.Join(root, "app", outputName)
	first := readFile(t, out)
	for _, want := range []string{
		"package app",
		"func (rs *ResetableStruct) Reset() {",
		"rs.i = 0",
		`rs.str = ""`,
		`*rs.strP = ""`,
		"rs.s = rs.s[:0]",
		"clear(rs.m)",
		"rs.child.Reset()",
		"func (b *Box[T, S]) Reset() {",
	} {
		if !strings.Contains(first, want) {
			t.Errorf("generated code misses %q:\n%s", want, first)
		}
	}
	if strings.Contains(first, "Skipped") {
		t.Errorf("unmarked struct got Reset:\n%s", first)
	}

	if _, err := generate(root); err != nil {
		t.Fatal(err)
	}
	if second := readFile(t, out); second != first {
		t.Errorf("generation is not idempotent:\n%s", second)
	}

	cmd := exec.CommandContext(t.Context(), "go", "test", "./...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated code failed: %v\n%s\n%s", err, output, first)
	}
}

func TestGenerateRemovesStaleOutput(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"a.go": "package a\n\n//generate:reset\n\ntype A struct{ X int }\n",
	})
	if written, err := generate(root); err != nil || len(written) != 1 {
		t.Fatalf("generate: %v, %v", written, err)
	}

	writeFiles(t, root, map[string]string{"a.go": "package a\n\ntype A struct{ X int }\n"})
	if written, err := generate(root); err != nil || len(written) != 0 {
		t.Fatalf("generate: %v, %v", written, err)
	}
	if _, err := os.Stat(filepath.Join(root, outputName)); !os.IsNotExist(err) {
		t.Errorf("stale %s was not removed", outputName)
	}
}

func TestGenerateExistingMethod(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"a.go": "package a\n\n// generate:reset\ntype A struct{}\n\nfunc (a *A) Reset() {}\n",
	})
	if _, err := generate(root); err == nil {
		t.Fatal("expected error for existing Reset method")
	}
}
