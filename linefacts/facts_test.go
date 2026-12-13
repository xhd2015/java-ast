package linefacts

import (
	"reflect"
	"testing"
)

func TestCollectLineFacts_table(t *testing.T) {
	tests := []struct {
		name       string
		src        string
		empty      []int
		noBytecode []int
	}{
		{
			name: "blank and line comment",
			src: "" +
				"class C {\n" +
				"    \n" +
				"    // x\n" +
				"    int n = foo();\n" +
				"}\n",
			empty:      []int{2, 3},
			noBytecode: []int{1, 5},
		},
		{
			name: "javadoc middle line",
			src: "" +
				"/**\n" +
				" * item\n" +
				" */\n" +
				"class C {\n" +
				"    int n = foo();\n" +
				"}\n",
			empty:      []int{1, 2, 3},
			noBytecode: []int{4, 6},
		},
		{
			name: "package and import",
			src: "" +
				"package p;\n" +
				"import a.b.C;\n" +
				"class X {\n" +
				"    int n = foo();\n" +
				"}\n",
			empty:      nil,
			noBytecode: []int{1, 2, 3, 5},
		},
		{
			name: "method signature and empty constructor",
			src: "" +
				"public final class X {\n" +
				"    private X() {\n" +
				"    }\n" +
				"    public static void main(String[] a) {\n" +
				"        return;\n" +
				"    }\n" +
				"}\n",
			empty:      nil,
			noBytecode: []int{1, 2, 3, 4, 6, 7},
		},
		{
			name: "constant field vs call initializer",
			src: "" +
				"class X {\n" +
				"    public static final String P = \"x\";\n" +
				"    private int n = foo();\n" +
				"}\n",
			empty:      nil,
			noBytecode: []int{1, 2, 4},
		},
		{
			name: "text block interior looks empty but is a string",
			src: "" +
				"class X {\n" +
				"    String s = \"\"\"\n" +
				"\n" +
				"        hi\n" +
				"        \"\"\";\n" +
				"}\n",
			empty:      nil,
			noBytecode: []int{1, 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CollectLineFacts([]byte(tt.src))
			if err != nil {
				t.Fatalf("CollectLineFacts: %v", err)
			}
			if !reflect.DeepEqual(got.Empty, tt.empty) {
				t.Errorf("Empty = %v, want %v", got.Empty, tt.empty)
			}
			if !reflect.DeepEqual(got.NoBytecode, tt.noBytecode) {
				t.Errorf("NoBytecode = %v, want %v", got.NoBytecode, tt.noBytecode)
			}
		})
	}
}

func TestCollectLineFacts_DemoApplication(t *testing.T) {
	src := []byte(`package com.garena.codelens.demo.app;

/** Entry point of the demo service. */
public final class DemoApplication {

    private DemoApplication() {
    }

    public static void main(String[] args) {
        String sentence = args.length > 0 ? String.join(" ", args) : "hello codelens demo";
        System.out.println(new DemoRunner().run(sentence));
    }
}
`)
	got, err := CollectLineFacts(src)
	if err != nil {
		t.Fatalf("CollectLineFacts: %v", err)
	}
	wantEmpty := []int{2, 3, 5, 8}
	if !reflect.DeepEqual(got.Empty, wantEmpty) {
		t.Errorf("Empty = %v, want %v", got.Empty, wantEmpty)
	}
	// JaCoCo nrs for this file are [10, 11, 12]. Those must not be
	// empty or no-bytecode.
	for _, line := range []int{10, 11} {
		if contains(got.Empty, line) || contains(got.NoBytecode, line) {
			t.Errorf("line %d should be executable, empty=%v noBytecode=%v", line, got.Empty, got.NoBytecode)
		}
	}
	// A closing brace that carries its own line has no probe: JaCoCo lists
	// 10..12 for the statements, never the method brace or the type brace.
	for _, line := range []int{12, 13} {
		if !contains(got.NoBytecode, line) {
			t.Errorf("brace line %d should be no-bytecode, got %v", line, got.NoBytecode)
		}
	}
	if !contains(got.NoBytecode, 1) || !contains(got.NoBytecode, 4) || !contains(got.NoBytecode, 13) {
		t.Errorf("package/class/closing brace should be NoBytecode, got %v", got.NoBytecode)
	}
}

func TestCollectLineFacts_brokenSourceDoesNotMarkStatements(t *testing.T) {
	src := []byte("class C {\n    return 1;\n")
	got, err := CollectLineFacts(src)
	if err == nil {
		t.Fatal("expected parse error")
	}
	if contains(got.NoBytecode, 2) {
		t.Errorf("statement line must not be NoBytecode on a partial parse, got %v", got.NoBytecode)
	}
}

func contains(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
