package report

// Changes is what is new in a report since the one before: what the page shows
// first, and what the subscribers hear about.
type Changes struct {
	Statuses []StatusChange
	Picks    []PickChange
}

// StatusChange is a resort that opened, closed or opened in part.
type StatusChange struct {
	Resort        string
	Before, After Status
}

// PickChange is a day of the trip with another resort picked. The resorts are
// names; "" stands for no resort.
type PickChange struct {
	Date          string
	Before, After string
}

// None says that nothing changed.
func (c Changes) None() bool {
	return len(c.Statuses) == 0 && len(c.Picks) == 0
}

// Compare returns what changed from the report before to the one after it.
//
// Only what both reports know can change. A resort that is in one of them
// only, or whose status is unknown in one of them, is missing data, and so is
// a day that one of them has no pick for.
func Compare(before, after Report) Changes {
	return Changes{
		Statuses: compareStatuses(before, after),
		Picks:    comparePicks(before, after),
	}
}

func compareStatuses(before, after Report) []StatusChange {
	statusBefore := map[string]Status{}
	for _, resort := range before.Resorts {
		statusBefore[resort.ID] = resort.Status
	}
	var changes []StatusChange
	for _, resort := range after.Resorts {
		was, found := statusBefore[resort.ID]
		if !found || was == Unknown || resort.Status == Unknown || was == resort.Status {
			continue
		}
		changes = append(changes, StatusChange{Resort: resort.Name, Before: was, After: resort.Status})
	}
	return changes
}

func comparePicks(before, after Report) []PickChange {
	pickBefore := map[string]Pick{}
	for _, pick := range before.Picks {
		pickBefore[pick.Date] = pick
	}
	var changes []PickChange
	for _, pick := range after.Picks {
		was, found := pickBefore[pick.Date]
		if !found || sameResort(was, pick) {
			continue
		}
		changes = append(changes, PickChange{
			Date:   pick.Date,
			Before: before.PickedResort(was),
			After:  after.PickedResort(pick),
		})
	}
	return changes
}

// sameResort compares the ids, since a reporter can write a name another way.
func sameResort(a, b Pick) bool {
	if a.ResortID == nil || b.ResortID == nil {
		return a.ResortID == b.ResortID
	}
	return *a.ResortID == *b.ResortID
}
