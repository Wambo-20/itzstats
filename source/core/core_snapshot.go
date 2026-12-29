package main

import "time"

// CoreVersion is independent from platform package versions. A snapshot is an
// informational mirror of the local collector, not proof for a public ranking.
const CoreVersion = "0.1.0-dev"

// CoreSnapshotV1 deliberately includes no raw job, filename, device identifier,
// network address, credentials, personal notification text or camera data.
type CoreSnapshotV1 struct {
	Schema      int          `json:"schema"`
	CoreVersion string       `json:"core_version"`
	GeneratedAt time.Time    `json:"generated_at"`
	TimeZone    string       `json:"time_zone"`
	Streak      CoreStreak   `json:"streak"`
	Collections []Collection `json:"collections"`
}

type CoreStreak struct {
	Current int    `json:"current"`
	Best    int    `json:"best"`
	State   string `json:"state"`
}

// Build from the original, shared award and streak functions; no second set
// of award thresholds or date rules. The caller chooses its local timezone.
func buildCoreSnapshot(jobs []Job, at time.Time) CoreSnapshotV1 {
	current, best := series(jobs, at)
	return CoreSnapshotV1{
		Schema: 1, CoreVersion: CoreVersion, GeneratedAt: at.UTC(),
		TimeZone:    at.Location().String(),
		Streak:      CoreStreak{Current: current, Best: best, State: streakStatus(current, jobs, at)},
		Collections: collections(jobs, at),
	}
}

func localCoreSnapshot() CoreSnapshotV1 {
	at := time.Now()
	jobs := withPersonalMarks(checkedJobs(rows[Job]("jobs"), at))
	return buildCoreSnapshot(jobs, at)
}
