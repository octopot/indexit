package reminders

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"go.octolab.org/toolset/indexit/internal/command/apple/internal/automation"
)

//go:embed reminders.js
var script string

func read(ctx context.Context, demo bool, mode, id string, now time.Time, timeout time.Duration) (snapshot, error) {
	if demo {
		return sample(now), nil
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	var s snapshot
	err := automation.Read(ctx, "Reminders", script, &s, mode, id)
	if errors.Is(err, context.DeadlineExceeded) {
		return snapshot{}, fmt.Errorf("%w, try a longer --timeout", err)
	}
	if err != nil {
		return snapshot{}, err
	}
	return s, nil
}

func sample(now time.Time) snapshot {
	day := func(offset int) string { return now.AddDate(0, 0, offset).Format(time.DateOnly) }
	stamp := func(offset, hour int) string {
		t := now.AddDate(0, 0, offset)
		return time.Date(t.Year(), t.Month(), t.Day(), hour, 0, 0, 0, t.Location()).Format(time.RFC3339)
	}
	s := snapshot{
		Accounts: []entry{{ID: "cloud", Name: "iCloud"}, {ID: "local", Name: "On My Mac"}},
		Lists:    []entry{{ID: "studio", Parent: "cloud", Name: "Studio"}, {ID: "empty", Parent: "cloud", Name: "Archive"}, {ID: "trip", Parent: "cloud", Name: "Field"}, {ID: "desk", Parent: "local", Name: "Studio"}},
		Items: []reminder{
			{ID: "r1", Parent: "studio", Title: "Print the atlas", Body: "Confirm the final paper stock.\nBring the colour proof.", Flagged: true, Priority: 1, DueAt: stamp(0, 17), AllDay: day(0), Alert: stamp(0, 15)},
			{ID: "r2", Parent: "r1", Title: "Check captions", Body: "Verify the lighthouse coordinates.", Priority: 5, AllDay: day(0)},
			{ID: "r3", Parent: "r1", Title: "Send proof", Body: "Two copies for the editor.", Completed: true, CompletedAt: stamp(-2, 10), AllDay: day(-1)},
			{ID: "r4", Parent: "trip", Title: "Забрать плёнку", Body: "Лаборатория у станции.", Priority: 9, AllDay: day(-1), Flagged: true},
			{ID: "r5", Parent: "trip", Title: "Pack tripod", Body: "Check the quick release plate.", AllDay: day(1)},
			{ID: "r6", Parent: "desk", Title: "Print the atlas", Body: "A4 draft for the desk."},
		}}
	for i := range s.Items {
		s.Items[i].Created = stamp(-7, 9)
		s.Items[i].Modified = stamp(-1, 10)
	}
	return s
}
