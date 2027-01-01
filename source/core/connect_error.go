package main

import (
	"crypto/tls"
	"errors"
	"io"
	"net"
	"strings"
	"syscall"

	"github.com/eclipse/paho.mqtt.golang/packets"
)

var errPinChanged = errors.New("Geräteschlüssel geändert")

// connectError explains why a Bambu Lab printer could not be reached. text is
// for the person setting it up, short ends up in the status and in problem
// reports. Neither ever contains the address, serial number or access code.
type connectError struct{ text, short string }

func (e *connectError) Error() string { return e.text }

// explainConnect maps the cause to a message. nil means the library did not
// finish in time.
func explainConnect(err error) *connectError {
	var ne net.Error
	var op *net.OpError
	var record tls.RecordHeaderError
	var alert tls.AlertError
	switch {
	case err == nil, errors.As(err, &ne) && ne.Timeout():
		return &connectError{"Der Drucker antwortet nicht. Prüfe IP-Adresse, WLAN, VPN und Firewall.", "antwortet nicht"}
	case errors.Is(err, packets.ErrorRefusedBadUsernameOrPassword), errors.Is(err, packets.ErrorRefusedNotAuthorised):
		return &connectError{"Der Zugangscode stimmt nicht. Lies ihn neu am Display des Druckers ab.", "Zugangscode abgelehnt"}
	case errors.Is(err, errPinChanged):
		return &connectError{"Der Drucker hat einen anderen Geräteschlüssel als bei der Einrichtung. Das kann nach einem Zurücksetzen, einer Reparatur oder einem Firmware-Update passieren, oder unter dieser IP-Adresse antwortet ein anderes Gerät. Stimmt die IP-Adresse, entferne den Drucker in itzStats und füge ihn neu hinzu. Deine Drucke bleiben erhalten.", "Geräteschlüssel geändert"}
	case errors.As(err, &op) && op.Op == "dial":
		return &connectError{"Der Drucker antwortet nicht. Prüfe IP-Adresse, WLAN, VPN und Firewall.", "antwortet nicht"}
	}
	short := "unbekannter Fehler"
	switch {
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, syscall.ECONNRESET), errors.Is(err, syscall.EPIPE):
		short = "Gegenstelle hat sofort getrennt"
	case errors.As(err, &record), errors.As(err, &alert), strings.Contains(err.Error(), "tls:"):
		short = "TLS-Verbindung fehlgeschlagen"
	case errors.Is(err, packets.ErrorRefusedServerUnavailable):
		short = "Dienst im Drucker nicht verfügbar"
	case errors.Is(err, packets.ErrorRefusedIDRejected), errors.Is(err, packets.ErrorRefusedBadProtocolVersion):
		short = "Anmeldung vom Drucker abgelehnt"
	}
	return &connectError{"Die Verbindung zum Drucker ist fehlgeschlagen (" + short + "). Prüfe IP-Adresse und Zugangscode und starte den Drucker neu.", short}
}

// offlineLink is the status line of a printer that is not connected.
func offlineLink(err error) string {
	link := "Offline · neuer Versuch in 30 s"
	var c *connectError
	if errors.As(err, &c) {
		link += " · " + c.short
	}
	return link
}
