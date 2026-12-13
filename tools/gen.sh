#!/usr/bin/env bash
# Generate parser/*.go from grammar/*.g4.
# Requires a JDK and antlr-4.12.0-complete.jar (download once if missing).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
JAR="${ANTLR_JAR:-$ROOT/tools/antlr-4.12.0-complete.jar}"
if [[ ! -f "$JAR" ]]; then
  echo "downloading antlr-4.12.0-complete.jar" >&2
  curl -fsSL -o "$JAR" 'https://www.antlr.org/download/antlr-4.12.0-complete.jar'
fi

OUT="$ROOT/parser"
java -jar "$JAR" -Dlanguage=Go -o "$OUT" -package parser -no-listener -no-visitor \
  "$ROOT/grammar/JavaLexer.g4" "$ROOT/grammar/JavaParser.g4"

# ANTLR emits Java this.X predicates; rewrite to p.X for Go.
python3 - "$OUT" <<'PY'
import pathlib, sys
root = pathlib.Path(sys.argv[1])
old_imp = 'github.com/antlr/antlr4/runtime/Go/antlr/v4'
new_imp = 'github.com/antlr4-go/antlr/v4'
for path in root.glob('java_*.go'):
    s = path.read_text()
    s = s.replace('this.IsNotIdentifierAssign()', 'p.IsNotIdentifierAssign()')
    s = s.replace('this.DoLastRecordComponent()', 'p.DoLastRecordComponent()')
    s = s.replace(old_imp, new_imp)
    path.write_text(s)
PY

echo "generated $OUT/java_lexer.go $OUT/java_parser.go"
