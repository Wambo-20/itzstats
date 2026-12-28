package main

import (
 "encoding/hex"
 "fmt"
 "math"
 "path"
 "regexp"
 "sort"
 "strings"
 "time"
)

var monthlyDefinitions = []struct{Name, Rule string; Target float64; Unit string}{
 {"Kaltstart","15 erfolgreiche Drucke abschließen.",15,"Drucke"},
 {"Dauerläufer","60 Stunden erfasste erfolgreiche Druckzeit sammeln.",60,"h"},
 {"Meter machen","250 m Filament bei erfolgreichen Drucken verbrauchen.",250,"m"},
 {"Frühlingsfleiß","An zehn unterschiedlichen Kalendertagen erfolgreich drucken.",10,"Tage"},
 {"Buntes Treiben","Drei unterschiedliche Filamentfarben bei erfolgreichen Drucken nutzen.",3,"Farben"},
 {"Entdeckungsreise","Zehn unterschiedliche Modelle erfolgreich drucken.",10,"Modelle"},
 {"Ausdauer","Zwei erfolgreiche Drucke mit jeweils mindestens drei Stunden Druckzeit abschließen.",2,"Drucke"},
 {"Sommerwerkstatt","An drei verschiedenen Wochenenden mindestens einen Druck erfolgreich abschließen.",3,"Wochenenden"},
 {"Saubere Sache","Zehn erfolgreiche Drucke in Folge ohne Fehldruck dazwischen abschließen.",10,"Drucke"},
 {"Kleine Meisterwerke","Fünf unterschiedliche Modelle mit jeweils weniger als 30 g Filament erfolgreich drucken.",5,"Modelle"},
 {"Großauftrag","Einen Druck mit mindestens 150 g Filament erfolgreich abschließen.",150,"g"},
 {"Wichtelwerkstatt","In drei verschiedenen Kalenderwochen jeweils mindestens drei erfolgreiche Drucke abschließen.",3,"Wochen"},
 {"Jahresmeister 2027","Alle zwölf Monatsherausforderungen 2027 erfüllen.",12,"Monate"},
}
var monthlyQuotes = [][]string{
 {"Draußen friert alles, bei dir läuft das Hotend schon auf Betriebstemperatur."},
 {"60 Stunden Druckzeit im kürzesten Monat. Dein Drucker hat offenbar den Kalender im Griff."},
 {"250 Meter Filament haben ihr endgültiges Ziel erreicht. Hoffentlich nicht die Schublade."},
 {"Dein Drucker ist aus dem Winterschlaf erwacht. Schön, dass du mitmachst."},
 {"Ein bisschen Farbe schadet nie. Frag lieber nicht nach dem Platz im Filamentregal."},
 {"Zehn Modelle später hast du immer noch eine ellenlange Downloadliste, stimmt's?"},
 {"Zwei lange Drucke im Sommer. Respekt an deine Geduld und die Lüfter."},
 {"Drei Wochenenden mit kreativen Projekten. So sieht Urlaub für ein Hotend aus."},
 {"Zehn Drucke ohne Fehlschlag. Genieß den Moment und klopf lieber mal auf Holz."},
 {"Kleine Teile, große Freude. Und ausnahmsweise passt alles in eine Schublade."},
 {"Dieses Projekt hat ordentlich Gewicht. Kann sich sehen lassen!"},
 {"Deine Werkstatt hat Weihnachten gerettet. Der Weihnachtsmann kann einpacken."},
 {"Zwölf Monate, zwölf Herausforderungen und jede Menge Leidenschaft für den 3D-Druck. Diese Medaille hast du dir wirklich verdient. Danke, dass du 2027 mit ItzStats gedruckt hast!"},
}
func reliableMaterial(j Job) bool {
 return j.Plausibility!="excluded" && j.Plausibility!="review" && !strings.Contains(j.Note,"Datei abgelehnt") && !strings.Contains(j.CacheNote,"Datei abgelehnt")
}
func knownGrams(j Job) float64 {
 if !reliableMaterial(j)||len(j.Parts)==0{return 0}
 var n float64
 for _,p:=range j.Parts {if p.Grams<=0||math.IsNaN(p.Grams)||math.IsInf(p.Grams,0){return 0};n+=p.Grams}
 if n>=1e6{return 0};return n
}
func observedTime(j Job) bool {return reliableMaterial(j)&&!j.Partial&&j.Seconds>0&&j.Start>0&&j.Last>=j.Start&&j.Seconds<=j.Last-j.Start+120}
func usableType(p Material) string {
 s:=strings.ToLower(strings.TrimSpace(p.Type))
 if (p.Grams<=0&&p.Meters<=0)||s==""||s=="g-code"||s=="unknown"||strings.Contains(s,"unbekannt")||strings.Contains(s,"gemischt"){return ""}
 return s
}
func usableColor(p Material) string {
 if p.Grams<=0&&p.Meters<=0{return ""}
 s:=strings.ToLower(strings.TrimPrefix(strings.TrimSpace(p.Color),"#"));if len(s)==8{s=s[:6]}
 if len(s)!=6{return ""};if _,e:=hex.DecodeString(s);e!=nil{return ""};return s
}
var genericModel=regexp.MustCompile(`^plate[0-9]*package main

import (
 "encoding/hex"
 "fmt"
 "math"
 "path"
 "regexp"
 "sort"
 "strings"
 "time"
)

var monthlyDefinitions = []struct{Name, Rule string; Target float64; Unit string}{
 {"Kaltstart","15 erfolgreiche Drucke abschließen.",15,"Drucke"},
 {"Dauerläufer","60 Stunden erfasste erfolgreiche Druckzeit sammeln.",60,"h"},
 {"Meter machen","250 m Filament bei erfolgreichen Drucken verbrauchen.",250,"m"},
 {"Frühlingsfleiß","An zehn unterschiedlichen Kalendertagen erfolgreich drucken.",10,"Tage"},
 {"Buntes Treiben","Drei unterschiedliche Filamentfarben bei erfolgreichen Drucken nutzen.",3,"Farben"},
 {"Entdeckungsreise","Zehn unterschiedliche Modelle erfolgreich drucken.",10,"Modelle"},
 {"Ausdauer","Zwei erfolgreiche Drucke mit jeweils mindestens drei Stunden Druckzeit abschließen.",2,"Drucke"},
 {"Sommerwerkstatt","An drei verschiedenen Wochenenden mindestens einen Druck erfolgreich abschließen.",3,"Wochenenden"},
 {"Saubere Sache","Zehn erfolgreiche Drucke in Folge ohne Fehldruck dazwischen abschließen.",10,"Drucke"},
 {"Kleine Meisterwerke","Fünf unterschiedliche Modelle mit jeweils weniger als 30 g Filament erfolgreich drucken.",5,"Modelle"},
 {"Großauftrag","Einen Druck mit mindestens 150 g Filament erfolgreich abschließen.",150,"g"},
 {"Wichtelwerkstatt","In drei verschiedenen Kalenderwochen jeweils mindestens drei erfolgreiche Drucke abschließen.",3,"Wochen"},
 {"Jahresmeister 2027","Alle zwölf Monatsherausforderungen 2027 erfüllen.",12,"Monate"},
}
var monthlyQuotes = [][]string{
 {"Draußen friert alles, bei dir läuft das Hotend schon auf Betriebstemperatur."},
 {"60 Stunden Druckzeit im kürzesten Monat. Dein Drucker hat offenbar den Kalender im Griff."},
 {"250 Meter Filament haben ihr endgültiges Ziel erreicht. Hoffentlich nicht die Schublade."},
 {"Dein Drucker ist aus dem Winterschlaf erwacht. Schön, dass du mitmachst."},
 {"Ein bisschen Farbe schadet nie. Frag lieber nicht nach dem Platz im Filamentregal."},
 {"Zehn Modelle später hast du immer noch eine ellenlange Downloadliste, stimmt's?"},
 {"Zwei lange Drucke im Sommer. Respekt an deine Geduld und die Lüfter."},
 {"Drei Wochenenden mit kreativen Projekten. So sieht Urlaub für ein Hotend aus."},
 {"Zehn Drucke ohne Fehlschlag. Genieß den Moment und klopf lieber mal auf Holz."},
 {"Kleine Teile, große Freude. Und ausnahmsweise passt alles in eine Schublade."},
 {"Dieses Projekt hat ordentlich Gewicht. Kann sich sehen lassen!"},
 {"Deine Werkstatt hat Weihnachten gerettet. Der Weihnachtsmann kann einpacken."},
 {"Zwölf Monate, zwölf Herausforderungen und jede Menge Leidenschaft für den 3D-Druck. Diese Medaille hast du dir wirklich verdient. Danke, dass du 2027 mit ItzStats gedruckt hast!"},
}
func reliableMaterial(j Job) bool {
 return j.Plausibility!="excluded" && j.Plausibility!="review" && !strings.Contains(j.Note,"Datei abgelehnt") && !strings.Contains(j.CacheNote,"Datei abgelehnt")
}
func knownGrams(j Job) float64 {
 if !reliableMaterial(j)||len(j.Parts)==0{return 0}
 var n float64
 for _,p:=range j.Parts {if p.Grams<=0||math.IsNaN(p.Grams)||math.IsInf(p.Grams,0){return 0};n+=p.Grams}
 if n>=1e6{return 0};return n
}
func observedTime(j Job) bool {return reliableMaterial(j)&&!j.Partial&&j.Seconds>0&&j.Start>0&&j.Last>=j.Start&&j.Seconds<=j.Last-j.Start+120}
func usableType(p Material) string {
 s:=strings.ToLower(strings.TrimSpace(p.Type))
 if (p.Grams<=0&&p.Meters<=0)||s==""||s=="g-code"||s=="unknown"||strings.Contains(s,"unbekannt")||strings.Contains(s,"gemischt"){return ""}
 return s
}
func usableColor(p Material) string {
 if p.Grams<=0&&p.Meters<=0{return ""}
 s:=strings.ToLower(strings.TrimPrefix(strings.TrimSpace(p.Color),"#"));if len(s)==8{s=s[:6]}
 if len(s)!=6{return ""};if _,e:=hex.DecodeString(s);e!=nil{return ""};return s
}
)
var modelSuffix=regexp.MustCompile(`(?i)(?:[ _-]+(?:[0-9]+(?:[.,][0-9]+)?mm|[0-9]+(?:h|m)|pla|petg|abs|asa|tpu|plate[ _-]*[0-9]+|[0-9]+n))+$`)
func challengeModel(j Job) string {
 if m:=jobMakerWorld(j);m!=nil&&m.DesignModelId!=""{return "mw:"+m.DesignModelId}
 n:=strings.TrimSpace(j.Name);if n==""||strings.EqualFold(n,"Druckauftrag"){n=j.File}
 n=path.Base(strings.ReplaceAll(n,"\\","/"));n=strings.ToLower(n)
 for _,ext:=range []string{".gcode.3mf",".gcode",".bgcode",".3mf",".stl",".bgc"} {n=strings.TrimSuffix(n,ext)}
 n=copySuffix.ReplaceAllString(n,"");n=modelSuffix.ReplaceAllString(n,"");n=tokens(n)
 if n==""||n=="druckauftrag"||genericModel.MatchString(strings.ReplaceAll(n," ","")){return ""}
 return "name:"+n
}
func lossEstimate(j Job) float64 {
 if j.LossPlanGrams==0&&strings.HasPrefix(j.SN,"PRUSA")&&strings.Contains(j.Note,"PrusaLink")&&j.CachePlan>0{j.LossPlanGrams=plannedGrams(j.Parts)}
 if j.LossProgress>0&&j.LossProgress<=100{j.Progress=j.LossProgress}
 if j.State!="FAILED"||j.Progress<=0||j.Progress>100||!reliableMaterial(j)||j.LossPlanGrams<=0||j.LossPlanGrams>=1e6||math.IsNaN(j.LossPlanGrams)||math.IsInf(j.LossPlanGrams,0){return 0}
 return j.LossPlanGrams*float64(j.Progress)/100
}
func newSecretAwards(jobs []Job,t time.Time,unlock func(int,int64)){
 designers:=map[string]map[string]bool{}; materials:=map[int64]map[string]bool{};run:=0;loss:=0.0;seen:=map[string]bool{}
 for _,j:=range jobs {
  if j.Last<=0||j.Last>t.Unix()||j.Plausibility=="excluded"{continue}
  if j.ID!=""{if seen[j.ID]{continue};seen[j.ID]=true}
  if j.State=="FAILED"{run=0;loss+=lossEstimate(j);if loss>=1000{unlock(30,j.Last)};continue}
  if j.State!="FINISH"{continue}
  if j.PersonalLabel=="test"{run=0}else{run++;if run>=25{unlock(27,j.Last)}}
  when:=time.Unix(j.Last,0).In(t.Location())
  if when.Weekday()==time.Friday&&when.Day()==13{unlock(28,j.Last)}
  if when.Month()==time.August&&when.Day()==20{unlock(29,j.Last)}
  if !reliableMaterial(j){continue}
  if m:=jobMakerWorld(j);m!=nil&&m.DesignerUserId!=""{
   if m.DesignerUserId=="682904995"{unlock(23,j.Last)}
   if m.DesignModelId!=""{if designers[m.DesignerUserId]==nil{designers[m.DesignerUserId]=map[string]bool{}};designers[m.DesignerUserId][m.DesignModelId]=true;if len(designers[m.DesignerUserId])>=5{unlock(24,j.Last)}}
  }
  if knownGrams(j)>=500{unlock(25,j.Last)}
  d:=day(when);if materials[d]==nil{materials[d]=map[string]bool{}}
  for _,p:=range j.Parts{if s:=usableType(p);s!=""{materials[d][s]=true}}
  if len(materials[d])>=3{unlock(26,j.Last)}
  if j.CachePlan>=2520&&j.CachePlan<2580&&len(j.Parts)>0{unlock(31,j.Last)}
 }
}
func monthlyCollection(jobs []Job,t time.Time) Collection {
 c:=Collection{Year:-2027}
 g:=Category{Key:"monthly",Title:"Monatliche Herausforderungen 2027"}
 for i,d:=range monthlyDefinitions{
  end:=time.Date(2027,time.Month(i+2),1,0,0,0,0,t.Location()).Add(-time.Second)
  if i==12{end=time.Date(2028,1,1,0,0,0,0,t.Location()).Add(-time.Second)}
  g.Pins=append(g.Pins,Pin{Goal:float64(i+1),Name:d.Name,Rule:d.Rule,Target:d.Target,Unit:d.Unit,End:end.Unix()})
 }
 sorted:=append([]Job(nil),jobs...);sort.SliceStable(sorted,func(i,j int)bool{return sorted[i].Last<sorted[j].Last})
 days,colors,models,small,weekends:=map[int64]bool{},map[string]bool{},map[string]bool{},map[string]bool{},map[string]bool{}
 weeks:=map[string]int{};run:=0;seen:=map[string]bool{}
 for _,j:=range sorted {
  if j.Last<=0||j.Last>t.Unix()||j.Plausibility=="excluded"{continue}
  if j.ID!=""{if seen[j.ID]{continue};seen[j.ID]=true}
  when:=time.Unix(j.Last,0).In(t.Location());if when.Year()!=2027{continue}
  i:=int(when.Month())-1;p:=&g.Pins[i]
  if j.State=="FAILED"{if i==8{run=0};continue};if j.State!="FINISH"{continue}
  switch i {
  case 0:p.Value++
  case 1:if observedTime(j){p.Value+=float64(j.Seconds)/3600}
  case 2:if reliableMaterial(j){for _,part:=range j.Parts{if part.Meters>0&&!math.IsNaN(part.Meters)&&!math.IsInf(part.Meters,0){p.Value+=part.Meters}}}
  case 3:days[day(when)]=true;p.Value=float64(len(days))
  case 4:if reliableMaterial(j){for _,part:=range j.Parts{if v:=usableColor(part);v!=""{colors[v]=true}}};p.Value=float64(len(colors))
  case 5:if v:=challengeModel(j);v!=""{models[v]=true};p.Value=float64(len(models))
  case 6:if observedTime(j)&&j.Seconds>=10800{p.Value++}
  case 7:if when.Weekday()==time.Saturday||when.Weekday()==time.Sunday{y,w:=when.ISOWeek();weekends[fmt.Sprintf("%d-%d",y,w)]=true};p.Value=float64(len(weekends))
  case 8:run++;p.Value=max(p.Value,float64(run))
  case 9:if n:=knownGrams(j);n>0&&n<30{if v:=challengeModel(j);v!=""{small[v]=true}};p.Value=float64(len(small))
  case 10:p.Value=max(p.Value,knownGrams(j))
  case 11:y,w:=when.ISOWeek();k:=fmt.Sprintf("%d-%d",y,w);weeks[k]++;if weeks[k]==3{p.Value++}
  }
  if p.Date==0&&p.Value+1e-9>=p.Target{p.Date=j.Last}
 }
 a:=&g.Pins[12];var last int64
 for _,p:=range g.Pins[:12]{if p.Date>0{a.Value++;last=max(last,p.Date)}}
 if a.Value==12{a.Date=last}
 for _,p:=range g.Pins{if p.Date>0{c.Earned++}};c.Total=len(g.Pins);c.Categories=[]Category{g};return c
}
