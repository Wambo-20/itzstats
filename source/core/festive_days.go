package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// Festive days: when they are, what Buddy tells about them and which hidden pins belong to them.
// Feasts of the lunar calendars come from tables until 2035. Later years need new rows, a missing
// year only means that the day is not noticed.

// month*100+day for each year from festiveFirst on.
const festiveFirst = 2025

var festiveTables = map[int][]int{
	43: {129, 217, 206, 126, 213, 203, 123, 211, 131, 219, 208},            // Chinese New Year
	44: {301, 218, 208, 128, 116, 105, 1215, 1204, 1123, 1112, 1101},       // first day of Ramadan
	45: {330, 320, 309, 226, 214, 204, 124, 114, 102, 1212, 1201},          // Eid al-Fitr
	46: {606, 527, 516, 505, 424, 413, 402, 322, 311, 301, 218},            // Eid al-Adha
	47: {1020, 1108, 1029, 1017, 1105, 1026, 1114, 1102, 1022, 1110, 1030}, // Diwali
	48: {314, 304, 323, 311, 301, 320, 309, 327, 316, 305, 324},            // Holi
	49: {1215, 1205, 1225, 1213, 1202, 1221, 1210, 1128, 1217, 1207, 1226}, // first day of Hanukkah
	50: {923, 912, 1002, 921, 910, 928, 918, 906, 924, 914, 1004},          // Rosh Hashanah
	51: {413, 402, 422, 411, 331, 418, 408, 327, 414, 404, 424},            // first day of Passover
	52: {512, 531, 520, 509, 527, 516, 604, 523, 513, 601, 522},            // Vesak
	53: {321, 321, 321, 320, 320, 321, 321, 320, 320, 321, 321},            // Nowruz
}

// Two feasts fall into the same year twice because the lunar year is shorter.
var festiveSecond = map[int]map[int]int{44: {2030: 1226}, 45: {2033: 1223}}

// Days of the year that never move.
var festiveFixed = map[int]int{32: 106, 34: 214, 37: 501, 39: 920, 40: 1003, 41: 1031, 42: 1206, 56: 317, 57: 401, 60: 919, 61: 422, 62: 808, 63: 826, 64: 1001, 65: 314, 66: 1203, 68: 1231}

// Days before and after the date on which the pin can be earned as well: Islamic feasts depend on the
// sighting of the moon, Jewish feasts begin on the evening before, Nowruz depends on the time zone.
var festiveSpan = map[int][2]int{44: {1, 1}, 45: {1, 1}, 46: {1, 1}, 49: {1, 0}, 50: {1, 0}, 51: {1, 0}}

func civil(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// easterSunday uses the Gregorian computus, orthodoxEaster the Julian one moved to today's calendar.
func easterSunday(y int) time.Time {
	a, b, c := y%19, y/100, y%100
	h := (19*a + b - b/4 - (b-(b+8)/25+1)/3 + 15) % 30
	l := (32 + 2*(b%4) + 2*(c/4) - h - c%4) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return civil(y, time.Month(n/31), n%31+1)
}
func orthodoxEaster(y int) time.Time {
	d := (19*(y%19) + 15) % 30
	e := (2*(y%4) + 4*(y%7) - d + 34) % 7
	n := d + e + 114
	return civil(y, time.Month(n/31), n%31+1).AddDate(0, 0, y/100-y/400-2)
}

// nthWeekday returns the n-th given weekday of a month.
func nthWeekday(y int, m time.Month, w time.Weekday, n int) time.Time {
	first := civil(y, m, 1)
	return first.AddDate(0, 0, (int(w)-int(first.Weekday())+7)%7+7*(n-1))
}

// festiveDates lists the days of one festive pin in a year, normally exactly one.
func festiveDates(id, y int) []time.Time {
	day := func(md int) time.Time { return civil(y, time.Month(md/100), md%100) }
	if md := festiveFixed[id]; md > 0 {
		return []time.Time{day(md)}
	}
	if t := festiveTables[id]; t != nil {
		if y < festiveFirst || y-festiveFirst >= len(t) {
			return nil
		}
		out := []time.Time{day(t[y-festiveFirst])}
		if md := festiveSecond[id][y]; md > 0 {
			out = append(out, day(md))
		}
		return out
	}
	easter := easterSunday(y)
	switch id {
	case 33: // Rosenmontag
		return []time.Time{easter.AddDate(0, 0, -48)}
	case 35: // Karfreitag
		return []time.Time{easter.AddDate(0, 0, -2)}
	case 36:
		return []time.Time{easter}
	case 38: // Pfingstsonntag
		return []time.Time{easter.AddDate(0, 0, 49)}
	case 54:
		return []time.Time{orthodoxEaster(y)}
	case 55: // Thanksgiving
		return []time.Time{nthWeekday(y, time.November, time.Thursday, 4)}
	case 58: // Muttertag
		return []time.Time{nthWeekday(y, time.May, time.Sunday, 2)}
	case 59: // Christi Himmelfahrt
		return []time.Time{easter.AddDate(0, 0, 39)}
	case 67: // Black Friday
		return []time.Time{nthWeekday(y, time.November, time.Thursday, 4).AddDate(0, 0, 1)}
	}
	return nil
}

// festiveOn lists the festive pins that can be earned on this local calendar day.
func festiveOn(when time.Time) []int {
	today, out := civil(when.Year(), when.Month(), when.Day()), []int{}
	for id := 32; id <= 68; id++ {
		span := festiveSpan[id]
		if id == 53 { // 20 and 21 March, whatever the exact moment of spring is
			if when.Month() == time.March && (when.Day() == 20 || when.Day() == 21) {
				out = append(out, id)
			}
			continue
		}
		for _, d := range festiveDates(id, when.Year()) {
			if !today.Before(d.AddDate(0, 0, -span[0])) && !today.After(d.AddDate(0, 0, span[1])) {
				out = append(out, id)
				break
			}
		}
	}
	return out
}

// festiveInfoOn lists the occasions Buddy talks about on this day, feasts that begin in the evening on their eve.
func festiveInfoOn(when time.Time) []int {
	today, out := civil(when.Year(), when.Month(), when.Day()), []int{}
	for id := 32; id <= 68; id++ {
		for _, d := range festiveDates(id, when.Year()) {
			if id >= 49 && id <= 51 {
				d = d.AddDate(0, 0, -1)
			}
			if d.Equal(today) {
				out = append(out, id)
			}
		}
	}
	return out
}

// festiveAwards checks the festive pins and the hard ones from ID 69 on. Only prints finished since the
// day they were introduced count, older ones neither earn a pin nor move a counter.
func festiveAwards(jobs []Job, t time.Time, unlock func(int, int64)) {
	start := time.Date(2027, 1, 2, 0, 0, 0, 0, t.Location()).Unix()
	run, hours := 0, map[int]bool{}
	nights, colors, seen := map[int64]bool{}, map[string]bool{}, map[string]bool{}
	fails, models := map[string]int{}, map[string]int{}
	perDay := map[string]int{}
	lastUse, rested := map[string]int64{}, map[string]bool{}
	for _, j := range jobs {
		if j.Last < start || j.Last > t.Unix() || j.Plausibility == "excluded" {
			continue
		}
		if j.ID != "" {
			if seen[j.ID] {
				continue
			}
			seen[j.ID] = true
		}
		if j.State != "FINISH" && j.State != "FAILED" {
			continue
		}
		model := challengeModel(j)
		if j.SN != "" {
			begin := j.Start
			if begin <= 0 || begin > j.Last {
				begin = j.Last
			}
			if p := lastUse[j.SN]; p > 0 && begin-p >= 90*86400 {
				rested[j.SN] = true
			}
			lastUse[j.SN] = j.Last
		}
		if j.State == "FAILED" {
			run = 0
			if model != "" {
				fails[model]++
			}
			if observedTime(j) && j.Seconds >= 10*3600 && max(j.Progress, j.LossProgress) >= 95 {
				unlock(69, j.Last)
			}
			continue
		}
		when := time.Unix(j.Last, 0).In(t.Location())
		for _, id := range festiveOn(when) {
			unlock(id, j.Last)
		}
		if when.Month() == time.February && when.Day() == 29 {
			unlock(81, j.Last)
		}
		if model != "" {
			if fails[model] >= 5 {
				unlock(70, j.Last)
			}
			fails[model] = 0
			if models[model]++; models[model] >= 50 {
				unlock(79, j.Last)
			}
		}
		if when.Hour() < 5 {
			if nights[day(when)] = true; len(nights) >= 30 {
				unlock(71, j.Last)
			}
		}
		if hours[when.Hour()] = true; len(hours) == 24 {
			unlock(72, j.Last)
		}
		if when.Hour() == 0 && when.Minute() == 0 {
			unlock(74, j.Last)
		}
		if j.PersonalLabel == "test" {
			run = 0
		} else if run++; run >= 100 {
			unlock(75, j.Last)
		}
		if j.SN != "" {
			key := fmt.Sprint(day(when), "/", j.SN)
			if perDay[key]++; perDay[key] >= 20 {
				unlock(76, j.Last)
			}
			if rested[j.SN] {
				unlock(80, j.Last)
			}
			rested[j.SN] = false
		}
		if !reliableMaterial(j) {
			continue
		}
		grams := knownGrams(j)
		if grams >= 99.95 && grams < 100.05 {
			unlock(73, j.Last)
		}
		if grams >= 1000 {
			unlock(77, j.Last)
		}
		for _, part := range j.Parts {
			if c := usableColor(part); c != "" {
				colors[c] = true
			}
		}
		if len(colors) >= 50 {
			unlock(78, j.Last)
		}
	}
}

// The prank of 1 April: the message claims that everything was unlocked, its link leads to the pin.
const aprilTitle = "Danke für deine Treue!"
const aprilText = "Weil du schon so lange dabei bist, hat itzStats dir gerade alle Medaillen freigeschaltet. Einfach so. Schau gleich mal rein!"

// aprilFool reports whether the pin was earned on the running 1 April, otherwise it is an ordinary one.
func aprilFool(pin Pin, t time.Time) bool {
	at := time.Unix(pin.Date, 0).In(t.Location())
	return pin.Goal == 57 && t.Month() == time.April && t.Day() == 1 && day(at) == day(t)
}

// festiveInfos tells about today's occasions once a year, from nine in the morning on. On 1 April the
// explanation would spoil the prank: it waits half an hour after it, or until six if nothing was printed.
func (s *NotificationState) festiveInfos(t time.Time, fresh []Notification) []Notification {
	out := []Notification{}
	for _, id := range festiveInfoOn(t) {
		key := fmt.Sprintf("info/%d/%s", id, t.Format("2006-01-02"))
		if s.Seen[key] || t.Hour() < 9 {
			continue
		}
		if id == 57 {
			ready := t.Hour() >= 18
			for _, n := range append(append([]Notification{}, fresh...), s.Events...) {
				if n.Title == aprilTitle && day(time.Unix(n.At, 0).In(t.Location())) == day(t) {
					ready = t.Unix()-n.At >= 1800
				}
			}
			if !ready {
				continue
			}
		}
		s.Seen[key] = true
		info := festiveInfo[id]
		out = append(out, Notification{info.Title, info.Texts[rand.Intn(len(info.Texts))], t.Unix()})
	}
	return out
}

type festiveTopic struct {
	Title string
	Texts []string
}

// festiveTalk gives the page all texts of today's occasions, so that Buddy can tell the others during the day.
// It starts with the message itself and therefore keeps its waiting time, also the one on 1 April.
func festiveTalk(t time.Time) []festiveTopic {
	out, told := []festiveTopic{}, map[string]bool{}
	ids := festiveInfoOn(t)
	if len(ids) == 0 {
		return out
	}
	for _, n := range notificationLog() {
		if day(time.Unix(n.At, 0).In(t.Location())) == day(t) {
			told[n.Title] = true
		}
	}
	for _, id := range ids {
		if info := festiveInfo[id]; told[info.Title] {
			out = append(out, festiveTopic{info.Title, info.Texts})
		}
	}
	return out
}
func festiveTitle(title string) bool { return strings.HasPrefix(title, "Heute") }

// Written by Christopher. Shown on the day itself, whether someone prints or not, and never mentions a pin.
var festiveInfo = map[int]struct {
	Title string
	Texts []string
}{
	32: {"Heute: Heilige Drei Könige", []string{
		"Caspar, Melchior und Balthasar brachten der Überlieferung nach Gold, Weihrauch und Myrrhe. Ein Gutschein für Filament war offenbar nicht im Budget.",
		"Am Dreikönigstag ziehen Sternsinger von Haus zu Haus und sammeln Spenden für Kinder in Not. Deine nächste Druckeranschaffung fällt übrigens nicht darunter.",
		"Die Buchstaben C+M+B über vielen Haustüren stehen für den lateinischen Haussegen „Christus mansionem benedicat“. Ob das auch gegen Warping hilft, ist nicht überliefert.",
		"Die Heiligen Drei Könige folgten einem Stern bis nach Bethlehem. Du würdest vermutlich schon beim Ausrichten der ersten Schicht verzweifeln.",
	}},
	33: {"Heute: Rosenmontag", []string{
		"Karneval entstand als ausgelassene Festzeit vor der christlichen Fastenzeit. Auf Filament zu verzichten wäre für dich vermutlich die härteste Form der Buße.",
		"Im Rheinland beginnt die fünfte Jahreszeit traditionell am 11.11. um 11:11 Uhr. Bei deinem Drucker herrscht das ganze Jahr über närrisches Treiben.",
		"Rosenmontag gehört zu den Höhepunkten des rheinischen Karnevals. Heute fällt es wenigstens nicht auf, wenn du dich zum Affen machst.",
		"Ob Karneval, Fasching oder Fastnacht, die regionalen Traditionen unterscheiden sich. Über Sinn und Zweck deiner gedruckten Sammlung herrscht dagegen bundesweit Ratlosigkeit.",
	}},
	34: {"Heute: Valentinstag", []string{
		"Der Valentinstag geht auf die Verehrung des heiligen Valentin zurück. Dein Schutzpatron müsste eigentlich der heilige Rabattcode sein.",
		"Blumen und Liebesbriefe gehören seit Langem zu den Traditionen des Valentinstags. Eine Versandbestätigung von Bambu Lab zählt nicht dazu.",
		"Der heilige Valentin gilt als Schutzpatron der Liebenden. Ob er auch für Menschen mit einer emotionalen Bindung zu Heizbetten zuständig ist, bleibt ungeklärt.",
		"Am Valentinstag geht es um Zuneigung und Aufmerksamkeit. Vielleicht schenkst du heute mal jemandem so viel Aufmerksamkeit wie deiner Druckerkamera.",
	}},
	35: {"Heute: Karfreitag", []string{
		"Am Karfreitag erinnern Christen an die Kreuzigung Jesu. Der Tag steht im Zeichen der Stille und Besinnung. Dein Lüfter auf 100 Prozent hat das Konzept noch nicht verstanden.",
		"Karfreitag gehört in Deutschland zu den stillen Feiertagen. Ausgerechnet heute hat dein Drucker beschlossen, ein Flugzeug zu imitieren.",
		"Das Wort „Kar“ steht für Trauer und Klage. Beides kennst du bereits aus deiner Druckerhistorie.",
		"Karfreitag ist ein wichtiger Bestandteil der christlichen Karwoche. Eine gute Gelegenheit, auch mal über deine Slicerentscheidungen nachzudenken.",
	}},
	36: {"Heute: Ostersonntag", []string{
		"Das Ei symbolisiert zu Ostern neues Leben und die Auferstehung. Vielleicht wird ja auch dein seit Monaten defekter Zweitdrucker irgendwann wieder auferstehen.",
		"Ostern ist das zentrale Fest der christlichen Auferstehungsfeier. Dein letzter Fehldruck dürfte allerdings endgültig hinüber sein.",
		"Hasen gelten seit Jahrhunderten als Symbol für Fruchtbarkeit und neues Leben. Das erklärt eventuell, warum sich deine Filamentrollen so rasant vermehren.",
		"Das Verstecken von Ostereiern ist ein beliebter Osterbrauch. Deine Filamentrechnungen versteckst du dagegen ganzjährig.",
	}},
	37: {"Heute: Tag der Arbeit", []string{
		"Der 1. Mai steht weltweit für die Rechte der Arbeitnehmer. Dein Drucker wartet übrigens noch immer auf seinen ersten Urlaubstag.",
		"Die internationale Arbeiterbewegung setzte sich einst für den Achtstundentag ein. Dein Drucker hat gestern 26 Stunden am Stück gearbeitet. Gewerkschaft ist schon informiert.",
		"Der Tag der Arbeit erinnert an den Kampf für bessere Arbeitsbedingungen. Fang doch mal mit der Reinigung deiner Druckkammer an.",
		"Am 1. Mai machen viele Menschen auf faire Arbeitsbedingungen aufmerksam. Dein Drucker arbeitet ohne Gehalt, Urlaub und Aussicht auf Rente. Sympathischer Arbeitgeber bist du.",
	}},
	38: {"Heute: Pfingstsonntag", []string{
		"Pfingsten erinnert an die Sendung des Heiligen Geistes und gilt als Geburtsfest der Kirche. Eine göttliche Eingebung wäre bei deinen Druckeinstellungen durchaus hilfreich.",
		"Der Name Pfingsten geht auf das griechische Wort für den fünfzigsten Tag zurück. So lange steht dein letztes Projekt ungefähr schon auf der To-do-Liste.",
		"Feuerzungen symbolisieren in der Pfingstgeschichte den Heiligen Geist. Bei deinem Drucker wäre Feuer allerdings ein ausgesprochen schlechtes Zeichen.",
		"Die Pfingstgeschichte erzählt davon, wie Menschen unterschiedlicher Sprachen einander verstehen konnten. Dein Drucker und dein WLAN wären schon mal ein Anfang.",
	}},
	39: {"Heute: Weltkindertag", []string{
		"Der Weltkindertag macht auf die Rechte und Bedürfnisse von Kindern aufmerksam. Dein inneres Kind hat inzwischen eine eigene Druckerfarm.",
		"Die Vereinten Nationen regten bereits 1954 einen weltweiten Kindertag an. Damals konnte noch niemand ahnen, dass Erwachsene irgendwann stundenlang Plastikenten drucken.",
		"In Deutschland wird der Weltkindertag am 20. September gefeiert. Für deine Spielzeugsammlung müsste man vermutlich einen eigenen Feiertag einführen.",
		"Kinder haben ein Recht auf Spiel und Freizeit. Du hast daraus ein erstaunlich teures Hobby gemacht.",
	}},
	40: {"Heute: Tag der Deutschen Einheit", []string{
		"Am 3. Oktober 1990 wurde Deutschland wiedervereinigt. Historisch betrachtet eine ziemlich erfolgreiche Verbindung. Bei deinen Steckverbindungen ist noch Luft nach oben.",
		"Der Tag der Deutschen Einheit erinnert an das Ende der deutschen Teilung. Deine gedruckten Bauteile passen dagegen immer noch nicht zusammen.",
		"Seit 1990 ist der 3. Oktober der deutsche Nationalfeiertag. Ein guter Tag, um sich auch mal mit der eigenen Druckerentscheidung zu versöhnen.",
		"Zur Wiedervereinigung läutete in Berlin die Freiheitsglocke. Bei dir ertönt lediglich das Geräusch einer Düse, die über hochgezogene Druckecken kratzt.",
	}},
	41: {"Heute: Halloween", []string{
		"Der Name Halloween leitet sich vom englischen Vorabend des Allerheiligenfestes ab. Für einen ordentlichen Schrecken reicht bei dir allerdings schon die Druckerhistorie.",
		"Halloween hat unter anderem Wurzeln im keltischen Samhain und in christlichen Bräuchen. Dein Kabelmanagement sieht ebenfalls nach einem uralten Ritual aus.",
		"In Irland wurden früher Rüben statt Kürbisse zu gruseligen Laternen geschnitzt. Heute braucht man dafür offenbar einen 800-Euro-Drucker.",
		"Ausgehöhlte Kürbisse sollten nach alter Überlieferung unheimliche Gestalten fernhalten. Stell einen neben deinen Drucker. Vielleicht hilft er gegen Spaghetti.",
	}},
	42: {"Heute: Nikolaus", []string{
		"Der heilige Nikolaus von Myra wurde für seine Großzügigkeit bekannt. Du könntest dir daran ein Beispiel nehmen und deinem Drucker eine neue Düse gönnen.",
		"In der Nacht zum Nikolaustag werden traditionell Kinderstiefel mit kleinen Geschenken gefüllt. Eine Kilogrammrolle PETG passt da erstaunlich schlecht rein.",
		"Um den heiligen Nikolaus ranken sich zahlreiche Wundergeschichten. Dein letzter erfolgreicher TPU-Druck gehört vermutlich auch dazu.",
		"Am Nikolaustag werden in vielen Familien Geschenke verteilt. Bei deiner Bestellung von letzter Woche hat der Nikolaus allerdings ordentlich Versandkosten berechnet.",
	}},
	43: {"Heute: Chinesisches Neujahr", []string{
		"Heute beginnt das chinesische Neujahr nach dem traditionellen Mond-Sonnen-Kalender. Dein Flexi-Drache hat also tatsächlich mal einen kulturellen Hintergrund.",
		"Das Frühlingsfest gehört zu den wichtigsten Festen in China. Rot steht dabei für Glück und Wohlstand. Dein Kontostand sieht auch schon rot aus.",
		"Zum chinesischen Neujahr werden häufig rote Umschläge mit Geld verschenkt. Bei dir müsste man das Geld direkt an den Filamenthändler weiterleiten.",
		"Das gemeinsame Familienessen gehört zu den wichtigsten Traditionen des chinesischen Neujahrsfestes. Vielleicht verlässt du zur Feier des Tages auch mal deinen Druckerraum.",
	}},
	44: {"Heute beginnt der Ramadan", []string{
		"Der Ramadan ist der neunte Monat des islamischen Kalenders und steht für Besinnung, Selbstdisziplin und Gemeinschaft. Selbstdisziplin wäre übrigens auch beim nächsten Filamentangebot angebracht.",
		"Während des Ramadan fasten viele Muslime von der Morgendämmerung bis zum Sonnenuntergang. Du könntest zumindest mal auf den nächsten unnötigen Onlineeinkauf verzichten.",
		"Das gemeinsame Fastenbrechen am Abend wird Iftar genannt. Gemeinschaft ist wichtig. Auch außerhalb deines Discord-Servers.",
		"Wohltätigkeit und gegenseitige Unterstützung spielen im Ramadan eine wichtige Rolle. Vielleicht verteilst du mal ein paar von den 200 Dingen, die du angeblich unbedingt drucken musstest.",
	}},
	45: {"Heute: Eid al-Fitr", []string{
		"Eid al-Fitr markiert das Ende des Ramadan und wird mit Familie, Gebeten und gemeinsamen Mahlzeiten gefeiert. Du darfst deinen Druckerraum dafür auch ohne Aufsicht verlassen.",
		"Das Fest des Fastenbrechens wird hierzulande häufig Zuckerfest genannt. Süßigkeiten wären zur Abwechslung mal Verbrauchsmaterial, das keine Kalibrierung benötigt.",
		"Eid al-Fitr beginnt mit dem islamischen Monat Schawwal. Dein persönlicher Kalender besteht offenbar nur aus Druckaufträgen und Lieferterminen.",
		"Zu Eid al-Fitr wünschen sich viele Menschen mit „Eid Mubarak“ ein gesegnetes Fest. Deinem Drucker wünsche ich zusätzlich ein gesegnetes Heizbett.",
	}},
	46: {"Heute: Eid al-Adha", []string{
		"Eid al-Adha erinnert an den Glauben und das Gottvertrauen des Propheten Ibrahim. Dein Vertrauen in die automatische Kalibrierung ist ebenfalls bemerkenswert.",
		"Beim islamischen Opferfest spielt das Teilen mit Bedürftigen eine zentrale Rolle. Deine drei Schubladen voller gedruckter Schlüsselanhänger könnten dabei durchaus hilfreich sein.",
		"Eid al-Adha fällt in die Zeit der Pilgerfahrt nach Mekka. Deine längste Pilgerreise führt vermutlich vom Drucker zum Paketshop.",
		"Das Opferfest steht unter anderem für Mitgefühl und Solidarität. Vielleicht zeigst du heute auch mal Mitgefühl mit deinem vollkommen überarbeiteten Drucker.",
	}},
	47: {"Heute: Diwali", []string{
		"Diwali ist das Lichterfest und symbolisiert den Sieg des Lichts über die Dunkelheit. Deine vier Meter RGB-Beleuchtung sind trotzdem etwas übertrieben.",
		"Der Name Diwali geht auf ein Sanskritwort zurück, das eine Reihe von Lichtern bezeichnet. Bei dir wäre es eher eine Reihe von blinkenden Fehlermeldungen.",
		"Zum Diwali-Fest werden vielerorts Häuser gereinigt und mit Lichtern geschmückt. Den ersten Teil hast du bei deinem Drucker offensichtlich übersprungen.",
		"Diwali wird von Hindus, Jains und Sikhs mit unterschiedlichen religiösen Bedeutungen gefeiert. Dein leuchtendes Gehäuse ist hingegen nur eine ausgesprochen teure Dekoration.",
	}},
	48: {"Heute: Holi", []string{
		"Das indische Frühlingsfest Holi steht für den Sieg des Guten über das Böse und ist für seine bunten Farbpulver bekannt. Bei deinem Filamentlager dachte ich kurz, das Fest findet ganzjährig statt.",
		"Holi wird häufig mit buntem Pulver und gefärbtem Wasser gefeiert. Deine AMS-Abfälle ergeben ein ähnlich eindrucksvolles Farbspektakel.",
		"Holi markiert den Beginn des Frühlings und wird vielerorts bei Vollmond gefeiert. Vielleicht bekommt dein Gesicht dabei zur Abwechslung mal eine natürliche Farbe.",
		"Am Vorabend von Holi werden traditionell vielerorts Feuer entzündet. Dein Filamentmüll bleibt dabei bitte draußen.",
	}},
	49: {"Heute Abend beginnt Chanukka", []string{
		"Das jüdische Lichterfest erinnert an die Wiedereinweihung des Zweiten Tempels in Jerusalem. Es dauert acht Tage. Ungefähr so lange, wie du schon vorhast, dein Druckbett zu reinigen.",
		"Der Überlieferung nach reichte das geweihte Öl auf wundersame Weise für acht Tage. Du schaffst es nicht mal, eine Rolle Filament richtig aufzubrauchen.",
		"An Chanukka wird jeden Abend ein weiteres Licht am Chanukka-Leuchter entzündet. Dein Drucker hat auch jeden Tag eine neue Kontrollleuchte parat.",
		"Zum Chanukka-Fest gehört traditionell das Spielen mit einem Kreisel namens Dreidel. Endlich mal ein Spielzeug, das auch ohne zwölf Stunden Druckzeit funktioniert.",
	}},
	50: {"Heute Abend beginnt Rosch ha-Schana", []string{
		"Rosch ha-Schana ist das jüdische Neujahrsfest. Äpfel mit Honig symbolisieren den Wunsch nach einem süßen neuen Jahr. Ein Jahr ohne Fehldrucke wäre bei dir schon ambitioniert genug.",
		"Zum jüdischen Neujahr wird traditionell das Schofar geblasen, ein Instrument aus einem Tierhorn. Dein Druckerlüfter klingt stellenweise ähnlich.",
		"Rosch ha-Schana eröffnet eine Zeit der Besinnung und Selbstreflexion. Schau dir bei der Gelegenheit ruhig mal deine Bestellhistorie an.",
		"Die Bedeutung von Rosch ha-Schana lässt sich als „Kopf des Jahres“ übersetzen. Meinen Kopf verliere ich hauptsächlich beim Anblick deiner Druckeinstellungen.",
	}},
	51: {"Heute Abend beginnt Pessach", []string{
		"Das jüdische Pessachfest erinnert an den Auszug der Israeliten aus Ägypten und die Befreiung aus der Sklaverei. Vielleicht gelingt dir irgendwann auch der Auszug aus deinem Druckerzimmer.",
		"Während Pessach gehört ungesäuertes Brot, die sogenannte Mazza, zur Tradition. Schön flach. Ein Konzept, das du deinem Druckbett mal näherbringen könntest.",
		"Beim Sederabend wird die Geschichte des Auszugs aus Ägypten gemeinsam erzählt. Deine Geschichten über fehlgeschlagene Drucke hätten mittlerweile ebenfalls mehrere Bände.",
		"Pessach gehört zu den bedeutenden jüdischen Festen und steht für Freiheit und Erinnerung. Dein freier Speicherplatz erinnert sich inzwischen auch nur noch an bessere Zeiten.",
	}},
	52: {"Heute: Vesakh", []string{
		"Vesakh erinnert in vielen buddhistischen Traditionen an Buddhas Geburt, Erleuchtung und Tod. Eine gewisse innere Ruhe wäre auch nach deinem nächsten Druckabbruch empfehlenswert.",
		"Meditation und Mitgefühl gehören zu den wichtigen Elementen des Vesakh-Festes. Das Anschreien eines Heizbettes fällt nicht unter Meditation.",
		"Vesakh wird in vielen Ländern rund um einen Vollmond im Frühjahr gefeiert. Du siehst den Mond vermutlich hauptsächlich bei nächtlichen Druckerkontrollen.",
		"Die buddhistische Lehre betont unter anderem den Umgang mit Begierden und Anhaftung. Dein Wunschzettel beim Filamenthändler wäre ein hervorragendes Übungsfeld.",
	}},
	53: {"Heute: Nowruz", []string{
		"Nowruz bedeutet „neuer Tag“ und markiert in vielen Kulturen den Frühlingsbeginn. Eine gute Gelegenheit, endlich die 47 angefangenen Projekte auszusortieren.",
		"Nowruz wird seit über 3.000 Jahren gefeiert und steht für Erneuerung und Zusammenhalt. Dein seit drei Monaten angekündigtes Firmwareupdate wäre jetzt auch mal dran.",
		"Zu Nowruz gehören unter anderem Familienbesuche, Festessen und neue Kleidung. Eine neue Silikonsocke für deinen Drucker zählt nur bedingt als Kleidung.",
		"Nowruz gehört zum immateriellen Kulturerbe der Menschheit. Deine Sammlung an Flexi-Tieren hat es bislang nicht auf die Liste geschafft.",
	}},
	54: {"Heute: Orthodoxes Osterfest", []string{
		"Das orthodoxe Osterfest wird auch Pascha genannt und feiert die Auferstehung Jesu. Dein aufgegebener Druck vom vergangenen Dienstag darf ruhig aufgegeben bleiben.",
		"Orthodoxe Kirchen berechnen den Ostertermin häufig anders als westliche Kirchen. Eine unterschiedliche Zeitberechnung haben offenbar auch dein Slicer und dein Drucker.",
		"In vielen orthodoxen Ostertraditionen werden Eier rot gefärbt und verschenkt. Du würdest vermutlich vier Rollen Filament dafür bestellen.",
		"Bei vielen orthodoxen Osterfeiern wird das Osterlicht von Kerze zu Kerze weitergegeben. Deine Drucker teilen sich immerhin erfolgreich dieselbe Steckdosenleiste.",
	}},
	55: {"Heute: Thanksgiving", []string{
		"Thanksgiving wird in den USA am vierten Donnerstag im November gefeiert und steht für Dankbarkeit. Bedank dich ruhig mal bei deinem Drucker für die bisherige Schadensbegrenzung.",
		"Abraham Lincoln erklärte Thanksgiving 1863 zu einem landesweiten Feiertag. Dein Drucker versucht seit seiner Anschaffung vergeblich, einen arbeitsfreien Donnerstag zu bekommen.",
		"Truthahn gehört in vielen amerikanischen Familien traditionell zum Thanksgiving-Essen. Dein Drucker hat wenigstens eine eingebaute Warmhalteplatte.",
		"Beim Thanksgiving-Essen kommen häufig mehrere Generationen zusammen. Bei dir stehen mittlerweile mehrere Druckergenerationen im selben Zimmer.",
	}},
	56: {"Heute: St. Patrick’s Day", []string{
		"Heute wird der irische Nationalheilige Patrick gefeiert. Das dreiblättrige Kleeblatt ist eines der bekanntesten Symbole des Festes. Für deine Drucke brauchst du vermutlich eins mit sechs Blättern.",
		"Der St. Patrick’s Day wird längst weit über Irland hinaus gefeiert. Dein Filamenthändler verschickt erfreulicherweise ebenfalls international.",
		"Zum St. Patrick’s Day tragen viele Menschen grüne Kleidung. Dein Kleiderschrank bietet vermutlich weniger Farbauswahl als dein Filamentlager.",
		"Einer Überlieferung zufolge erklärte Patrick mit dem Kleeblatt die christliche Dreifaltigkeit. Deine persönliche Dreifaltigkeit besteht aus PLA, PETG und Kaufrausch.",
	}},
	57: {"Heute: 1. April", []string{
		"Der Brauch des Aprilscherzes ist seit mehreren Jahrhunderten bekannt. Du glaubst aber auch an die Zeitangaben deines Slicers.",
		"Woher der Aprilscherz genau stammt, ist bis heute nicht eindeutig geklärt. Ähnlich verhält es sich mit der Ursache deiner letzten Fehldrucke.",
		"In vielen Ländern werden am 1. April kleine Streiche gespielt. Dein Drucker hält sich leider nicht an diese zeitliche Begrenzung.",
		"Der Aprilscherz war bereits im Europa der Renaissance bekannt. Damals mussten Menschen ihre Mitmenschen noch ohne Push-Benachrichtigungen verarschen.",
	}},
	58: {"Heute: Muttertag", []string{
		"Der moderne Muttertag wurde 1914 in den USA offiziell anerkannt. Über hundert Jahre später schenkst du deiner Mutter einen gedruckten Blumentopf mit sichtbarer Z-Naht.",
		"Anna Jarvis setzte sich für einen Ehrentag für Mütter ein. Gegen die spätere Kommerzialisierung protestierte sie. Deine Einkäufe vom letzten Wochenende hätten sie vermutlich auch aufgeregt.",
		"In Deutschland wird der Muttertag seit 1923 gefeiert. Einen ordentlich gedruckten Blumenstrauß solltest du inzwischen hinbekommen.",
		"Der Muttertag soll die Fürsorge und Leistungen von Müttern würdigen. Die Geduld, die manche Familien mit dem 3D-Druck-Hobby aufbringen, verdient ebenfalls Anerkennung.",
	}},
	59: {"Heute: Vatertag", []string{
		"In Deutschland fällt der Vatertag traditionell auf Christi Himmelfahrt. Die heutige Verbindung mit Bollerwagen und Bier ist allerdings weltlicher Natur. Druck dir schon mal einen Flaschenhalter.",
		"Der Vatertag wird international an unterschiedlichen Terminen gefeiert. Die Rechtfertigung für einen weiteren 3D-Drucker funktioniert dagegen offenbar das ganze Jahr.",
		"Gemeinsame Ausflüge gehören in Deutschland seit Langem zum Vatertagsbrauchtum. Dein üblicher Ausflug führt vom Schreibtisch zum Filamentschrank.",
		"Bollerwagen sind heute ein bekanntes Symbol des deutschen Vatertags. Endlich mal ein Transportmittel, das groß genug für deinen nächsten Filamenteinkauf ist.",
	}},
	60: {"Heute: Sprich-wie-ein-Pirat-Tag", []string{
		"Der internationale Sprich-wie-ein-Pirat-Tag entstand 1995 als Scherz zwischen zwei Freunden. Deine Druckerfarm hat vermutlich ähnlich harmlos angefangen.",
		"Seit einem Zeitungsartikel im Jahr 2002 wurde der Piratentag international bekannt. Du brauchst dafür weder Augenklappe noch Holzbein, nur ein fragwürdiges Verhältnis zu deinem Goldschatz.",
		"Am 19. September sprechen Menschen weltweit zum Spaß wie Piraten. Arrr, dein Kontostand wurde erfolgreich geplündert.",
		"Der Piratentag ist ein inoffizieller Spaßtag und kein gesetzlicher Feiertag. Dein Drucker bekommt also schon wieder nicht frei.",
	}},
	61: {"Heute: Earth Day", []string{
		"Der Earth Day wurde erstmals 1970 begangen und machte auf Umweltprobleme aufmerksam. Deine Spülabfälle könnten inzwischen eine eigene Ausstellung füllen.",
		"Seit 2009 ist der 22. April auch von den Vereinten Nationen als Internationaler Tag der Mutter Erde anerkannt. Die Erde bedankt sich herzlich für deinen 83. Flexi-Oktopus.",
		"Der Earth Day soll Menschen zu einem verantwortungsvolleren Umgang mit natürlichen Ressourcen bewegen. Vielleicht reicht heute tatsächlich mal ein einziger Benchy.",
		"Umweltschutz beginnt auch im Alltag, etwa durch Reparieren statt Wegwerfen. Dein Drucker ist dafür hervorragend geeignet. Warum druckst du damit ausschließlich Gartenzwerge?",
	}},
	62: {"Heute: Weltkatzentag", []string{
		"Der internationale Katzentag wurde 2002 ins Leben gerufen, um auf das Wohlergehen von Katzen aufmerksam zu machen. Deiner Katze reicht vermutlich der Karton vom Drucker.",
		"Der 8. August soll die besondere Beziehung zwischen Mensch und Katze würdigen. Eine Beziehung, in der immerhin beide gelegentlich das Druckbett benutzen wollen.",
		"Der Katzentag wirbt für verantwortungsvolle Tierhaltung. Zum Verantwortungsbewusstsein gehört auch, die Katze nicht auf das warme Heizbett zu lassen.",
		"Weltweit leben Hunderte Millionen Katzen, und der Katzentag macht auf ihre Bedürfnisse aufmerksam. Keine einzige davon hat dich um einen weiteren Flexi-Drachen gebeten.",
	}},
	63: {"Heute: Welthundetag", []string{
		"Der Hundetag wurde 2004 von der Tierschutzaktivistin Colleen Paige ins Leben gerufen. Dein Hund würde vermutlich einen Tag begrüßen, an dem du mal nicht vor dem Drucker sitzt.",
		"Am internationalen Hundetag wird auch auf Hunde aufmerksam gemacht, die ein neues Zuhause benötigen. Dein viertes Druckermodell fällt nicht unter Tiervermittlung.",
		"Der Hundetag würdigt Familienhunde, Rettungshunde und Assistenzhunde. Dein Drucker kann bislang nicht mal eigenständig aufräumen.",
		"Der 26. August erinnert an die Bedeutung von Hunden im menschlichen Alltag. Ein Spaziergang ist übrigens auch dann möglich, wenn dein Druck noch 14 Stunden läuft.",
	}},
	64: {"Heute: Tag des Kaffees", []string{
		"Der internationale Tag des Kaffees wurde auf Initiative der Internationalen Kaffeeorganisation eingeführt. Dein Drucker läuft mit Strom, du offenbar ausschließlich mit Koffein.",
		"Seit 2015 wird der internationale Kaffeetag am 1. Oktober gefeiert. Dein persönlicher Kaffeetag beginnt ungefähr um sieben Uhr morgens und endet selten.",
		"Der Kaffeetag würdigt auch die Arbeit von Millionen Kaffeebauern. Ohne sie wären vermutlich die Hälfte deiner nächtlichen Druckerkontrollen ausgefallen.",
		"Kaffee verbindet Menschen und Kulturen auf der ganzen Welt. Bei dir verbindet er hauptsächlich zwei Überwachungssitzungen der ersten Druckschicht.",
	}},
	65: {"Heute: Pi-Tag", []string{
		"Der Pi-Tag wird am 14. März gefeiert, weil das amerikanische Datumsformat 3/14 den ersten Ziffern der Kreiszahl entspricht. Deine Maßhaltigkeit ist leider etwas weniger präzise.",
		"Der Physiker Larry Shaw organisierte 1988 den ersten Pi-Tag am Exploratorium in San Francisco. Seitdem hattest du genug Zeit, deine Bohrlochdurchmesser ordentlich zu berechnen.",
		"Albert Einstein wurde am 14. März 1879 geboren. Seine Relativitätstheorie erklärt allerdings nicht, warum dein Slicer sechs Stunden verspricht und dein Drucker neun benötigt.",
		"Pi besitzt unendlich viele Nachkommastellen und keine periodische Ziffernfolge. Du rundest deine Konstruktionen schon vor dem ersten Millimeter ab.",
	}},
	66: {"Heute: Tag des 3D-Drucks", []string{
		"Der 3. Dezember wird in der 3D-Druck-Community als 3D Printing Day gefeiert. Ein weltweiter Ehrentag für Menschen, die sich für ein 20-Cent-Ersatzteil einen Drucker kaufen.",
		"Chuck Hull meldete 1984 sein Patent für die Stereolithografie an. Er wollte innovative Fertigung ermöglichen. Du hast daraus eine Entenproduktion gemacht.",
		"Additive Fertigungsverfahren bauen Bauteile schichtweise auf. Deine Schulden beim Filamenthändler folgen offenbar demselben Prinzip.",
		"Heute wird die Vielfalt des 3D-Drucks gefeiert, vom Prototypenbau bis zur Medizin. Und irgendwo druckst du gerade einen Penisventilkappenhalter.",
	}},
	67: {"Heute: Black Friday", []string{
		"Der Black Friday findet traditionell am Freitag nach dem amerikanischen Thanksgiving statt. Ein Gedenktag für deine finanzielle Selbstständigkeit.",
		"Der Begriff Black Friday wurde in Philadelphia unter anderem für die chaotischen Verkehrsverhältnisse nach Thanksgiving verwendet. Heute herrscht das Chaos hauptsächlich auf deinem Bankkonto.",
		"In den USA markiert der Black Friday traditionell den Beginn des großen Weihnachtsgeschäfts. Bei dir markiert er eher das Ende sämtlicher finanzieller Vorsätze.",
		"Der Black Friday entwickelte sich zu einem internationalen Einkaufstag. Die Vorstellung, dass dein Filamentkauf eine Investition war, ist allerdings deine ganz persönliche Erfindung.",
	}},
	68: {"Heute: Silvester", []string{
		"Silvester verdankt seinen deutschen Namen Papst Silvester I., der am 31. Dezember 335 starb. Deine erste Druckerdüse hat dieses beeindruckende Alter leider nicht erreicht.",
		"Der Jahreswechsel markiert im gregorianischen Kalender den Übergang in ein neues Jahr. Deine offenen Druckprojekte werden selbstverständlich ungefragt mitgenommen.",
		"Feuerwerk gehört vielerorts zum traditionellen Jahreswechsel. Dein Drucker sollte sich an diesem Brauch ausdrücklich nicht beteiligen.",
		"Zum Jahreswechsel fassen viele Menschen gute Vorsätze. Weniger Filament kaufen ist bei dir inzwischen eher ein wiederkehrender Aprilscherz.",
	}},
}
