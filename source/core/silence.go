package main

import (
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Funkstille bei bestehender Verbindung: Abgerissene Verbindungen erkennt
// bereits der MQTT-Client. Hier geht es um einen Drucker, der mitten im Druck
// nichts mehr meldet. Eine Antwort vor Ablauf von 150 s verhindert die Lücke.
const (
	silenceLimit = 60
	// Die P1-Reihe verträgt vollständige Abfragen höchstens alle fünf Minuten.
	fullStatusPause = 300
)

var statusTick = 5 * time.Second // in Tests kürzer

func requestFullStatus(c mqtt.Client, sn string) {
	c.Publish("device/"+sn+"/request", 0, false, `{"pushing":{"sequence_id":"1","command":"pushall"}}`)
}

// silenceAction: erst neu anfragen; bleibt auch das ohne Antwort, neu verbinden.
// Das Verbinden fragt selbst einmal den vollständigen Status ab.
func silenceAction(printing bool, silent, sinceFull int64) string {
	switch {
	case !printing || silent < silenceLimit || sinceFull < fullStatusPause:
		return ""
	case silent >= fullStatusPause:
		return "reconnect"
	}
	return "request"
}
