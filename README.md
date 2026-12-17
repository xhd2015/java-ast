# java-ast

Pure-Go Java parser (ANTLR 4), per-line facts and per-method facts.

## linefacts — which lines carry code and which carry a probe

- **Empty**: the line has no default-channel token (blank, `//`, `/* */`).
- **NoBytecode**: the line has tokens but typically compiles without a debug
  line-number instruction (`package` / `import`, type headers, method
  signatures, empty bodies, compile-time constant fields).

```go
facts, err := linefacts.CollectLineFacts(src)
// facts.Empty, facts.NoBytecode are 1-based and disjoint
```

## methodfacts — which methods the unit declares

```go
methods, err := methodfacts.CollectMethods(src)
// Method{OwnerType, Name, Params, Constructor, HasBody, StartLine/StartCol, EndLine/EndCol}
```

A method's range starts at the declaration's own first token (its type, or the
type name for a constructor) and ends at the closing brace or `;`; modifiers and
annotations stay outside. `HasBody` is false for an abstract or interface
declaration — such a method has no executable line.

Bodies of anonymous classes (including enum constant bodies) and lambdas are not
reported as methods: they have no addressable name of their own and their lines
belong to the declaring method.

Runtime depends only on `github.com/antlr4-go/antlr/v4`. There is
no JDK, JAR, or cgo at consume time.

Regenerate the parser (needs a JDK and `antlr-4.12.0-complete.jar`):

```sh
bash tools/gen.sh
```
