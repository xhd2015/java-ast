package parser

import "github.com/antlr4-go/antlr/v4"

// JavaParserBase is the ANTLR superClass required by JavaParser.g4.
type JavaParserBase struct {
	*antlr.BaseParser
}

func (p *JavaParserBase) DoLastRecordComponent() bool {
	ctx := p.GetParserRuleContext()
	tctx, ok := ctx.(*RecordComponentListContext)
	if !ok {
		return true
	}
	rcs := tctx.AllRecordComponent()
	count := len(rcs)
	for c := 0; c < count; c++ {
		if rcs[c].ELLIPSIS() != nil && c+1 < count {
			return false
		}
	}
	return true
}

func (p *JavaParserBase) IsNotIdentifierAssign() bool {
	stream := p.GetTokenStream()
	la := stream.LA(1)
	switch la {
	case JavaParserIDENTIFIER,
		JavaParserMODULE,
		JavaParserOPEN,
		JavaParserREQUIRES,
		JavaParserEXPORTS,
		JavaParserOPENS,
		JavaParserTO,
		JavaParserUSES,
		JavaParserPROVIDES,
		JavaParserWHEN,
		JavaParserWITH,
		JavaParserTRANSITIVE,
		JavaParserYIELD,
		JavaParserSEALED,
		JavaParserPERMITS,
		JavaParserRECORD,
		JavaParserVAR:
	default:
		return true
	}
	return stream.LA(2) != JavaParserASSIGN
}
