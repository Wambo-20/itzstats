package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	bolt "go.etcd.io/bbolt"
)

// Personal annotations are stored separately from printer-reported jobs.
// Statistics, achievements and any future ranking can still consume raw jobs.
type PersonalPrintMark struct {
	ID      string
	Label   string
	Updated int64
}

const personalMarkBucket = "personalPrintMarks"

var personalPrintQuotes = []string{
	"Ach, ein Testdruck. So nennt man das heutzutage also.",
	"Ich hab nichts gesehen. Deine Statistik übrigens auch nicht.",
	"Bewusst abgebrochen? Na klar. Und das Spaghetti-Monster war geplant.",
	"Das war bestimmt künstlerische Freiheit.",
	"Na gut, ich glaub dir. Diesmal.",
	"Aus Fehlern lernt man. Oder man nennt sie einfach Testdrucke.",
	"Operation Statistikrettung erfolgreich.",
}

func validPersonalLabel(s string) bool { return s == "test" || s == "intentional" }
func setPersonalPrintMark(id, label string) (string, error) {
	if label == "finished" || label == "unfinished" {
		return "", confirmPrintEnd(id, label == "finished")
	}
	if id == "" || len(id) > 32768 || label != "" && !validPersonalLabel(label) {
		return "", fmt.Errorf("Ungültige Kennzeichnung")
	}
	changed := false
	err := db.Update(func(tx *bolt.Tx) error {
		jobs := tx.Bucket([]byte("jobs"))
		var j Job
		if jobs == nil || json.Unmarshal(jobs.Get([]byte(id)), &j) != nil || j.ID != id || (j.State != "FAILED" && (j.State!="FINISH" || label=="intentional")) {
			return fmt.Errorf("Kennzeichnung für diesen Druckstatus nicht möglich")
		}
		b, e := tx.CreateBucketIfNotExists([]byte(personalMarkBucket))
		if e != nil {
			return e
		}
		var previous PersonalPrintMark
		_ = json.Unmarshal(b.Get([]byte(id)), &previous)
		if previous.Label == label {
			return nil
		}
		changed = true
		if label == "" {
			return b.Delete([]byte(id))
		}
		return b.Put([]byte(id), encode(PersonalPrintMark{id, label, time.Now().Unix()}))
	})
	if err != nil {
		return "", err
	}
	if !changed || label == "" {
		return "", nil
	}
	return personalPrintQuotes[rand.Intn(len(personalPrintQuotes))], nil
}
func withPersonalMarks(jobs []Job) []Job {
	out := append([]Job{}, jobs...)
	_ = db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(personalMarkBucket))
		for i := range out {
			j := &out[i]
			j.PersonalLabel = ""
			if b == nil || (j.State!="FAILED"&&j.State!="FINISH") {
				continue
			}
			var mark PersonalPrintMark
			if json.Unmarshal(b.Get([]byte(j.ID)), &mark) == nil && mark.ID == j.ID && validPersonalLabel(mark.Label) && (j.State=="FAILED"||mark.Label=="test") {
				j.PersonalLabel = mark.Label
			}
		}
		return nil
	})
	return out
}
