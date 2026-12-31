package main

// The stages of the shared journey are earned in itzStats Online only. The server names the
// ones this account has earned in every sync reply; at home they stay hidden until then.
import (
	"encoding/json"
	"reflect"
	"sort"
	"time"

	bolt "go.etcd.io/bbolt"
)

type onlineStage struct {
	KM int   `json:"km"`
	At int64 `json:"at"`
}

// onlineKeepStages takes over the whole list. A server without the field leaves the known one alone.
func onlineKeepStages(list *[]onlineStage, now time.Time) {
	if list == nil || db == nil {
		return
	}
	keep, seen := []onlineStage{}, map[int]bool{}
	for _, s := range *list {
		if stageNames[s.KM] == "" || seen[s.KM] || s.At <= 0 || s.At > now.Add(24*time.Hour).Unix() {
			continue
		}
		seen[s.KM] = true
		keep = append(keep, s)
	}
	sort.Slice(keep, func(i, j int) bool { return keep[i].KM < keep[j].KM })
	if reflect.DeepEqual(keep, onlineStages()) {
		return
	}
	_ = save(onlineBucket, "stages", keep)
}

func onlineStages() []onlineStage {
	list := []onlineStage{}
	if db == nil {
		return list
	}
	_ = db.View(func(tx *bolt.Tx) error {
		if b := tx.Bucket([]byte(onlineBucket)); b != nil && b.Get([]byte("stages")) != nil {
			_ = json.Unmarshal(b.Get([]byte("stages")), &list)
		}
		return nil
	})
	return list
}

// earnedStages must not be called inside a database transaction.
func earnedStages() []Pin {
	pins := []Pin{}
	for _, s := range onlineStages() {
		pins = append(pins, Pin{Goal: float64(s.KM), Value: float64(s.KM), Date: s.At, Name: stageNames[s.KM]})
	}
	return pins
}
