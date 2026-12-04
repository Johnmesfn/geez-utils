# geez-utils

Go utilities for normalizing and inspecting Ge'ez (Ethiopic / Amharic) text.

Amharic has several homophone families (`ሀ/ሐ/ኀ`, `ሰ/ሠ`, `አ/ዐ`, `ጸ/ፀ`) as well as 1st/4th order overlaps (`ሀ/ሃ`, `አ/ኣ`). `geez-utils` maps them to canonical characters in a single pass so search queries match regardless of spelling variant.

## Install

```bash
go get github.com/Johnmesfn/geez-utils
```

## Usage

```go
package main

import (
	"fmt"
	geezutils "github.com/Johnmesfn/geez-utils"
)

func main() {
	stored := geezutils.NormalizeSearch("ጸሀይ ዓለም") // "ጸሀይ አለም"
	query := geezutils.NormalizeSearch("ፀሐይ ኣለም")  // "ጸሀይ አለም"

	fmt.Println(stored == query)                // true
	fmt.Println(geezutils.HasGeez("Hello ሰላም")) // true
}
```

Non-Ge'ez characters, Latin casing, and Ethiopic punctuation (`፡`) are preserved as-is.

## License

MIT
