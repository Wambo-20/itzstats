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
 {"Untot", "Einen einzelnen Druck mit mindestens 48 erfassten Druckstunden erfolgreich abschließen."},
 {"Spaghetti-Bolognese", "Den ersten fehlgeschlagenen Druck erfassen. Ob es wirklich Spaghetti waren, kann itzStats nicht erkennen."},
 {"Stehaufmännchen", "Nach einem fehlgeschlagenen Druck innerhalb von 24 Stunden einen Druck auf demselben Drucker erfolgreich abschließen."},
 {"Weihnachtswichtel", "Zwischen dem 24. und 26. Dezember einen Druck erfolgreich abschließen."},
 {"Frohes Neues", "Am 1. Januar einen Druck erfolgreich abschließen."},
 {"Wahre Liebe", "Denselben erfassten Modellnamen fünfmal erfolgreich drucken."},
 {"Urgestein", "Mindestens 365 Kalendertage nach dem ersten erfassten erfolgreichen Druck wieder einen Druck erfolgreich abschließen."},
 {"Unbelehrbar", "Drei aufeinanderfolgende fehlgeschlagene Drucke mit demselben Modellnamen auf demselben Drucker erfassen."},
}
var secretQuotes = [][]string{
 {"Andere zählen Schafe. Du zählst Schichten.", "Nachts um drei noch drucken. Ganz normales Verhalten.", "Schlaf ist was für Leute ohne 3D-Drucker.", "Dein Drucker hat offenbar andere Öffnungszeiten als du."},
 {"Drei Drucker gleichzeitig. Gewerbe schon angemeldet?", "Das ist kein Hobbyraum mehr. Das ist ein Produktionsstandort.", "Deine Stromrechnung hat gerade kurz geweint.", "Made in Germany. Direkt aus deinem bescheuerten Hobbyzimmer."},
 {"Vier Farben in einem Druck. Dezent ist anders.", "Dein Drucker hat einen Regenbogen gefressen.", "Hauptsache bunt. Was der Spaß kostet, ignorieren wir einfach.", "Farblehre? Scheiß drauf. Rein damit."},
 {"48 Stunden für einen einzigen Druck. Hoffentlich gefällt er dir wenigstens.", "Zwei Tage später. Immer noch dieselbe Baustelle.", "Andere machen einen Wochenendtrip. Du druckst.", "Ich hätte das Ding inzwischen aus Holz geschnitzt."},
 {"Italienische Küche beherrscht dein Drucker schon mal.", "Das sollte eigentlich kein Nest werden.", "Herzlichen Glückwunsch zum teuersten Teller Nudeln der Woche.", "Moderne Kunst. Einfach behaupten, das sollte so sein."},
 {"Hinfallen, Druckbett reinigen, weitermachen.", "Na also. Geht doch, du Sack!", "Erst die Katastrophe, dann das Meisterwerk.", "Dein Drucker hat sich entschuldigt. Auf seine Art."},
 {"Selbst an Weihnachten lässt du die Kiste nicht in Ruhe.", "Stille Nacht? Nicht mit deinen Lüftern.", "Der Weihnachtsmann hat Konkurrenz bekommen.", "Bescherung ist, wenn die erste Schicht hält."},
 {"Neues Jahr, dieselbe Filamentsucht.", "Gute Vorsätze? Mehr Drucker zählen auch.", "Andere haben einen Kater. Du hast einen fertigen Druck.", "365 neue Chancen, unnötigen Scheiß zu drucken."},
 {"Du hast wirklich eine sehr innige Beziehung zu diesem Modell.", "Andere sammeln Briefmarken. Du druckst immer wieder dasselbe.", "Wie viele davon brauchst du eigentlich noch?", "Manche Dinge kann man offensichtlich nicht oft genug drucken."},
 {"Ein Jahr dabei und immer noch nicht vernünftig geworden.", "Damals hattest du bestimmt auch noch Platz in der Wohnung.", "Aus einem kleinen Hobby wurde ein logistisches Problem.", "Ein Jahr Plastik, Leidenschaft und fragwürdige Kaufentscheidungen."},
 {"Dreimal gescheitert. Aber diesmal klappt's bestimmt.", "Lernfähigkeit ist offenbar optional.", "Hartnäckigkeit oder Wahnsinn? Die Grenzen verschwimmen.", "Du bist nicht dumm. Du bist nur verdammt optimistisch."},
}

func secretAwards(jobs []Job, now time.Time) Category {
 c := Category{Key: "secret", Title: "Geheime Medaillen", Unit: "Pin"}
 for i := range secretDefinitions { c.Pins = append(c.Pins, Pin{Goal: float64(i+1)}) }
 unlock := func(i int, at int64) {
  p := &c.Pins[i]
  if at <= 0 || at > now.Unix() || (p.Date != 0 && p.Date <= at) { return }
  p.Date, p.Value, p.Name, p.Rule = at, 1, secretDefinitions[i].Name, secretDefinitions[i].Rule
 }
 sortJobs := append([]Job(nil), jobs...)
 sort.SliceStable(sortJobs, func(i,j int) bool { return sortJobs[i].Last < sortJobs[j].Last })
 lastFailure := map[string]int64{}
 modelSuccess := map[string]int{}
 failedRuns := map[string]int{}
 var firstDay int64
 haveFirst := false
 type event struct { at, end int64; serial string; start bool; id int }
 events := []event{}
 for i,j := range sortJobs {
  if j.Last <= 0 || j.Last > now.Unix() { continue }
  name := strings.ToLower(strings.TrimSpace(j.Name))
  if name == "" { name = strings.ToLower(strings.TrimSpace(j.File)) }
  key := j.SN + "\x00" + name
  if j.State == "FAILED" {
   unlock(4,j.Last)
   if j.SN != "" {
    lastFailure[j.SN] = j.Last
    if name != "" { failedRuns[key]++; if failedRuns[key] >= 3 { unlock(10,j.Last) } }
   }
   continue
  }
  if j.State != "FINISH" { continue }
  when := time.Unix(j.Last,0).In(now.Location())
  if when.Hour() < 5 { unlock(0,j.Last) }
  colors := map[string]bool{}
  for _, part := range j.Parts {
   if part.Grams <= 0 && part.Meters <= 0 { continue }
   color := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(part.Color),"#"))
   if len(color)==8 { color=color[:6] }
   if len(color)==6 { if _,err:=hex.DecodeString(color); err==nil { colors[color]=true } }
  }
  if len(colors)>=4 { unlock(2,j.Last) }
  if j.Seconds>=48*3600 && j.Plausibility!="review" { unlock(3,j.Last) }
  if f:=lastFailure[j.SN]; j.SN!="" && f>0 && j.Last>f && j.Last-f<=86400 { unlock(5,j.Last) }
  if when.Month()==time.December && when.Day()>=24 && when.Day()<=26 { unlock(6,j.Last) }
  if when.Month()==time.January && when.Day()==1 { unlock(7,j.Last) }
  if name!="" {
   modelSuccess[name]++
   if modelSuccess[name]>=5 { unlock(8,j.Last) }
   delete(failedRuns,key)
  }
  d:=day(when)
  if !haveFirst { firstDay=d; haveFirst=true }
  if d-firstDay>=365 { unlock(9,j.Last) }
  if j.SN!="" && j.Start>0 && j.Start<j.Last && !j.Partial {
   events=append(events,event{j.Start,j.Last,j.SN,true,i},event{j.Last,j.Last,j.SN,false,i})
  }
 }
 // Sweep over recorded intervals, treating equal end/start times as non-overlapping.
 sort.SliceStable(events,func(i,j int)bool{
  if events[i].at==events[j].at { return !events[i].start && events[j].start }
  return events[i].at<events[j].at
 })
 active:=map[int]event{}
 for _,e:=range events {
  if !e.start { delete(active,e.id); continue }
  active[e.id]=e
  if len(active)<3 { continue }
  ends:=map[string]int64{}
  for _,a:=range active { if ends[a.serial]==0||a.end<ends[a.serial] {ends[a.serial]=a.end} }
  if len(ends)<3 { continue }
  times:=make([]int64,0,len(ends))
  for _,end:=range ends { times=append(times,end) }
  sort.Slice(times,func(i,j int)bool{return times[i]<times[j]})
  unlock(1,times[2])
 }
 return c
}
