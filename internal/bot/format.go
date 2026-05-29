package bot

import (
	"fmt"
	"strings"
	"time"

	"github.com/kostixgym/waysfinder/internal/routes"
)

const tgMessageLimit = 4000

func formatResults(segments []*routes.Segment, fromCache bool) string {
	var b strings.Builder
	if fromCache {
		b.WriteString("you were looking for before:\n\n")
	}
	limit := 100
	if len(segments) < limit {
		limit = len(segments)
	}
	for i, s := range segments[:limit] {
		dep, _ := time.Parse(time.RFC3339, s.Departure)
		arr, _ := time.Parse(time.RFC3339, s.Arrival)
		fmt.Fprintf(&b, "%d. %s -> %s\n   %s - %s",
			i+1, s.FromTitle, s.ToTitle,
			dep.Format("02.01 15:04"), arr.Format("02.01 15:04"),
		)
		if s.HasTransfers && len(s.Trips) > 0 {
			b.WriteString("\n")
			for _, trip := range s.Trips {
				if tp := trip.TransferPoint; tp != "" {
					fmt.Fprintf(&b, "   transfer in %s\n", tp)
				}
				tdep, _ := time.Parse(time.RFC3339, trip.Departure)
				tarr, _ := time.Parse(time.RFC3339, trip.Arrival)
				fmt.Fprintf(&b, "   %s -> %s\n      %s - %s",
					trip.FromTitle, trip.ToTitle,
					tdep.Format("02.01 15:04"), tarr.Format("02.01 15:04"),
				)
				meta := []string{}
				if trip.ThreadNumber != "" {
					meta = append(meta, trip.ThreadNumber)
				}
				if trip.Carrier != "" {
					meta = append(meta, trip.Carrier)
				}
				if len(meta) > 0 {
					fmt.Fprintf(&b, " | %s", strings.Join(meta, " | "))
				}
				b.WriteString("\n")
			}
		} else if s.Carrier != "" {
			fmt.Fprintf(&b, "\n   %s\n", s.Carrier)
		} else {
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if len(segments) > limit {
		fmt.Fprintf(&b, "and %d more", len(segments)-limit)
	}

	out := b.String()
	if r := []rune(out); len(r) > tgMessageLimit {
		out = string(r[:tgMessageLimit]) + "\n…"
	}
	return out
}
