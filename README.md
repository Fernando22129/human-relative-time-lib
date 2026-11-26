# human-relative-time-lib

Turns time gaps into relative phrases such as "3 hours ago" or "in 2 days", with adjustable thresholds.

```go
package main

import (
	"fmt"
	"time"

	humanrelativetimelib "github.com/yourname/human-relative-time-lib"
)

func main() {
	f := humanrelativetimelib.NewFormatter(humanrelativetimelib.DefaultThresholds(), nil)
	past := time.Now().Add(-3 * time.Hour)
	future := time.Now().Add(2 * 24 * time.Hour)
	fmt.Println(f.Format(past))   // 3 hours ago
	fmt.Println(f.Format(future)) // in 2 days
}
```

The `Formatter` holds a `Thresholds` struct and a clock function. Passing `nil` for the clock uses `time.Now`. In tests, supply a fake clock to get deterministic output.

## Why this exists

Formatting relative times is common but the "right" boundaries are context-dependent. A chat app may want "just now" for anything under a minute, while a log viewer may want precise seconds. This library exposes the thresholds as data rather than hard-coding them, so one implementation covers both cases. The trade-off is that callers must choose thresholds; the `DefaultThresholds` function provides conventional values (60s minute, 3600s hour, etc.) for the common case.

## Edge case

A zero duration is formatted as "1 second ago" rather than "0 seconds ago". This avoids the awkward "0 seconds" phrase and matches the guard against rounding a small non-zero value down to zero. If you need exact zero handling, check for it before calling `FormatDuration`.

## API

- `type Thresholds struct { Minute, Hour, Day, Month, Year float64 }`
- `func DefaultThresholds() Thresholds`
- `type Formatter struct { Thresholds Thresholds; Now func() time.Time }`
- `func NewFormatter(t Thresholds, now func() time.Time) *Formatter`
- `func (f *Formatter) Format(t time.Time) string`
- `func (f *Formatter) FormatDuration(d time.Duration) string`
