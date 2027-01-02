package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"
)

type Notification struct {
	Title, Text string
	At          int64
}
type NotificationState struct {
	stages []Pin // earned in itzStats Online, set by the caller
	MaintenanceNotified map[string]int64
	Seen     map[string]bool
	Events   []Notification
	Reminder ReminderMark
	Resolved string
	LastDay  string
}

var jokes = map[string][]string{
	"streak": {
		"Drei Tage am Stück. Das fängt ja gut an.",
		"Eine Woche gedruckt. Andere haben einen Wochenplan, du hast einen Druckplan.",
		"Zwei Wochen ohne Druckpause. Deine Düse kennt mittlerweile keine Freizeit mehr.",
		"Du brauchst kein neues Hobby. Du brauchst mehr Filament.",
		"Zwei Monate durchgezogen. Deine Familie kennt den Drucker inzwischen besser als dich.",
		"Dreistellig! Aus Hobby wurde offensichtlich eine Lebenseinstellung.",
		"Ein halbes Jahr gedruckt. Der Stromanbieter schickt bald Weihnachtskarten.",
		"Herzlichen Glückwunsch. Du hast offiziell ein Druckproblem.",
		"Zwei Jahre Druckserie. Du bist mittlerweile Inventar im Filamentshop.",
	},
	"distance": {
		"Du hast 1 km Plastik durch die Düse geprügelt. Stabil!",
		"Fünf Runden auf der Laufbahn. Deine Nozzle macht mehr Sport als du.",
		"Andere gehen 5 km joggen. Du druckst sie einfach.",
		"10 Kilometer Filament! Scheiße, das läppert sich.",
		"Fast einen Halbmarathon verdruckt. Ohne einen Meter zu laufen.",
		"Sag mal, ist dein Drucker eigentlich noch versichert?",
		"Du hast sogar einen Kilometer mehr als die ICE-Schnellfahrstrecke von Mannheim nach Stuttgart verdruckt. Du hast doch einen an der Düse.",
		"Von Hamburg nach Berlin fehlen dir nur noch 28 Kilometer. Langsam wäre eine eigene Filamentfabrik wirtschaftlicher.",
		"Tausend Kilometer Filament! Junge, was hast du denn bitte alles gedruckt?",
	},
	"weight": {
		"Eine ganze Spule vernichtet. Möge sie in Frieden ruhen.",
		"Zwei Kilo Plastik. Deine Rechtfertigung dafür hätte ich gerne gehört.",
		"Fünf Kilo Filament. War bestimmt alles absolut notwendig.",
		"Zehn Kilo Plastik. Was zur Hölle druckst du da?",
		"Dein Filamentverbrauch wiegt langsam so viel wie ein Sack Zement.",
		"Andere schleppen Gewichte ins Fitnessstudio. Du bestellst sie online.",
		"Ein Zentner wäre schon viel gewesen. Du hast gleich zwei verdruckt.",
		"Eine Vierteltonne Plastik. Du bist doch nicht ganz dicht.",
		"EINE TONNE! Ab jetzt bist du offiziell Schwerindustrie.",
	},
	"prints": {
		"Dein erster erfasster Druck! Jetzt gibt's kein Zurück mehr.",
		"Zehn Drucke. Bestimmt alles Dinge, die du dringend gebraucht hast.",
		"50 Drucke erfolgreich. Wo stellst du den ganzen Kram eigentlich hin?",
		"100 Drucke geschafft. Wie viele davon waren eigentlich sinnvoll?",
		"250 Drucke. IKEA könnte langsam nervös werden.",
		"500 erfolgreiche Drucke. Dein Drucker ist jetzt offiziell Familienmitglied.",
		"Tausend Drucke! Hast du eigentlich noch Platz in der Wohnung?",
		"5.000 Drucke. Das nennt man wohl industrielle Eskalation.",
		"Scheiß auf Hobby. Du bist eine Produktionsstätte.",
	},
	"time": {
		"Ein ganzer Tag Druckzeit. Und du dachtest, Netflix wäre dein größter Zeitfresser.",
		"100 Stunden gedruckt. Deine Nozzle macht keine Überstunden. Sie lebt davon.",
		"250 Stunden. Dein Drucker sollte langsam Urlaub beantragen.",
		"Über 20 Tage reine Druckzeit. Junge, Junge.",
		"Dein Drucker hat mehr gearbeitet als mancher Mensch.",
		"Über 104 Tage Druckzeit. Der Lüfter ist mittlerweile dein Lieblingsgeräusch.",
		"Mehr als 208 Tage gedruckt. Dein Drucker hätte eine Gehaltserhöhung verdient.",
		"Über ein Jahr reine Druckzeit. Das Ding hat keine Hobbys mehr.",
		"Dein Drucker hat zusammengerechnet fast sechs Jahre gearbeitet. Schick ihn in Rente, du Monster.",
	},
	"marathon": {
		"Sechs Stunden für einen einzigen Druck. Geduld scheint dein Ding zu sein.",
		"Zwölf Stunden. Na hoffentlich war die Platte sauber.",
		"Ein ganzer Tag für ein einziges Modell. Scheiße, muss das geil sein.",
		"Anderthalb Tage. Hast du zwischendurch auch mal geschlafen?",
		"Zwei Tage durchgedruckt. Hoffentlich hält die Betthaftung.",
		"Drei Tage. Ein Druck. Unendliches Vertrauen in eine dünne Schicht Filament.",
		"Vier Tage?! Ich hätte nach 30 Minuten schon fünfmal die Kamera gecheckt.",
		"Fünf Tage für ein Modell. Das muss entweder riesig oder komplett bescheuert sein.",
		"Eine ganze Woche für EINEN Druck. Respekt. Du Wahnsinniger.",
	},
}

// Buddy knows one tone. Stored choices of earlier versions and older clients all end up here.
func validTone(string) string { return "frech" }
func awardText(g Category, i int) string {
	p := g.Pins[i]
 if g.Key=="monthly"{return monthlyQuotes[i][0]}
	if g.Key == "stage" {
		return stageQuote(p)
	}
	if g.Key == "special" {
		return specialQuote(p)
	}
	if g.Key == "secret" {
		return secretQuotes[i][rand.Intn(len(secretQuotes[i]))]
	}
	msg := fmt.Sprintf("%g %s erreicht. Deine Auszeichnung wurde freigeschaltet.", p.Goal, g.Unit)
	if j := jokes[g.Key]; i < len(j) {
		variants := append([]string{j[i]}, extraStoryQuotes[g.Key][i]...)
		msg = variants[rand.Intn(len(variants))]
	}
	return msg
}
func stageQuote(p Pin) string { return p.Name + ". Du hast mitgedruckt." }
func pickText(ss ...string) string { return ss[rand.Intn(len(ss))] }
func successfulOn(jobs []Job, t time.Time) bool {
 jobs=awardJobs(jobs,t)
	for _, j := range jobs {
		if j.State == "FINISH" && j.Last > 0 && j.Last <= t.Unix() && day(time.Unix(j.Last, 0).In(t.Location())) == day(t) {
			return true
		}
	}
	return false
}
func (s *NotificationState) advance(jobs []Job, t time.Time, p ReminderPrefs, initial bool) []Notification {
	if s.Seen == nil {
		s.Seen = map[string]bool{}
	}
	fresh := []Notification{}
	// Annual and lifetime achievements crossed together generate one message, but both are marked.
	type crossing struct {
		g      Category
		i      int
		scopes []string
	}
	found := map[string]crossing{}
	order := []string{}
	for _, c := range withStages(collections(jobs, t), s.stages) {
		for _, g := range c.Categories {
			for i, pin := range g.Pins {
				if pin.Date == 0 {
					continue
				}
				key := fmt.Sprintf("%d/%s/%g", c.Year, g.Key, pin.Goal)
				if s.Seen[key] {
					continue
				}
				s.Seen[key] = true
				if initial || (g.Key == "secret" && pin.Goal < 12 && pin.Date < t.Add(-24*time.Hour).Unix()) {
					continue
				}
				group := fmt.Sprintf("%s/%g", g.Key, pin.Goal)
				v, ok := found[group]
				if !ok {
					v = crossing{g: g, i: i}
					order = append(order, group)
				}
				scope := "Lebenswerk"
				if c.Year == -2027 {scope="2027"} else if c.Year != 0 {
					scope = fmt.Sprint(c.Year)
				}
				v.scopes = append(v.scopes, scope)
				found[group] = v
			}
		}
	}
	// New hidden pins that were earned long ago arrive in one message instead of a flood.
	older := 0
	for _, k := range order {
		if v := found[k]; v.g.Key == "secret" && v.g.Pins[v.i].Goal >= 32 && v.g.Pins[v.i].Date < t.Add(-24*time.Hour).Unix() {
			older++
		}
	}
	if older > 3 {
		fresh = append(fresh, Notification{"Neue geheime Medaillen", fmt.Sprintf("%d geheime Medaillen hattest du dir mit früheren Drucken längst verdient. Sie liegen jetzt in deiner Vitrine.", older), t.Unix()})
	}
	for _, k := range order {
		v := found[k]
		pin := v.g.Pins[v.i]
		if v.g.Key=="monthly"{fresh=append(fresh,Notification{"Monatliche Herausforderung · "+pin.Name+" (2027)",awardText(v.g,v.i),t.Unix()});continue}
		if v.g.Key == "special" {
			fresh = append(fresh, Notification{"Besondere Auszeichnung · " + pin.Name, awardText(v.g, v.i), t.Unix()})
			continue
		}
		if v.g.Key == "secret" && pin.Goal >= 32 && older > 3 && pin.Date < t.Add(-24*time.Hour).Unix() {
			continue
		}
		if v.g.Key == "secret" && aprilFool(pin, t) {
			fresh = append(fresh, Notification{aprilTitle, aprilText, t.Unix()})
			continue
		}
		if v.g.Key == "secret" && lostMedal(pin, t) {
			fresh = append(fresh, Notification{lostTitle, lostText, t.Unix()})
			continue
		}
		if v.g.Key == "secret" {
			fresh = append(fresh, Notification{"Geheime Medaille · " + pin.Name + " (Lebenswerk)", awardText(v.g,v.i), t.Unix()})
			continue
		}
		fresh = append(fresh, Notification{fmt.Sprintf("%s · %g %s (%s)", v.g.Title, pin.Goal, v.g.Unit, strings.Join(v.scopes, " / ")), awardText(v.g, v.i), t.Unix()})
	}
	if p.Enabled&&t.Year()==2027{key:=fmt.Sprintf("monthly-start/2027/%02d",t.Month());if !s.Seen[key]{s.Seen[key]=true;d:=monthlyDefinitions[int(t.Month())-1];fresh=append(fresh,Notification{"Neue Monatsherausforderung · "+d.Name,d.Rule,t.Unix()})}}
	if p.Enabled {
		fresh = append(fresh, s.festiveInfos(t, fresh)...)
	}
	today := t.Format("2006-01-02")
	yesterday := t.AddDate(0, 0, -1).Format("2006-01-02")
	if p.Enabled && !initial && s.Reminder.Day != "" && s.Resolved != s.Reminder.Day {
		mark := s.Reminder.Day
		if mark == today && successfulOn(jobs, t) {
			msg := pickText("Serie gerettet. Jetzt kannst du beruhigt schlafen.", "Na also. Geht doch!", "Das war knapp, du Sack! 🔥")
			fresh = append(fresh, Notification{"Serie gerettet!", msg, t.Unix()})
			s.Resolved = mark
		} else if mark != today {
			s.Resolved = mark
		}
	}
	// Detect a missed day even if no warning was needed (a scheduled print could fail).
	// Limit to a recently observed day, never replay ancient missed streaks.
	yEnd := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).Add(-time.Second)
	if p.Enabled && !initial && s.LastDay == yesterday && !successfulOn(jobs, yEnd) && successfulOn(jobs, yEnd.AddDate(0, 0, -1)) {
		msg := pickText("Tja. Scheiße gelaufen. Heute starten wir neu.", "Deine Druckserie ist gerissen. Wenigstens war's kein Filament.", "Hinfallen, Druckbett reinigen, weitermachen.")
		fresh = append(fresh, Notification{"Druckserie unterbrochen", msg, t.Unix()})
	}
	s.LastDay = today
	if !initial {
		slot := reminderSlot(jobs, t, p)
		if slot > 0 && (s.Reminder.Day != today || slot > s.Reminder.Slot) {
			prefix := pickText("Na, heute noch nichts gedruckt? Was ist denn mit dir los?", "Dein Drucker schaut schon ganz traurig.")
			if slot == 2 {
				prefix = pickText("Junge, deine Druckserie hängt am seidenen Filament!", "Jetzt aber zackig!")
			}
			msg := prefix + " " + reminderText(jobs, t)
			fresh = append(fresh, Notification{"Deine Druckserie", msg, t.Unix()})
			s.Reminder = ReminderMark{today, slot}
		}
	}
	s.Events = append(fresh, s.Events...)
	if len(s.Events) > 150 {
		s.Events = s.Events[:150]
	}
	return fresh
}
func notificationLog() []Notification {
	log := []Notification{}
	for _, s := range rows[NotificationState]("notificationState") {
		log = append(log, s.Events...)
	}
	sort.SliceStable(log, func(i, j int) bool { return log[i].At > log[j].At })
	return log
}

// The state is based on successful print completion on the local calendar day.
func streakStatus(cur int, jobs []Job, t time.Time) string {
	if successfulOn(jobs, t) {
		return "done"
	}
	if cur > 0 {
		return "pending"
	}
	return "lost"
}

// Preview only: this text is not an achievement, reminder or persisted event.
func buddyTestText(string) string {
	return "Na, läuft doch! Dein kleiner Druck-Buddy meldet sich zum Dienst."
}
