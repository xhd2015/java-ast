package parser

import (
	"fmt"
	"strings"

	"github.com/antlr4-go/antlr/v4"
)

// File is a parsed compilation unit plus the token stream used to build it.
type File struct {
	Src    []byte
	Tree   antlr.ParseTree
	Tokens *antlr.CommonTokenStream
	Errs   []error
}

// Parse lexes and parses src as a Java compilation unit.
// A non-nil File is still returned when the grammar reports syntax errors
// so callers can fall back to token-only facts.
func Parse(src []byte) (*File, error) {
	input := antlr.NewInputStream(string(src))
	lexer := NewJavaLexer(input)
	listener := &errorListener{}
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(listener)

	tokens := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	p := NewJavaParser(tokens)
	p.RemoveErrorListeners()
	p.AddErrorListener(listener)

	tree := p.Compilationunit()
	f := &File{
		Src:    src,
		Tree:   tree,
		Tokens: tokens,
		Errs:   listener.errs,
	}
	if len(f.Errs) > 0 {
		return f, f.Errs[0]
	}
	return f, nil
}

type errorListener struct {
	*antlr.DefaultErrorListener
	errs []error
}

func (l *errorListener) SyntaxError(_ antlr.Recognizer, _ interface{}, line, column int, msg string, _ antlr.RecognitionException) {
	l.errs = append(l.errs, fmt.Errorf("%d:%d: %s", line, column, strings.TrimSpace(msg)))
}
