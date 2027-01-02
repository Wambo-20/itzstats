package main

// The hidden medals 83 to 112 depend on details that never leave the house. itzStats works them out
// at home and tells itzStats Online only the number of an earned medal and when it was earned.
import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"time"

	bolt "go.etcd.io/bbolt"
)

const onlineMedalsEndpoint = "https://app.itzstats.de/v1/medals"
const firstStoryMedal, lastStoryMedal = 83, 112

// Whether the server takes earned medals. It says so in every sync reply.
var onlineTakesMedals bool

type onlineMedal struct {
	ID int   `json:"id"`
	At int64 `json:"at"`
}

func onlineMedals(jobs []Job, now time.Time) []onlineMedal {
	list := []onlineMedal{}
	for _, p := range secretAwards(awardJobs(jobs, now), now).Pins {
		if id := int(p.Goal); p.Date > 0 && id >= firstStoryMedal && id <= lastStoryMedal {
			list = append(list, onlineMedal{id, p.Date})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

// onlineTellMedals sends the whole list whenever it has changed. The list replaces the former one, so a
// medal also disappears again when its print is excluded. A failure is simply tried again next time.
// Once a day it is sent anyway, in case the server had to be restored from an older backup.
func onlineTellMedals(ctx context.Context, key string, list []onlineMedal, now time.Time) {
	if !onlineTakesMedals || db == nil {
		return
	}
	data, e := json.Marshal(map[string]any{"medals": list})
	if e != nil {
		return
	}
	sum := sha256.Sum256(append([]byte(key+"\n"), data...))
	hash := hex.EncodeToString(sum[:])
	var known struct {
		Hash string
		At   int64
	}
	_ = db.View(func(tx *bolt.Tx) error {
		if b := tx.Bucket([]byte(onlineBucket)); b != nil && b.Get([]byte("medals")) != nil {
			return json.Unmarshal(b.Get([]byte("medals")), &known)
		}
		return nil
	})
	age := now.Unix() - known.At
	if (known.Hash == hash && age >= 0 && age < 86400) || (known.Hash == "" && len(list) == 0) {
		return
	}
	req, e := http.NewRequestWithContext(ctx, "PUT", onlineMedalsEndpoint, bytes.NewReader(data))
	if e != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("X-ItzStats-Version", onlineVersion)
	onlineSeal(req, key, data)
	response, e := onlineClient.Do(req)
	if e != nil {
		return
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 8192))
	if response.StatusCode == http.StatusOK || response.StatusCode == http.StatusNoContent {
		known.Hash, known.At = hash, now.Unix()
		_ = save(onlineBucket, "medals", known)
	}
}
