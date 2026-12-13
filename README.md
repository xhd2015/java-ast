# java-ast

Pure-Go Java parser (ANTLR 4) and per-line facts:

- **Empty**: the line has no default-channel token (blank, `//`, `/* */`).
- **NoBytecode**: the line has tokens but typically compiles without a debug
  line-number instruction (`package` / `import`, type headers, method
  signatures, empty bodies, compile-time constant fields).

Runtime depends only on `github.com/antlr4-go/antlr/v4`. There is
no JDK, JAR, or cgo at consume time.

```go
facts, err := linefacts.CollectLineFacts(src)
// facts.Empty, facts.NoBytecode are 1-based and disjoint
```

Regenerate the parser (needs a JDK and `antlr-4.12.0-complete.jar`):

```sh
bash tools/gen.sh
```
