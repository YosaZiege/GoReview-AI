# GoReview AI

A command-line architecture-smell analyzer for Go and Python, with optional AI-assisted explanations and refactoring suggestions.

## Build and run

Requires the Go toolchain declared in `go.mod` and access to Go module dependencies.

```sh
go build -o gorview .
./gorview .
./gorview --format json .
./gorview --format html --output report.html .
./gorview --min-score 70 .
```

## Architecture

- `languages/`: Go AST/type analysis and heuristic Python parsing.
- `detectors/`: complexity, oversized types and concrete dependency checks.
- `core/`: findings, reports and maintainability scoring.
- `llm/`: optional Ollama/OpenAI enrichment and package-level review.
- `output/`: terminal, JSON and escaped HTML reports.

## AI and privacy

Static mode does not call an LLM. Go package loading may resolve dependencies over the network. Optional AI modes send finding metadata or stripped source to the configured provider. Stripped source is **not** a secret-redaction mechanism; avoid sending confidential projects without authorization. Prefer environment variables for API credentials.

## Development

```sh
go test ./...
go vet ./...
```

Scores are heuristic, not a security certification or a normalized comparison across differently sized projects. Python analysis is approximate. See [documentation](DOCUMENTATION.md) for detailed options.
