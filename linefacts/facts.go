package linefacts

import (
	"bytes"

	"github.com/antlr4-go/antlr/v4"

	"github.com/xhd2015/java-ast/parser"
)

// LineFacts classifies 1-based source lines.
//
// Empty and NoBytecode are disjoint. Empty is a layout fact (no default-channel
// token). NoBytecode is a compiler fact: the line has tokens, but they typically
// compile without a debug line-number instruction (package/import, type headers,
// method signatures, empty bodies, compile-time constant fields).
type LineFacts struct {
	Empty      []int
	NoBytecode []int
}

// CollectLineFacts classifies every line of a Java compilation unit.
// Parse errors still yield Empty from the token stream; NoBytecode is omitted
// when the parse tree is unusable, and the parse error is returned.
func CollectLineFacts(src []byte) (LineFacts, error) {
	file, parseErr := parser.Parse(src)
	n := lineCount(src)
	if n == 0 {
		return LineFacts{}, parseErr
	}

	hasCode := make([]bool, n+1)
	markDefaultChannel(file, hasCode)

	var empty []int
	for line := 1; line <= n; line++ {
		if !hasCode[line] {
			empty = append(empty, line)
		}
	}

	facts := LineFacts{Empty: empty}
	if parseErr != nil || file == nil || file.Tree == nil {
		return facts, parseErr
	}

	exec := make([]bool, n+1)
	markExecutable(file.Tree, exec)

	var noBytecode []int
	for line := 1; line <= n; line++ {
		if hasCode[line] && !exec[line] {
			noBytecode = append(noBytecode, line)
		}
	}
	facts.NoBytecode = noBytecode
	return facts, parseErr
}

func markDefaultChannel(file *parser.File, hasCode []bool) {
	if file == nil {
		return
	}
	input := antlr.NewInputStream(string(file.Src))
	lexer := parser.NewJavaLexer(input)
	for {
		tok := lexer.NextToken()
		if tok == nil || tok.GetTokenType() == antlr.TokenEOF {
			break
		}
		if tok.GetChannel() != antlr.TokenDefaultChannel {
			continue
		}
		start, end := tokenLines(file.Src, tok)
		for line := start; line <= end && line < len(hasCode); line++ {
			hasCode[line] = true
		}
	}
}

func markExecutable(tree antlr.Tree, exec []bool) {
	walk(tree, func(node antlr.ParseTree) {
		switch n := node.(type) {
		case *parser.BlockStatementContext:
			markStatement(exec, n)
		case *parser.ClassBodyDeclarationContext:
			if member := n.MemberDeclaration(); member != nil {
				if field, ok := member.FieldDeclaration().(*parser.FieldDeclarationContext); ok && field != nil && !isCompileTimeConstantField(n, field) {
					markRange(exec, field)
				}
			}
		case *parser.ConstDeclarationContext:
			for _, d := range n.AllConstantDeclarator() {
				if !isConstantInitializer(d.VariableInitializer()) {
					markRange(exec, d)
				}
			}
		case *parser.EnumConstantContext:
			if n.Arguments() != nil {
				markRange(exec, n.Arguments())
			}
		}
	})
}

func isCompileTimeConstantField(body *parser.ClassBodyDeclarationContext, field *parser.FieldDeclarationContext) bool {
	if body == nil || field == nil {
		return false
	}
	static, final := false, false
	for _, mod := range body.AllModifier() {
		cim := mod.ClassOrInterfaceModifier()
		if cim == nil {
			continue
		}
		if cim.STATIC() != nil {
			static = true
		}
		if cim.FINAL() != nil {
			final = true
		}
	}
	if !static || !final {
		return false
	}
	inits := field.VariableDeclarators()
	if inits == nil {
		return false
	}
	for _, d := range inits.AllVariableDeclarator() {
		if !isConstantInitializer(d.VariableInitializer()) {
			return false
		}
	}
	return true
}

func isConstantInitializer(init parser.IVariableInitializerContext) bool {
	if init == nil {
		return true
	}
	if init.ArrayInitializer() != nil {
		arr := init.ArrayInitializer()
		for _, inner := range arr.AllVariableInitializer() {
			if !isConstantInitializer(inner) {
				return false
			}
		}
		return true
	}
	expr := init.Expression()
	if expr == nil {
		return false
	}
	return isLiteralExpression(expr)
}

func isLiteralExpression(tree antlr.Tree) bool {
	if tree == nil {
		return false
	}
	switch tree.(type) {
	case *parser.LiteralContext:
		return true
	case antlr.TerminalNode:
		return false
	case *parser.ExpressionContext, *parser.PrimaryContext:
		// unwrap a single-child expression wrapping a literal
		if tree.GetChildCount() != 1 {
			return false
		}
		return isLiteralExpression(tree.GetChild(0))
	default:
		if tree.GetChildCount() == 1 {
			return isLiteralExpression(tree.GetChild(0))
		}
		return false
	}
}

func markRange(exec []bool, ctx antlr.ParserRuleContext) {
	if ctx == nil {
		return
	}
	start := ctx.GetStart()
	stop := ctx.GetStop()
	if start == nil {
		return
	}
	from := start.GetLine()
	to := from
	if stop != nil {
		to = stop.GetLine()
	}
	for line := from; line <= to && line < len(exec); line++ {
		exec[line] = true
	}
}

func tokenLines(src []byte, tok antlr.Token) (int, int) {
	start := tok.GetLine()
	if start < 1 {
		start = 1
	}
	end := start
	if stop := tok.GetStop(); stop >= tok.GetStart() {
		end = indexLine(src, stop)
	}
	if end < start {
		end = start
	}
	return start, end
}

func indexLine(src []byte, idx int) int {
	if idx < 0 {
		return 1
	}
	if idx >= len(src) {
		idx = len(src) - 1
	}
	line := 1
	for i := 0; i <= idx && i < len(src); i++ {
		if i < idx && src[i] == '\n' {
			line++
		}
	}
	return line
}

func lineCount(src []byte) int {
	if len(src) == 0 {
		return 0
	}
	n := bytes.Count(src, []byte{'\n'}) + 1
	if bytes.HasSuffix(src, []byte{'\n'}) {
		n--
	}
	if n < 1 {
		return 1
	}
	return n
}

func walk(tree antlr.Tree, fn func(antlr.ParseTree)) {
	if tree == nil {
		return
	}
	if pt, ok := tree.(antlr.ParseTree); ok {
		fn(pt)
	}
	for i := 0; i < tree.GetChildCount(); i++ {
		walk(tree.GetChild(i), fn)
	}
}

// markStatement marks the lines a statement owns. A nested block statement
// spans its braces too, but a brace alone carries no probe, so only lines
// holding a non-brace token count.
func markStatement(exec []bool, st parser.IBlockStatementContext) {
	if st == nil {
		return
	}
	ctx, ok := st.(antlr.ParserRuleContext)
	if !ok {
		return
	}
	start, stop := ctx.GetStart(), ctx.GetStop()
	if start == nil || stop == nil {
		return
	}
	from, to := start.GetLine(), stop.GetLine()
	if from == to {
		markLine(exec, from)
		return
	}
	for line := from; line <= to; line++ {
		if lineHasNonBraceToken(st, line) {
			markLine(exec, line)
		}
	}
}

func lineHasNonBraceToken(tree antlr.Tree, line int) bool {
	found := false
	walkTree(tree, func(t antlr.Tree) {
		if found {
			return
		}
		tn, ok := t.(antlr.TerminalNode)
		if !ok {
			return
		}
		sym := tn.GetSymbol()
		if sym == nil || sym.GetLine() != line {
			return
		}
		switch sym.GetTokenType() {
		case parser.JavaParserLBRACE, parser.JavaParserRBRACE,
			parser.JavaParserLPAREN, parser.JavaParserRPAREN,
			parser.JavaParserSEMI:
			return
		}
		found = true
	})
	return found
}

func markLine(exec []bool, line int) {
	if line > 0 && line < len(exec) {
		exec[line] = true
	}
}

func walkTree(tree antlr.Tree, fn func(antlr.Tree)) {
	if tree == nil {
		return
	}
	fn(tree)
	for i := 0; i < tree.GetChildCount(); i++ {
		walkTree(tree.GetChild(i), fn)
	}
}
