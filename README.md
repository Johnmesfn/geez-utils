# geez-utils

[![CI](https://github.com/Johnmesfn/geez-utils/actions/workflows/ci.yml/badge.svg)](https://github.com/Johnmesfn/geez-utils/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Johnmesfn/geez-utils.svg)](https://pkg.go.dev/github.com/Johnmesfn/geez-utils)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

A fast, zero-dependency Go utility for normalizing and inspecting Ge'ez script (Ethiopic / Amharic) text.

## Highlights

- **Zero dependencies**: Pure Go standard library (`strings.Map`).
- **Zero allocations on canonical text**: `0 B/op, 0 allocs/op` when no characters need replacing.
- **Amharic homophone normalization**: Normalizes all 7 Fidel orders (`ሀ`/`ሐ`/`ኀ`, `ሰ`/`ሠ`, `አ`/`ዐ`, `ጸ`/`ፀ`, `ሗ` → `ኋ`) plus 1st/4th-order vowel homophones (`ሃ`/`ሓ`/`ኃ` → `ሀ`, `ኣ`/`ዓ` → `አ`).
- **Language-aware strict mode**: Use `LangGeez` with `NormalizeForLanguage` to preserve distinct classical Ge'ez phonemes (`ሰረቀ` vs `ሠረቀ`).
- **Fuzz-tested**: Verified with 44,000+ fuzz executions for idempotency and UTF-8 safety.

## Installation

```bash
go get github.com/Johnmesfn/geez-utils
```

## Quick Start

```go
package main

import (
	"fmt"
	geezutils "github.com/Johnmesfn/geez-utils"
)

func main() {
	// Normalize both indexed text and user search queries (Amharic)
	stored := geezutils.NormalizeAmharic("ጸሀይ ዓለም") // "ጸሀይ አለም"
	query := geezutils.NormalizeAmharic("ፀሐይ አለም")  // "ጸሀይ አለም"
	fmt.Println(stored == query) // true

	// Preserve classical Ge'ez phonemic distinctions
	strict := geezutils.NormalizeForLanguage("ሰረቀ ሠረቀ", geezutils.LangGeez)
	fmt.Println(strict) // "ሰረቀ ሠረቀ"

	// Inspect Ethiopic characters
	fmt.Println(geezutils.HasGeez("Addis ሰላም")) // true
}
```

## License

MIT © Yohannes Mesfin