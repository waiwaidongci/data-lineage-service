package application

import (
	"context"
	"fmt"
	"sort"
	"time"
)

// RetentionPolicy controls how many historical snapshots are kept and for how
// long old snapshots may remain before being pruned.
type RetentionPolicy struct {
	Keep   int
	MaxAge time.Duration
}

// ApplyRetention removes snapshots that exceed either the count or age limit.
// It returns the number of snapshots removed.
func (s *Service) ApplyRetention(ctx context.Context, policy RetentionPolicy) (int, error) {
	if policy.Keep < 1 {
		policy.Keep = 5
	}
	snapshots, err := s.repo.ListSnapshots(ctx)
	if err != nil {
		return 0, fmt.Errorf("list snapshots: %v", err)
	}
	sort.Slice(snapshots, func(i, j int) bool { return snapshots[i].CreatedAt.Before(snapshots[j].CreatedAt) })
	cutoff := s.clock.Now().Add(-policy.MaxAge)
	removed := 0
	keepFrom := len(snapshots) - policy.Keep
	if keepFrom < 0 {
		keepFrom = 0
	}
	for index, snapshot := range snapshots {
		tooOld := policy.MaxAge > 0 && snapshot.CreatedAt.Before(cutoff)
		tooMany := index < keepFrom
		if !tooOld && !tooMany {
			continue
		}
		if err := s.repo.DeleteSnapshot(ctx, snapshot.ID); err != nil {
			return removed, fmt.Errorf("delete snapshot %s: %v", snapshot.ID, err)
		}
		removed++
	}
	return removed, nil
}
