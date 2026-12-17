package methodfacts

import (
	"reflect"
	"testing"
)

func TestCollectMethods_declarations(t *testing.T) {
	src := "" +
		"package p;\n" +
		"\n" +
		"public class Outer {\n" +
		"    private int n;\n" +
		"\n" +
		"    public Outer(int n) {\n" +
		"        this.n = n;\n" +
		"    }\n" +
		"\n" +
		"    @Override\n" +
		"    public String toString() {\n" +
		"        return \"x\";\n" +
		"    }\n" +
		"\n" +
		"    public int sum(int a, int b) {\n" +
		"        return a + b;\n" +
		"    }\n" +
		"\n" +
		"    public int sum(int a, int b, int c) {\n" +
		"        return a + b + c;\n" +
		"    }\n" +
		"\n" +
		"    public <T> T id(T x) {\n" +
		"        return x;\n" +
		"    }\n" +
		"\n" +
		"    static {\n" +
		"        System.out.println(\"init\");\n" +
		"    }\n" +
		"\n" +
		"    public static class Inner {\n" +
		"        void run(String... args) {\n" +
		"        }\n" +
		"    }\n" +
		"}\n"

	methods, err := CollectMethods([]byte(src))
	if err != nil {
		t.Fatalf("CollectMethods: %v", err)
	}
	want := []Method{
		{OwnerType: "Outer", Name: "Outer", Params: []string{"int"}, Constructor: true, HasBody: true, StartLine: 6, StartCol: 12, EndLine: 8, EndCol: 5},
		{OwnerType: "Outer", Name: "toString", HasBody: true, StartLine: 11, StartCol: 12, EndLine: 13, EndCol: 5},
		{OwnerType: "Outer", Name: "sum", Params: []string{"int", "int"}, HasBody: true, StartLine: 15, StartCol: 12, EndLine: 17, EndCol: 5},
		{OwnerType: "Outer", Name: "sum", Params: []string{"int", "int", "int"}, HasBody: true, StartLine: 19, StartCol: 12, EndLine: 21, EndCol: 5},
		{OwnerType: "Outer", Name: "id", Params: []string{"T"}, HasBody: true, StartLine: 23, StartCol: 16, EndLine: 25, EndCol: 5},
		{OwnerType: "Outer.Inner", Name: "run", Params: []string{"String..."}, HasBody: true, StartLine: 32, StartCol: 9, EndLine: 33, EndCol: 9},
	}
	if !reflect.DeepEqual(methods, want) {
		t.Fatalf("methods =\n%+v\nwant\n%+v", methods, want)
	}
}

func TestCollectMethods_noBodyAndUnknownOwners(t *testing.T) {
	src := "" +
		"interface Shape {\n" +
		"    double area();\n" +
		"    default String tag() {\n" +
		"        return \"shape\";\n" +
		"    }\n" +
		"}\n" +
		"\n" +
		"abstract class Base implements Shape {\n" +
		"    abstract void draw();\n" +
		"}\n" +
		"\n" +
		"@interface Marker {\n" +
		"    String value();\n" +
		"}\n"

	methods, err := CollectMethods([]byte(src))
	if err != nil {
		t.Fatalf("CollectMethods: %v", err)
	}
	want := []Method{
		{OwnerType: "Shape", Name: "area", HasBody: false, StartLine: 2, StartCol: 5, EndLine: 2, EndCol: 18},
		{OwnerType: "Shape", Name: "tag", HasBody: true, StartLine: 3, StartCol: 13, EndLine: 5, EndCol: 5},
		{OwnerType: "Base", Name: "draw", HasBody: false, StartLine: 9, StartCol: 14, EndLine: 9, EndCol: 25},
	}
	if !reflect.DeepEqual(methods, want) {
		t.Fatalf("methods =\n%+v\nwant\n%+v", methods, want)
	}
}

// A lambda and an anonymous class body are not addressable at source level:
// their lines belong to the method that declares them.
func TestCollectMethods_lambdaAndAnonymousSkipped(t *testing.T) {
	src := "" +
		"class C {\n" +
		"    Runnable make() {\n" +
		"        return new Runnable() {\n" +
		"            public void run() {\n" +
		"                System.out.println(\"hi\");\n" +
		"            }\n" +
		"        };\n" +
		"    }\n" +
		"\n" +
		"    void lambda() {\n" +
		"        Runnable r = () -> {\n" +
		"            System.out.println(\"x\");\n" +
		"        };\n" +
		"    }\n" +
		"}\n"

	methods, err := CollectMethods([]byte(src))
	if err != nil {
		t.Fatalf("CollectMethods: %v", err)
	}
	if len(methods) != 2 {
		t.Fatalf("methods = %+v, want only the two declared methods", methods)
	}
	if methods[0].Name != "make" || methods[1].Name != "lambda" {
		t.Fatalf("names = %q, %q", methods[0].Name, methods[1].Name)
	}
}

func TestCollectMethods_enumAndRecord(t *testing.T) {
	src := "" +
		"enum Color {\n" +
		"    RED {\n" +
		"        String label() {\n" +
		"            return \"r\";\n" +
		"        }\n" +
		"    },\n" +
		"    BLUE;\n" +
		"\n" +
		"    String label() {\n" +
		"        return \"c\";\n" +
		"    }\n" +
		"}\n" +
		"\n" +
		"record Point(int x, int y) {\n" +
		"    Point {\n" +
		"        if (x < 0) {\n" +
		"            throw new IllegalArgumentException();\n" +
		"        }\n" +
		"    }\n" +
		"    int sum() {\n" +
		"        return x + y;\n" +
		"    }\n" +
		"}\n"

	methods, err := CollectMethods([]byte(src))
	if err != nil {
		t.Fatalf("CollectMethods: %v", err)
	}
	// Order: the enum's own label() (the constant body is skipped), then the
	// record's compact constructor and sum().
	want := []struct {
		owner, name string
		ctor        bool
	}{
		{"Color", "label", false},
		{"Point", "Point", true},
		{"Point", "sum", false},
	}
	if len(methods) != len(want) {
		t.Fatalf("methods = %+v, want %d", methods, len(want))
	}
	for i, w := range want {
		if methods[i].OwnerType != w.owner || methods[i].Name != w.name || methods[i].Constructor != w.ctor {
			t.Errorf("method %d = %s.%s ctor=%v, want %s.%s ctor=%v",
				i, methods[i].OwnerType, methods[i].Name, methods[i].Constructor, w.owner, w.name, w.ctor)
		}
		if !methods[i].HasBody {
			t.Errorf("method %d has no body", i)
		}
	}
}

func TestCollectMethods_parseErrorStillListsCompleteDeclarations(t *testing.T) {
	src := "" +
		"class X {\n" +
		"    void ok() {\n" +
		"    }\n" +
		"    void broken( {\n" +
		"}\n"

	methods, err := CollectMethods([]byte(src))
	if err == nil {
		t.Fatalf("CollectMethods accepted a syntax error")
	}
	if len(methods) == 0 || methods[0].Name != "ok" {
		t.Fatalf("methods = %+v, want the complete declaration before the error first", methods)
	}
}
