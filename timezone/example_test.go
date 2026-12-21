package timezone_test

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/timezone"
)

func ExampleResolve() {
	tz, ok := timezone.Resolve("Asia/Calcutta")
	if ok {
		fmt.Printf("%s -> countries=%v\n", tz.ID, tz.Countries)
	}
	// Output:
	// Asia/Kolkata -> countries=[IN]
}

func ExampleNearest() {
	tz, _ := timezone.Nearest(choros.Coordinates{Latitude: -23.5505, Longitude: -46.6333})
	fmt.Println(tz.ID)
	// Output:
	// America/Sao_Paulo
}

func ExampleConvert() {
	utc := time.Date(2026, time.July, 1, 15, 0, 0, 0, time.UTC)
	local, err := timezone.Convert("US/Eastern", utc)
	if err == nil {
		offset, _ := timezone.OffsetAt("America/New_York", utc)
		dst, _ := timezone.IsDST("America/New_York", utc)
		fmt.Printf("%s %s offset=%s dst=%v\n", local.Format(time.RFC3339), local.Location(), offset, dst)
	}
	// Output:
	// 2026-07-01T11:00:00-04:00 America/New_York offset=-4h0m0s dst=true
}

func ExampleFromWindows() {
	id, _ := timezone.FromWindows("E. South America Standard Time")
	win, _ := timezone.ToWindows(id)
	fmt.Printf("%s <-> %s\n", id, win)
	// Output:
	// America/Sao_Paulo <-> E. South America Standard Time
}
