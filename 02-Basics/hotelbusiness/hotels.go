//go:build !solution

package hotelbusiness

import "sort"

type Guest struct {
	CheckInDate  int
	CheckOutDate int
}

type Load struct {
	StartDate  int
	GuestCount int
}

func ComputeLoad(guests []Guest) []Load {
	delta := make(map[int]int)

	for _, g := range guests {
		delta[g.CheckInDate]++
		delta[g.CheckOutDate]--
	}

	days := make([]int, 0, len(delta))

	for k := range delta {
		days = append(days, k)
	}

	sort.Ints(days)
	loads := make([]Load, 0, len(days))
	cur := 0

	for _, k := range days {
		if delta[k] == 0 {
			continue
		}

		cur += delta[k]

		loads = append(loads, Load{StartDate: k, GuestCount: cur})
	}

	return loads
}
