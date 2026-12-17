// Package methodfacts lists the methods and constructors a Java compilation
// unit declares: which type owns them, their parameter types, and the source
// range each declaration occupies.
package methodfacts

import (
	"github.com/antlr4-go/antlr/v4"

	"github.com/xhd2015/java-ast/parser"
)

// Method is one method or constructor declaration.
type Method struct {
	// OwnerType is the dotted chain of the enclosing type names, e.g.
	// "Outer.Inner". Empty only when parsing failed before any type.
	OwnerType string
	// Name is the identifier as written; for a constructor it is the type name.
	Name string
	// Params are the parameter types in declaration order, with whitespace
	// removed (the parser's own token text knows no layout). A varargs
	// parameter keeps its "...".
	Params []string
	// Constructor marks a constructor, including a record compact constructor.
	Constructor bool
	// HasBody is false for an abstract or interface declaration without a body:
	// such a method carries no executable line, so no coverage can be stated
	// about it.
	HasBody bool
	// StartLine/StartCol are 1-based and point at the first token of the
	// declaration itself - its type (or name, for a constructor) - not at its
	// modifiers or annotations. End is the last token (closing brace or ';').
	StartLine, StartCol int
	EndLine, EndCol     int
}

// CollectMethods returns every method and constructor declaration of src in
// source order. Parse errors still yield the declarations that were parsed,
// alongside the error, so a caller can decide how strict to be.
//
// Bodies of anonymous classes (including enum constant bodies) are not
// descended: their methods are not separately addressable at source level and
// belong to the method that declares the anonymous class. Lambdas are not
// methods either; the enclosing method owns their lines.
func CollectMethods(src []byte) ([]Method, error) {
	file, parseErr := parser.Parse(src)
	if file == nil || file.Tree == nil {
		return nil, parseErr
	}
	var methods []Method
	collect(file.Tree, "", &methods)
	return methods, parseErr
}

func collect(tree antlr.Tree, owner string, out *[]Method) {
	switch n := tree.(type) {
	case *parser.ClassDeclarationContext:
		collectChildren(n, joinOwner(owner, identText(n.Identifier())), out)
		return
	case *parser.InterfaceDeclarationContext:
		collectChildren(n, joinOwner(owner, identText(n.Identifier())), out)
		return
	case *parser.EnumDeclarationContext:
		collectChildren(n, joinOwner(owner, identText(n.Identifier())), out)
		return
	case *parser.RecordDeclarationContext:
		collectChildren(n, joinOwner(owner, identText(n.Identifier())), out)
		return
	case *parser.AnnotationTypeDeclarationContext:
		collectChildren(n, joinOwner(owner, identText(n.Identifier())), out)
		return
	case *parser.ClassBodyContext:
		// A named type's body is entered through its declaration above. Any
		// other class body is an anonymous class or an enum constant body.
		if _, ok := n.GetParent().(*parser.ClassDeclarationContext); !ok {
			return
		}
		collectChildren(n, owner, out)
		return
	case *parser.MethodDeclarationContext:
		m := Method{
			OwnerType: owner,
			Name:      identText(n.Identifier()),
			Params:    paramTypes(n.FormalParameters()),
			HasBody:   hasMethodBody(n.MethodBody()),
		}
		start := firstToken(n.TypeTypeOrVoid(), n)
		setRange(&m, start, n.GetStop())
		*out = append(*out, m)
		return
	case *parser.ConstructorDeclarationContext:
		m := Method{
			OwnerType:   owner,
			Name:        identText(n.Identifier()),
			Params:      paramTypes(n.FormalParameters()),
			Constructor: true,
			HasBody:     n.Block() != nil,
		}
		start := firstToken(n.Identifier(), n)
		setRange(&m, start, n.GetStop())
		*out = append(*out, m)
		return
	case *parser.CompactConstructorDeclarationContext:
		m := Method{
			OwnerType:   owner,
			Name:        identText(n.Identifier()),
			Constructor: true,
			HasBody:     n.Block() != nil,
		}
		start := firstToken(n.Identifier(), n)
		setRange(&m, start, n.GetStop())
		*out = append(*out, m)
		return
	case *parser.InterfaceCommonBodyDeclarationContext:
		m := Method{
			OwnerType: owner,
			Name:      identText(n.Identifier()),
			Params:    paramTypes(n.FormalParameters()),
			HasBody:   hasMethodBody(n.MethodBody()),
		}
		start := firstToken(n.TypeTypeOrVoid(), n)
		setRange(&m, start, n.GetStop())
		*out = append(*out, m)
		return
	}
	collectChildren(tree, owner, out)
}

func collectChildren(tree antlr.Tree, owner string, out *[]Method) {
	if tree == nil {
		return
	}
	for i := 0; i < tree.GetChildCount(); i++ {
		collect(tree.GetChild(i), owner, out)
	}
}

func hasMethodBody(body parser.IMethodBodyContext) bool {
	if body == nil {
		return false
	}
	return body.Block() != nil
}

// paramTypes reads the parameters in declaration order. The grammar parses the
// first parameter directly and each following group through formalParameterList.
func paramTypes(fp parser.IFormalParametersContext) []string {
	if fp == nil {
		return nil
	}
	var out []string
	if p := fp.FormalParameter(); p != nil {
		out = append(out, paramType(p))
	}
	for _, list := range fp.AllFormalParameterList() {
		if list == nil {
			continue
		}
		for _, p := range list.AllFormalParameter() {
			if p == nil {
				continue
			}
			out = append(out, paramType(p))
		}
	}
	return out
}

func paramType(p parser.IFormalParameterContext) string {
	tt := p.TypeType()
	if tt == nil {
		return ""
	}
	text := tt.GetText()
	if p.ELLIPSIS() != nil {
		text += "..."
	}
	return text
}

func firstToken(ctx antlr.ParserRuleContext, fallback antlr.ParserRuleContext) antlr.Token {
	if ctx != nil {
		if tok := ctx.GetStart(); tok != nil {
			return tok
		}
	}
	if fallback == nil {
		return nil
	}
	return fallback.GetStart()
}

func setRange(m *Method, start, stop antlr.Token) {
	if start == nil {
		return
	}
	startLine := start.GetLine()
	startCol := start.GetColumn() + 1
	if startLine < 1 {
		startLine = 1
	}
	if startCol < 1 {
		startCol = 1
	}
	endLine, endCol := startLine, startCol
	if stop != nil {
		endLine = stop.GetLine()
		endCol = stop.GetColumn() + len(stop.GetText())
		if endLine < startLine {
			endLine = startLine
		}
		if endCol < 1 {
			endCol = 1
		}
	}
	m.StartLine, m.StartCol = startLine, startCol
	m.EndLine, m.EndCol = endLine, endCol
}

func identText(ident parser.IIdentifierContext) string {
	if ident == nil {
		return ""
	}
	return ident.GetText()
}

func joinOwner(owner, name string) string {
	if name == "" {
		return owner
	}
	if owner == "" {
		return name
	}
	return owner + "." + name
}
