package main

import (
	"encoding/hex"
	"sort"
	"strings"
	"time"
)

// Hidden pins are lifetime awards. Names and conditions are sent to the UI only after completion.
var secretDefinitions = []struct{ Name, Rule string }{
	{"Nachteule", "Einen Druck zwischen 00:00 und 04:59 Uhr erfolgreich abschließen."},
	{"Plastikfabrik", "Drei unterschiedliche Drucker mit zeitlich überlappenden, erfolgreich abgeschlossenen Aufträgen."},
	{"Farbenblind", "Einen erfolgreichen Druck mit mindestens vier erfassten unterschiedlichen Filamentfarben abschließen."},
	{"Spaghetti-Bolognese", "Den ersten fehlgeschlagenen Druck erfassen. Ob es wirklich Spaghetti waren, kann itzStats nicht erkennen."},
	{"Stehaufmännchen", "Nach einem fehlgeschlagenen Druck innerhalb von 24 Stunden einen Druck auf demselben Drucker erfolgreich abschließen."},
	{"Weihnachtswichtel", "Zwischen dem 24. und 26. Dezember einen Druck erfolgreich abschließen."},
	{"Frohes Neues", "Am 1. Januar einen Druck erfolgreich abschließen."},
	{"Wahre Liebe", "Denselben erfassten Modellnamen fünfmal erfolgreich drucken."},
	{"Urgestein", "Mindestens 365 Kalendertage nach dem ersten erfassten erfolgreichen Druck wieder einen Druck erfolgreich abschließen."},
	{"Unbelehrbar", "Drei aufeinanderfolgende fehlgeschlagene Drucke mit demselben Modellnamen auf demselben Drucker erfassen."},
	{"Krümelmonster", "Einen erfolgreichen Druck mit weniger als 1 g Filament abschließen."},
	{"Quickie", "Einen Druck in weniger als zehn Minuten erfolgreich abschließen."},
	{"Déjà-vu", "Dasselbe Modell erfolgreich auf drei verschiedenen Druckern drucken."},
	{"Zeitreisender", "Einen Druck im alten Jahr beginnen und im neuen Jahr erfolgreich abschließen."},
	{"Murphy's Law", "Einen Fehldruck nach mindestens drei erfassten Druckstunden erleben."},
	{"Schichtwechsel", "Innerhalb von fünf Minuten nach einem erfolgreichen Druck den nächsten auf demselben Drucker starten."},
	{"Montagsmodell", "Drei Fehldrucke an einem Montag erfassen."},
	{"Schnapszahl", "Einen erfolgreichen Druck mit einer erfassten Druckzeit von einer Stunde und elf Minuten abschließen. Sekunden sind egal."},
	{"Regenbogen", "Zehn verschiedene Filamentfarben an einem Tag erfolgreich verdrucken."},
	{"Schwarzmaler", "Zehn erfolgreiche Drucke hintereinander ausschließlich mit schwarzem Filament."},
	{"Einmal alles", "Mit fünf verschiedenen Materialtypen erfolgreich gedruckt haben."},
	{"Vitamin Itz", "Einen erfolgreichen Druck eines beliebigen Modells von itzdruckt abschließen. Ausschließlich `DesignerUserId == 682904995` prüfen; unabhängig von Titel, Modell-ID oder Profil-ID."},
	{"Stammkunde", "Fünf unterschiedliche Modelle desselben Designers erfolgreich drucken."},
	{"Schwergewicht", "Bei einem erfolgreichen Druck mindestens 500 g Filament verbrauchen."},
	{"Dreigängemenü", "An einem Tag drei verschiedene Materialtypen erfolgreich verdrucken."},
	{"Läuft bei dir", "25 erfolgreiche reguläre Drucke hintereinander abschließen. Fehldrucke und Testdrucke unterbrechen die Serie."},
	{"Glückspilz", "An einem Freitag, dem 13., einen Druck erfolgreich abschließen."},
	{"Happy Birthday", "Am 20. August einen Druck erfolgreich abschließen (Geburtstag von Itz)."},
	{"Bankrott", "Insgesamt mindestens 1 kg geschätzten Filamentverlust durch Fehldrucke erfassen. Pro Fehldruck: Slicer-Sollverbrauch in Gramm × letzter bekannter Druckfortschritt / 100. Nur Fehldrucke mit bekannten plausiblen Werten zählen; keine doppelte Erfassung."},
	{"Die Antwort auf alles", "Einen Druck erfolgreich abschließen, dessen im G-Code hinterlegte geschätzte Gesamtdruckzeit 42 Minuten beträgt (42:00 bis 42:59). Nicht anhand der tatsächlichen Laufzeit prüfen."},
}
var secretQuotes = [][]string{
	{"Andere zählen Schafe. Du zählst Schichten.", "Nachts um drei noch drucken. Ganz normales Verhalten.", "Schlaf ist was für Leute ohne 3D-Drucker.", "Dein Drucker hat offenbar andere Öffnungszeiten als du."},
	{"Drei Drucker gleichzeitig. Gewerbe schon angemeldet?", "Das ist kein Hobbyraum mehr. Das ist ein Produktionsstandort.", "Deine Stromrechnung hat gerade kurz geweint.", "Made in Germany. Direkt aus deinem bescheuerten Hobbyzimmer."},
	{"Vier Farben in einem Druck. Dezent ist anders.", "Dein Drucker hat einen Regenbogen gefressen.", "Hauptsache bunt. Was der Spaß kostet, ignorieren wir einfach.", "Farblehre? Scheiß drauf. Rein damit."},
	{"Italienische Küche beherrscht dein Drucker schon mal.", "Das sollte eigentlich kein Nest werden.", "Herzlichen Glückwunsch zum teuersten Teller Nudeln der Woche.", "Moderne Kunst. Einfach behaupten, das sollte so sein."},
	{"Hinfallen, Druckbett reinigen, weitermachen.", "Na also. Geht doch, du Sack!", "Erst die Katastrophe, dann das Meisterwerk.", "Dein Drucker hat sich entschuldigt. Auf seine Art."},
	{"Selbst an Weihnachten lässt du die Kiste nicht in Ruhe.", "Stille Nacht? Nicht mit deinen Lüftern.", "Der Weihnachtsmann hat Konkurrenz bekommen.", "Bescherung ist, wenn die erste Schicht hält."},
	{"Neues Jahr, dieselbe Filamentsucht.", "Gute Vorsätze? Mehr Drucker zählen auch.", "Andere haben einen Kater. Du hast einen fertigen Druck.", "365 neue Chancen, unnötigen Scheiß zu drucken."},
	{"Du hast wirklich eine sehr innige Beziehung zu diesem Modell.", "Andere sammeln Briefmarken. Du druckst immer wieder dasselbe.", "Wie viele davon brauchst du eigentlich noch?", "Manche Dinge kann man offensichtlich nicht oft genug drucken."},
	{"Ein Jahr dabei und immer noch nicht vernünftig geworden.", "Damals hattest du bestimmt auch noch Platz in der Wohnung.", "Aus einem kleinen Hobby wurde ein logistisches Problem.", "Ein Jahr Plastik, Leidenschaft und fragwürdige Kaufentscheidungen."},
	{"Dreimal gescheitert. Aber diesmal klappt's bestimmt.", "Lernfähigkeit ist offenbar optional.", "Hartnäckigkeit oder Wahnsinn? Die Grenzen verschwimmen.", "Du bist nicht dumm. Du bist nur verdammt optimistisch."},
	{"Dafür hast du den Drucker angemacht? Respekt.", "Selbst die Purge Line wiegt gefühlt mehr.", "Ein Gramm Filament war dir offenbar schon zu viel.", "Das Teil ist fertig. Jetzt musst du es nur noch wiederfinden."},
	{"Kaum angefangen, schon wieder fertig. Keine weiteren Fragen.", "So schnell kann ich nicht mal den Slicer öffnen.", "Kurz und schmerzlos. Kann dein Drucker also doch.", "Hat sich das Einschalten überhaupt gelohnt?"},
	{"Drei Drucker, ein Modell. Kreativitätsbudget aufgebraucht.", "Der dritte Drucker wollte auch mal ran.", "Einmal hätte vermutlich auch gereicht.", "Du hast das mit der Vielfalt irgendwie falsch verstanden."},
	{"Du hast letztes Jahr angefangen. Hat sich gezogen.", "Andere böllern. Dein Drucker schichtet.", "Ein Druck, zwei Jahre. Klingt beeindruckender, als es ist.", "Dein Drucker hatte offenbar keine Betriebsferien."},
	{"Das einzig Stabile an diesem Druck war deine Hoffnung.", "Stundenlang gearbeitet. Direkt für die Tonne.", "Wenigstens war das Filament nicht arbeitslos.", "Und genau deshalb darf man sich nie zu früh freuen."},
	{"Fünf Minuten Pause? Die Gewerkschaft möchte mit dir sprechen.", "Drucker frei? Nicht mit dir.", "Kaum ist das Bett leer, kommt der nächste Blödsinn drauf.", "Feierabend ist nur ein Gerücht."},
	{"Drei Fehldrucke. Und die Woche hat gerade erst angefangen.", "Wenn der Montag ein Filament wäre, wäre er feucht.", "Montag. Selbst dein Drucker hat keinen Bock.", "Du hättest einfach im Bett bleiben sollen."},
	{"Dein Slicer wollte wohl einen ausgeben.", "Endlich mal eine Zahl, über die du dich freuen kannst.", "Dein Drucker hat mehr Timing als du.", "Nicht geplant. Einfach nur schön bescheuert."},
	{"Dein Filamentregal hat Konfetti gemacht.", "Einmal durch die Farbpalette, bitte. Die Rechnung ignorieren wir.", "Dezent ist heute ausgefallen.", "Dein Drucker hat heute mehr Farben gesehen als dein Kleiderschrank."},
	{"Du hast alle Farben gekauft, um dann doch Schwarz zu drucken.", "Dunkelmodus jetzt auch im Filamentregal.", "Schwarz ist keine Phase. Das ist deine gesamte Farbberatung.", "Henry Ford wäre stolz auf dich."},
	{"Du bestellst Filament offenbar nach dem Alphabet.", "Einmal die Speisekarte rauf und runter, bitte.", "Dein Drucker ist Allesfresser. Genau wie du.", "Andere haben einen Weinkeller. Du hast ein Filamentlager."},
	{"Ein Itz-Modell gedruckt. Jetzt bist du offiziell Teil des Problems.", "Du gibst mir Reichweite und ich dir Platzprobleme. Fairer Deal.", "Na endlich. Hat ja gedauert, bis du was Vernünftiges druckst.", "Du hast guten Geschmack. Sag ich jetzt einfach mal ganz unbescheiden."},
	{"Fünf Modelle. Willst du den Designer heiraten oder was?", "Dein Lieblingsdesigner schuldet dir langsam einen Döner.", "Das ist keine Fanliebe mehr. Das grenzt an Stalking.", "Sag mal, ist deine Download-Taste festgeklemmt?"},
	{"Ein halbes Kilo Kunststoff. Was zum Teufel hast du da gedruckt?", "Die Spule hat sämtliche Lebensenergie verloren.", "Bitte sag mir, dass das Ding nicht nur im Schrank verstaubt.", "Das Teil braucht wahrscheinlich einen eigenen Stellplatz."},
	{"Drei Materialien. Heute hat der Extruder richtig einen reingelangt.", "Chefkoch, dein Menü besteht aus geschmolzenem Kunststoff.", "Hat dein Hotend überhaupt noch Platz für Nachtisch?", "Dein Filamentregal ist offenbar als Buffet gedacht."},
	{"25 Drucke ohne Fehlschlag. Hast du heimlich den Druckergott bestochen?", "Geht doch, du Sack! Und jetzt bloß nichts anfassen.", "Selbst dein Drucker ist überrascht, dass du es nicht verkackt hast.", "Bitte einmal kalibrieren. Dein Ego, nicht den Drucker."},
	{"Freitag der 13. und alles hält. Das ist schon fast Hexerei.", "Murphy war heute offenbar im Urlaub.", "Geh einen Lottoschein kaufen. Jetzt sofort.", "Glück gehabt. Dein Druckbett hat den Kalender nicht gelesen."},
	{"Itz hat Geburtstag. Wo bleibt meine verdammte Torte?", "Du hast mir tatsächlich etwas gedruckt. Ich tu einfach so, als wäre es für mich.", "Ein Geschenk hätte es auch getan. Meine Adresse kriegst du trotzdem nicht.", "Herzlichen Glückwunsch an mich. Du bekommst den Pin, ich die Falten."},
	{"Ein Kilo für die Tonne. Deine Müllabfuhr schickt dir bald eine Dankeskarte.", "Du hast gerade eine komplette Rolle Lehrgeld bezahlt.", "Dein Filament hat sich für eine Karriere als Sondermüll entschieden.", "Finanzielle Fehlentscheidungen lassen sich offenbar auch in Schichten aufbauen."},
	{"42 Minuten. Dein Slicer ist philosophisch weiter als du.", "Das Universum hat gesprochen. Bitte nicht neu slicen.", "Pack dein Handtuch ein. Wir sind hier fertig.", "Der Sinn des Lebens steht offenbar im G-Code. Na dann."},
}

// Retired ID 4 remains reserved; existing notification identities never move.
var secretIDs = []int{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31}

func secretAwards(jobs []Job, now time.Time) Category {
	c := Category{Key: "secret", Title: "Geheime Medaillen", Unit: "Pin"}
	for i := range secretDefinitions {
		c.Pins = append(c.Pins, Pin{Goal: float64(secretIDs[i])})
	}
	unlock := func(id int, at int64) {
		i := -1
		for k, v := range secretIDs {
			if v == id {
				i = k
				break
			}
		}
		if i < 0 {
			return
		}
		p := &c.Pins[i]
		if at <= 0 || at > now.Unix() || (p.Date != 0 && p.Date <= at) {
			return
		}
		p.Date, p.Value, p.Name, p.Rule = at, 1, secretDefinitions[i].Name, secretDefinitions[i].Rule
	}
	sortJobs := append([]Job(nil), jobs...)
	sort.SliceStable(sortJobs, func(i, j int) bool { return sortJobs[i].Last < sortJobs[j].Last })
	lastFailure := map[string]int64{}
	modelSuccess := map[string]int{}
	failedRuns := map[string]int{}
	var firstDay int64
	haveFirst := false
	type event struct {
		at, end int64
		serial  string
		start   bool
		id      int
	}
	events := []event{}
	lastSuccess := map[string]int64{}
	modelPrinters := map[string]map[string]bool{}
	mondayFailures := map[int64]int{}
	dayColors := map[int64]map[string]bool{}
	materialTypes := map[string]bool{}
	blackRun := 0
	for i, j := range sortJobs {
		if j.Last <= 0 || j.Last > now.Unix() {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(j.Name))
		if name == "" {
			name = strings.ToLower(strings.TrimSpace(j.File))
		}
		key := j.SN + "\x00" + name
		when := time.Unix(j.Last, 0).In(now.Location())
		// Only fully observed, chronologically consistent timing can earn precision pins.
		timed := !j.Partial && j.Start > 0 && j.Last >= j.Start && j.Seconds > 0 && j.Seconds <= j.Last-j.Start+120 && j.Plausibility != "review" && j.Plausibility != "excluded"
		if j.SN != "" && j.Start > 0 && j.Start <= j.Last && (active(j.State) || j.State == "FINISH" || j.State == "FAILED") {
			if prev := lastSuccess[j.SN]; prev > 0 && j.Start >= prev && j.Start-prev <= 300 {
				unlock(17, j.Start)
			}
			// Consume the immediately preceding successful job exactly once.
			delete(lastSuccess, j.SN)
		}
		if j.State == "FAILED" {
			blackRun = 0
			unlock(5, j.Last)
			if timed && j.Seconds >= 3*3600 {
				unlock(16, j.Last)
			}
			if when.Weekday() == time.Monday {
				d := day(when)
				mondayFailures[d]++
				if mondayFailures[d] >= 3 {
					unlock(18, j.Last)
				}
			}
			if j.SN != "" {
				lastFailure[j.SN] = j.Last
				if name != "" {
					failedRuns[key]++
					if failedRuns[key] >= 3 {
						unlock(11, j.Last)
					}
				}
			}
			continue
		}
		if j.State != "FINISH" {
			continue
		}
		if j.SN != "" {
			lastSuccess[j.SN] = j.Last
		}
		if j.Plausibility != "review" && j.Plausibility != "excluded" {
			grams := 0.0
			knownWeight := len(j.Parts) > 0
			onlyBlack := len(j.Parts) > 0
			for _, part := range j.Parts {
				if part.Grams <= 0 {
					knownWeight = false
				}
				grams += part.Grams
				color := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(part.Color), "#"))
				if len(color) == 8 {
					color = color[:6]
				}
				if color != "000000" || (part.Grams <= 0 && part.Meters <= 0) {
					onlyBlack = false
				}
				typ := strings.ToLower(strings.TrimSpace(part.Type))
				if (part.Grams > 0 || part.Meters > 0) && typ != "" && typ != "g-code" && !strings.Contains(typ, "unbekannt") && !strings.Contains(typ, "gemischt") && typ != "unknown" {
					materialTypes[typ] = true
				}
			}
			if knownWeight && grams > 0 && grams < 1 {
				unlock(12, j.Last)
			}
			if timed && j.Seconds < 600 {
				unlock(13, j.Last)
			}
			if name != "" && name != "druckauftrag" && j.SN != "" {
				if modelPrinters[name] == nil {
					modelPrinters[name] = map[string]bool{}
				}
				modelPrinters[name][j.SN] = true
				if len(modelPrinters[name]) >= 3 {
					unlock(14, j.Last)
				}
			}
			if j.Start > 0 && !j.Partial && time.Unix(j.Start, 0).In(now.Location()).Year() < when.Year() {
				unlock(15, j.Last)
			}
			if timed && j.Seconds/60 == 71 {
				unlock(19, j.Last)
			}
			if onlyBlack {
				blackRun++
			} else {
				blackRun = 0
			}
			if blackRun >= 10 {
				unlock(21, j.Last)
			}
			if len(materialTypes) >= 5 {
				unlock(22, j.Last)
			}
		} else {
			blackRun = 0
		}
		if when.Hour() < 5 {
			unlock(1, j.Last)
		}
		colors := map[string]bool{}
		for _, part := range j.Parts {
			if part.Grams <= 0 && part.Meters <= 0 {
				continue
			}
			color := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(part.Color), "#"))
			if len(color) == 8 {
				color = color[:6]
			}
			if len(color) == 6 {
				if _, err := hex.DecodeString(color); err == nil {
					colors[color] = true
				}
			}
		}
		if len(colors) >= 4 {
			unlock(3, j.Last)
		}
		if j.Plausibility != "review" && j.Plausibility != "excluded" {
			d := day(when)
			if dayColors[d] == nil {
				dayColors[d] = map[string]bool{}
			}
			for color := range colors {
				dayColors[d][color] = true
			}
			if len(dayColors[d]) >= 10 {
				unlock(20, j.Last)
			}
		}
		if f := lastFailure[j.SN]; j.SN != "" && f > 0 && j.Last > f && j.Last-f <= 86400 {
			unlock(6, j.Last)
		}
		if when.Month() == time.December && when.Day() >= 24 && when.Day() <= 26 {
			unlock(7, j.Last)
		}
		if when.Month() == time.January && when.Day() == 1 {
			unlock(8, j.Last)
		}
		if name != "" {
			modelSuccess[name]++
			if modelSuccess[name] >= 5 {
				unlock(9, j.Last)
			}
			delete(failedRuns, key)
		}
		d := day(when)
		if !haveFirst {
			firstDay = d
			haveFirst = true
		}
		if d-firstDay >= 365 {
			unlock(10, j.Last)
		}
		if j.SN != "" && j.Start > 0 && j.Start < j.Last && !j.Partial {
			events = append(events, event{j.Start, j.Last, j.SN, true, i}, event{j.Last, j.Last, j.SN, false, i})
		}
	}
	// Sweep over recorded intervals, treating equal end/start times as non-overlapping.
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].at == events[j].at {
			return !events[i].start && events[j].start
		}
		return events[i].at < events[j].at
	})
	active := map[int]event{}
	for _, e := range events {
		if !e.start {
			delete(active, e.id)
			continue
		}
		active[e.id] = e
		if len(active) < 3 {
			continue
		}
		ends := map[string]int64{}
		for _, a := range active {
			if ends[a.serial] == 0 || a.end < ends[a.serial] {
				ends[a.serial] = a.end
			}
		}
		if len(ends) < 3 {
			continue
		}
		times := make([]int64, 0, len(ends))
		for _, end := range ends {
			times = append(times, end)
		}
		sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
		unlock(2, times[2])
	}
	newSecretAwards(sortJobs, now, unlock)
	return c
}
