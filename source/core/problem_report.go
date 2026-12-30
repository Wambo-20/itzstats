package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Sent only when the person presses the send button, never in the background.
var problemEndpoint = "https://app.itzstats.de/v1/problems"
var problemID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type problemReport struct {
	Version int    `json:"version"`
	ID      string `json:"id"`
	Problem string `json:"problem"`
	Report  string `json:"report"`
	Contact string `json:"contact"`
}

func problemSend(d Device, version string) (any, error) {
	var p problemReport
	if json.Unmarshal([]byte(d.Secret), &p) != nil {
		return nil, fmt.Errorf("Meldung ist nicht lesbar.")
	}
	p.Version = 1
	p.Problem, p.Report, p.Contact = strings.TrimSpace(p.Problem), strings.TrimSpace(p.Report), strings.TrimSpace(p.Contact)
	if !problemID.MatchString(p.ID) || p.Problem == "" || p.Report == "" || utf8.RuneCountInString(p.Problem) > 1500 || utf8.RuneCountInString(p.Report) > 4000 || utf8.RuneCountInString(p.Contact) > 120 {
		return nil, fmt.Errorf("Meldung ist leer oder zu lang.")
	}
	data, e := json.Marshal(p)
	if e != nil {
		return nil, e
	}
	req, e := http.NewRequest("POST", problemEndpoint, bytes.NewReader(data))
	if e != nil {
		return nil, fmt.Errorf("Meldung konnte nicht erstellt werden.")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-ItzStats-Version", version)
	// A connected hub is recognized by its key; everyone else sends without an account.
	if cfg, e := onlineRead(); e == nil && cfg.Cipher != "" {
		if key, e := protect(cfg.Cipher, false); e == nil {
			req.Header.Set("Authorization", "Bearer "+key)
		}
	}
	response, e := onlineClient.Do(req)
	if e != nil {
		return nil, fmt.Errorf("Der Server ist gerade nicht erreichbar. Bitte den Text kopieren oder später noch einmal senden.")
	}
	defer response.Body.Close()
	io.Copy(io.Discard, io.LimitReader(response.Body, 8192))
	switch response.StatusCode {
	case 200, 201:
		return true, nil
	case 429:
		return nil, fmt.Errorf("Gerade kamen zu viele Meldungen an. Bitte später noch einmal senden oder den Text kopieren.")
	}
	return nil, fmt.Errorf("Die Meldung wurde nicht angenommen. Bitte stattdessen den Text kopieren.")
}
