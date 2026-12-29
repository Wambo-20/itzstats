package main

import (
 "encoding/json"
 "fmt"
 "strings"
 "sync"
 "time"
)

// Catalog deliberately excludes unverified, conflicting and event-based tasks.
const maintenanceCatalog = `[{"id":"generic-fdm","brand":"","models":["Andere FDM-Drucker"],"tasks":[{"id":"guides","label":{"de":"Führungen und Spindeln prüfen","en":"Inspect guides and lead screws"},"trigger":{"kind":"any_of","intervals":[{"kind":"print_hours","min":250,"max":250},{"kind":"calendar_months","min":3,"max":3}]},"note":{"de":"250 Druckstunden oder 3 Monate, je nachdem was zuerst erreicht wird. Eigene itzStats-Empfehlung zur Kontrolle, keine Herstellerfrist. Nicht pauschal ölen, fetten, nachspannen, zerlegen oder Teile ersetzen. Modellanleitung und Druckermeldungen beachten; bei unbekannter Wartungshistorie keinen falschen Status anzeigen.","en":"Every 250 print hours or 3 calendar months, whichever comes first. itzStats inspection recommendation, not a manufacturer interval. Do not prescribe blanket lubrication, tension adjustment, disassembly or replacement. Follow model documentation and printer alerts; unknown maintenance history stays unknown."},"checks":{"de":["Führungen und Spindeln auf Verschmutzung oder ungewöhnliche Bewegung prüfen"],"en":["Inspect guides and lead screws for contamination or abnormal motion"]}},{"id":"belts","label":{"de":"Riemen kontrollieren","en":"Inspect belts"},"trigger":{"kind":"any_of","intervals":[{"kind":"print_hours","min":250,"max":250},{"kind":"calendar_months","min":3,"max":3}]},"note":{"de":"250 Druckstunden oder 3 Monate, je nachdem was zuerst erreicht wird. Eigene itzStats-Empfehlung zur Kontrolle, keine Herstellerfrist. Nicht pauschal ölen, fetten, nachspannen, zerlegen oder Teile ersetzen. Modellanleitung und Druckermeldungen beachten; bei unbekannter Wartungshistorie keinen falschen Status anzeigen.","en":"Every 250 print hours or 3 calendar months, whichever comes first. itzStats inspection recommendation, not a manufacturer interval. Do not prescribe blanket lubrication, tension adjustment, disassembly or replacement. Follow model documentation and printer alerts; unknown maintenance history stays unknown."},"checks":{"de":["Riemen auf sichtbaren Verschleiß und Auffälligkeiten kontrollieren"],"en":["Inspect belts for visible wear or irregularities"]}},{"id":"fans","label":{"de":"Lüfter und Öffnungen prüfen","en":"Inspect fans and vents"},"trigger":{"kind":"any_of","intervals":[{"kind":"print_hours","min":250,"max":250},{"kind":"calendar_months","min":3,"max":3}]},"note":{"de":"250 Druckstunden oder 3 Monate, je nachdem was zuerst erreicht wird. Eigene itzStats-Empfehlung zur Kontrolle, keine Herstellerfrist. Nicht pauschal ölen, fetten, nachspannen, zerlegen oder Teile ersetzen. Modellanleitung und Druckermeldungen beachten; bei unbekannter Wartungshistorie keinen falschen Status anzeigen.","en":"Every 250 print hours or 3 calendar months, whichever comes first. itzStats inspection recommendation, not a manufacturer interval. Do not prescribe blanket lubrication, tension adjustment, disassembly or replacement. Follow model documentation and printer alerts; unknown maintenance history stays unknown."},"checks":{"de":["Lüfter und Lüftungsöffnungen auf Staub oder Blockaden prüfen"],"en":["Inspect fans and vents for dust or blockage"]}},{"id":"extruder","label":{"de":"Düse und Extruder kontrollieren","en":"Inspect nozzle and extruder"},"trigger":{"kind":"any_of","intervals":[{"kind":"print_hours","min":250,"max":250},{"kind":"calendar_months","min":3,"max":3}]},"note":{"de":"250 Druckstunden oder 3 Monate, je nachdem was zuerst erreicht wird. Eigene itzStats-Empfehlung zur Kontrolle, keine Herstellerfrist. Nicht pauschal ölen, fetten, nachspannen, zerlegen oder Teile ersetzen. Modellanleitung und Druckermeldungen beachten; bei unbekannter Wartungshistorie keinen falschen Status anzeigen.","en":"Every 250 print hours or 3 calendar months, whichever comes first. itzStats inspection recommendation, not a manufacturer interval. Do not prescribe blanket lubrication, tension adjustment, disassembly or replacement. Follow model documentation and printer alerts; unknown maintenance history stays unknown."},"checks":{"de":["Düse, Extruder und Filamentführung auf Rückstände oder Verschleiß prüfen"],"en":["Inspect nozzle, extruder and filament path for residue or wear"]}},{"id":"bed","label":{"de":"Druckbett und Innenraum prüfen","en":"Inspect build plate and chamber"},"trigger":{"kind":"any_of","intervals":[{"kind":"print_hours","min":250,"max":250},{"kind":"calendar_months","min":3,"max":3}]},"note":{"de":"250 Druckstunden oder 3 Monate, je nachdem was zuerst erreicht wird. Eigene itzStats-Empfehlung zur Kontrolle, keine Herstellerfrist. Nicht pauschal ölen, fetten, nachspannen, zerlegen oder Teile ersetzen. Modellanleitung und Druckermeldungen beachten; bei unbekannter Wartungshistorie keinen falschen Status anzeigen.","en":"Every 250 print hours or 3 calendar months, whichever comes first. itzStats inspection recommendation, not a manufacturer interval. Do not prescribe blanket lubrication, tension adjustment, disassembly or replacement. Follow model documentation and printer alerts; unknown maintenance history stays unknown."},"checks":{"de":["Druckbett und Innenraum auf Rückstände prüfen"],"en":["Inspect build plate and chamber for debris"]}}]},{"id":"prusa-xl","brand":"Prusa","models":["XL"],"tasks":[{"id":"inspection","label":{"de":"Mechanik und Komponenten prüfen","en":"Inspect mechanics and components"},"trigger":{"kind":"print_hours","min":200,"max":300},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-xl_401237"},{"id":"linear_rails","label":{"de":"Linearschienen warten","en":"Service linear rails"},"trigger":{"kind":"calendar_months","min":3,"max":6},"note":{"de":"Nur das dafür vorgesehene Schmierset verwenden.","en":"Use the dedicated linear rail lubrication kit."},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-xl_401237"},{"id":"z_screw","label":{"de":"Z-Spindeln schmieren","en":"Lubricate Z lead screws"},"trigger":{"kind":"print_hours","min":500,"max":500},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-xl_401237"}]},{"id":"prusa-core-one","brand":"Prusa","models":["CORE One","CORE One+"],"tasks":[{"id":"inspection","label":{"de":"Achsen, Riemen und Extruder kontrollieren","en":"Inspect axes, belts and extruder"},"trigger":{"kind":"print_hours","min":200,"max":200},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-core-one_829710"},{"id":"linear_rail","label":{"de":"X-Linearschiene schmieren","en":"Lubricate X linear rail"},"trigger":{"kind":"calendar_months","min":3,"max":6},"note":{"de":"Separates Linearschienen-Schmierset verwenden.","en":"Use the dedicated linear rail lubrication kit."},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-core-one_829710"},{"id":"y_rods","label":{"de":"Y-Führungen warten","en":"Service Y smooth rods"},"trigger":{"kind":"print_hours","min":200,"max":200},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-core-one_829710"}]},{"id":"prusa-core-one-l","brand":"Prusa","models":["CORE One L"],"tasks":[{"id":"inspection","label":{"de":"Achsen, Riemen und Extruder kontrollieren","en":"Inspect axes, belts and extruder"},"trigger":{"kind":"print_hours","min":200,"max":200},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-core-one-l_970074"},{"id":"linear_rail","label":{"de":"X-Linearschiene schmieren","en":"Lubricate X linear rail"},"trigger":{"kind":"calendar_months","min":3,"max":6},"note":{"de":"Separates Linearschienen-Schmierset verwenden.","en":"Use the dedicated linear rail lubrication kit."},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-core-one-l_970074"},{"id":"y_rods","label":{"de":"Y-Führungen warten","en":"Service Y smooth rods"},"trigger":{"kind":"print_hours","min":200,"max":200},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-core-one-l_970074"},{"id":"electronics","label":{"de":"Elektrische Steckverbinder prüfen","en":"Inspect electrical connectors"},"trigger":{"kind":"print_hours","min":600,"max":800},"note":{"de":"Nur ausgeschaltet und netzgetrennt nach Herstelleranleitung.","en":"Power off and unplug; follow manufacturer instructions."},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-core-one-l_970074"}]},{"id":"prusa-mk4","brand":"Prusa","models":["MK4","MK4S","MK3.9","MK3.9S"],"tasks":[{"id":"inspection","label":{"de":"Achsen, Riemen und Extruder prüfen","en":"Inspect axes, belts and extruder"},"trigger":{"kind":"print_hours","min":200,"max":200},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-mk4-s-mk3-9-s_419000"},{"id":"rods","label":{"de":"Glatte Führungsstangen warten","en":"Service smooth rods"},"trigger":{"kind":"print_hours","min":200,"max":200},"note":{"de":"Z-Gewindespindeln und Trapezmuttern nicht schmieren.","en":"Do not lubricate Z lead screws or trapezoid nuts."},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-mk4-s-mk3-9-s_419000"},{"id":"electronics","label":{"de":"Elektrische Steckverbinder prüfen","en":"Inspect electrical connectors"},"trigger":{"kind":"print_hours","min":600,"max":800},"note":{"de":"Nur ausgeschaltet und netzgetrennt nach Herstelleranleitung.","en":"Power off and unplug; follow manufacturer instructions."},"source":"https://help.prusa3d.com/article/regular-printer-maintenance-mk4-s-mk3-9-s_419000"}]},{"id":"prusa-mini","brand":"Prusa","models":["MINI","MINI+"],"tasks":[{"id":"rods","label":{"de":"Glatte Führungsstangen warten","en":"Service smooth rods"},"trigger":{"kind":"print_hours","min":200,"max":200},"note":{"de":"Z-Gewindespindel und Trapezmutter nicht schmieren.","en":"Do not lubricate the Z lead screw or trapezoid nut."},"source":"https://help.prusa3d.com/article/regular-maintenance-mini-mini_133222"}]},{"id":"snapmaker-u1","brand":"Snapmaker","models":["U1"],"tasks":[{"id":"linear","label":{"de":"Linearlager und Wellen warten","en":"Service linear shafts and bearings"},"trigger":{"kind":"calendar_months","min":1,"max":1},"source":"https://wiki.snapmaker.com/en/snapmaker_u1/troubleshooting/Core_Components_Maintenance_Guide.md"},{"id":"carbon","label":{"de":"X-Carbonführung reinigen","en":"Clean X carbon rods"},"trigger":{"kind":"calendar_months","min":1,"max":1},"note":{"de":"Carbonführung nicht ölen oder fetten.","en":"Never oil or grease carbon rods."},"source":"https://wiki.snapmaker.com/en/snapmaker_u1/troubleshooting/Core_Components_Maintenance_Guide.md"},{"id":"z_screw","label":{"de":"Spindeln und Muttern warten","en":"Service lead screws and nuts"},"trigger":{"kind":"calendar_months","min":3,"max":3},"source":"https://wiki.snapmaker.com/en/snapmaker_u1/troubleshooting/Core_Components_Maintenance_Guide.md"},{"id":"tool_coupling","label":{"de":"Stahlstifte und Kugeln warten","en":"Service steel pins and balls"},"trigger":{"kind":"calendar_months","min":3,"max":3},"source":"https://wiki.snapmaker.com/en/snapmaker_u1/troubleshooting/Core_Components_Maintenance_Guide.md"},{"id":"belts","label":{"de":"Riemen prüfen","en":"Inspect belts"},"trigger":{"kind":"calendar_months","min":1,"max":1},"source":"https://wiki.snapmaker.com/en/snapmaker_u1/troubleshooting/Core_Components_Maintenance_Guide.md"},{"id":"contacts","label":{"de":"Pogo-Kontakte reinigen","en":"Clean pogo contacts"},"trigger":{"kind":"calendar_months","min":4,"max":6},"source":"https://wiki.snapmaker.com/en/snapmaker_u1/troubleshooting/Core_Components_Maintenance_Guide.md"}]},{"id":"anycubic-kobra-3","brand":"Anycubic","models":["Kobra 3","Kobra 3 Combo"],"tasks":[{"id":"xy","label":{"de":"X/Y-Metallführungen warten","en":"Service X/Y metal guides"},"trigger":{"kind":"calendar_months","min":1,"max":1},"source":"https://wiki.anycubic.com/kobra-3-combo/anycubic_kobra_3_user_manual-en-v1.2-20240529.pdf#page=28"},{"id":"z","label":{"de":"Z-Spindeln warten","en":"Service Z lead screws"},"trigger":{"kind":"calendar_months","min":3,"max":3},"source":"https://wiki.anycubic.com/kobra-3-combo/anycubic_kobra_3_user_manual-en-v1.2-20240529.pdf#page=28"}]},{"id":"anycubic-kobra-3-v2","brand":"Anycubic","models":["Kobra 3 V2","Kobra 3 V2 Combo"],"tasks":[{"id":"xy","label":{"de":"X/Y-Metallführungen warten","en":"Service X/Y metal guides"},"trigger":{"kind":"calendar_months","min":1,"max":1},"source":"https://wiki.anycubic.com/k3-v2/Anycubic%20Kobra%203%20V2%20combo%20User%20Manual-EN-V1.0.pdf#page=31"},{"id":"z","label":{"de":"Z-Spindeln warten","en":"Service Z lead screws"},"trigger":{"kind":"calendar_months","min":3,"max":3},"source":"https://wiki.anycubic.com/k3-v2/Anycubic%20Kobra%203%20V2%20combo%20User%20Manual-EN-V1.0.pdf#page=31"}]},{"id":"anycubic-kobra-3-max","brand":"Anycubic","models":["Kobra 3 Max","Kobra 3 Max Combo"],"tasks":[{"id":"xy","label":{"de":"X/Y-Metallführungen warten","en":"Service X/Y metal guides"},"trigger":{"kind":"calendar_months","min":1,"max":1},"source":"https://wiki.anycubic.com/k3-max/%E8%AF%B4%E6%98%8E%E4%B9%A6/anycubic_kobra_3_max_combo_user_manual-de-v1.0.pdf#page=33"},{"id":"z","label":{"de":"Z-Spindeln warten","en":"Service Z lead screws"},"trigger":{"kind":"calendar_months","min":3,"max":3},"source":"https://wiki.anycubic.com/k3-max/%E8%AF%B4%E6%98%8E%E4%B9%A6/anycubic_kobra_3_max_combo_user_manual-de-v1.0.pdf#page=33"}]},{"id":"anycubic-kobra-x","brand":"Anycubic","models":["Kobra X"],"tasks":[{"id":"x","label":{"de":"X-Führung prüfen","en":"Inspect X guide"},"trigger":{"kind":"calendar_months","min":1,"max":1},"source":"https://wiki.anycubic.com/en/fdm-3d-printer/anycubic-kobra-x/maintenance-recommendations"},{"id":"y","label":{"de":"Y-Führungen prüfen","en":"Inspect Y guides"},"trigger":{"kind":"calendar_months","min":1,"max":1},"source":"https://wiki.anycubic.com/en/fdm-3d-printer/anycubic-kobra-x/maintenance-recommendations"},{"id":"y_lube","label":{"de":"Y-Führungen warten","en":"Service Y guides"},"trigger":{"kind":"calendar_months","min":2,"max":3},"source":"https://wiki.anycubic.com/en/fdm-3d-printer/anycubic-kobra-x/maintenance-recommendations"},{"id":"z","label":{"de":"Z-Spindel warten","en":"Service Z lead screw"},"trigger":{"kind":"calendar_months","min":3,"max":3},"source":"https://wiki.anycubic.com/en/fdm-3d-printer/anycubic-kobra-x/maintenance-recommendations"},{"id":"y_deep","label":{"de":"Y-Führungen vertieft warten","en":"Deep service Y guides"},"trigger":{"kind":"calendar_months","min":6,"max":12},"note":{"de":"Hersteller nennt auch längere Intervalle, je nach Nutzung.","en":"Manufacturer also allows longer intervals depending on use."},"source":"https://wiki.anycubic.com/en/fdm-3d-printer/anycubic-kobra-x/maintenance-recommendations"}]},{"id":"anycubic-kobra-s1","brand":"Anycubic","models":["Kobra S1","Kobra S1 Combo"],"tasks":[{"id":"z","label":{"de":"Z-Spindeln warten","en":"Service Z lead screws"},"trigger":{"kind":"calendar_months","min":3,"max":3},"source":"https://wiki.anycubic.com/pt-br/fdm-3d-printer/kobra-s1-combo/maintenance-recommendations"}]},{"id":"creality-k2","brand":"Creality","models":["K2","K2 Combo"],"tasks":[{"id":"xyz","label":{"de":"XYZ-Führungen und Spindeln warten","en":"Service XYZ guides and lead screws"},"trigger":{"kind":"print_hours","min":300,"max":300},"source":"https://wiki.creality.com/products/fully-enclosed/k2/%E5%A4%9A%E8%AF%AD%E7%A7%8D%E8%AF%B4%E6%98%8E%E4%B9%A6/k2-sm-001_%E8%AF%B4%E6%98%8E%E4%B9%A6%28%E8%8B%B1%E6%96%87%29.pdf#page=28"},{"id":"filter","label":{"de":"Luftfilter ersetzen","en":"Replace air filter"},"trigger":{"kind":"print_hours","min":300,"max":300},"source":"https://wiki.creality.com/products/fully-enclosed/k2/%E5%A4%9A%E8%AF%AD%E7%A7%8D%E8%AF%B4%E6%98%8E%E4%B9%A6/k2-sm-001_%E8%AF%B4%E6%98%8E%E4%B9%A6%28%E8%8B%B1%E6%96%87%29.pdf#page=28"},{"id":"calibration","label":{"de":"Kalibrierung durchführen","en":"Run calibration"},"trigger":{"kind":"print_hours","min":300,"max":300},"source":"https://wiki.creality.com/products/fully-enclosed/k2/%E5%A4%9A%E8%AF%AD%E7%A7%8D%E8%AF%B4%E6%98%8E%E4%B9%A6/k2-sm-001_%E8%AF%B4%E6%98%8E%E4%B9%A6%28%E8%8B%B1%E6%96%87%29.pdf#page=28"}]},{"id":"creality-k2-pro","brand":"Creality","models":["K2 Pro","K2 Pro Combo"],"tasks":[{"id":"xyz","label":{"de":"XYZ-Führungen und Spindeln warten","en":"Service XYZ guides and lead screws"},"trigger":{"kind":"print_hours","min":300,"max":300},"source":"https://cdn.creality.com/ow/official/d5e60536-b346-4f71-b7a1-e6dc23e854f4.pdf#page=27"},{"id":"filter","label":{"de":"Luftfilter ersetzen","en":"Replace air filter"},"trigger":{"kind":"print_hours","min":300,"max":300},"source":"https://cdn.creality.com/ow/official/d5e60536-b346-4f71-b7a1-e6dc23e854f4.pdf#page=27"},{"id":"calibration","label":{"de":"Kalibrierung durchführen","en":"Run calibration"},"trigger":{"kind":"print_hours","min":300,"max":300},"source":"https://cdn.creality.com/ow/official/d5e60536-b346-4f71-b7a1-e6dc23e854f4.pdf#page=27"}]},{"id":"elegoo-centauri-carbon-2","brand":"Elegoo","models":["Centauri Carbon 2","Centauri Carbon 2 Combo"],"tasks":[{"id":"filter","label":{"de":"Luftfilter ersetzen","en":"Replace air filter"},"trigger":{"kind":"calendar_months","min":3,"max":3},"source":"https://wiki.elegoo.com/en/centauri-carbon-2-combo/errorcode-109"}]},{"id":"qidi-q2","brand":"QIDI","models":["Q2"],"tasks":[{"id":"xy","label":{"de":"X/Y-Führungen warten","en":"Service X/Y linear shafts"},"trigger":{"kind":"calendar_days","min":14,"max":28},"source":"https://wiki.qidi3d.com/en/Q2/Maintenance-Manual"},{"id":"z","label":{"de":"Z-Spindeln warten","en":"Service Z lead screws"},"trigger":{"kind":"calendar_months","min":1,"max":3},"source":"https://wiki.qidi3d.com/en/Q2/Maintenance-Manual"}]},{"id":"flashforge-5m","brand":"Flashforge","models":["Adventurer 5M"],"tasks":[{"id":"guides","label":{"de":"Führungen ölen","en":"Lubricate guides"},"trigger":{"kind":"print_hours","min":200,"max":200},"source":"https://wiki.flashforge.com/resource/adventurer_series_manual/adventurer_5m_manual.pdf#page=32"},{"id":"filter","label":{"de":"Filtermatte ersetzen","en":"Replace filter pad"},"trigger":{"kind":"print_hours","min":300,"max":300},"source":"https://wiki.flashforge.com/resource/adventurer_series_manual/adventurer_5m_manual.pdf#page=32"}]},{"id":"flashforge-5m-pro","brand":"Flashforge","models":["Adventurer 5M Pro"],"tasks":[{"id":"guides","label":{"de":"Führungen ölen","en":"Lubricate guides"},"trigger":{"kind":"print_hours","min":200,"max":200},"source":"https://en.fss.flashforge.com/10000/software/4892622695700e4b7c43122b26d55ca9.pdf#page=31"},{"id":"filter","label":{"de":"Filtermatte ersetzen","en":"Replace filter pad"},"trigger":{"kind":"print_hours","min":300,"max":300},"source":"https://en.fss.flashforge.com/10000/software/4892622695700e4b7c43122b26d55ca9.pdf#page=31"}]}]`

type maintenanceMark struct {
 At int64
 Seconds int64
}
type maintenanceEntry struct {
 SN, Profile string
 Marks map[string]maintenanceMark
}
type maintenanceProfile struct {
 ID string
 Brand string
 Models []string
 Tasks []struct{ ID string; Label struct{ DE string }; Trigger maintenanceTrigger }
}
var maintenanceMu sync.Mutex

func maintenanceProfiles() []maintenanceProfile {
 var p []maintenanceProfile
 if err := json.Unmarshal([]byte(maintenanceCatalog), &p); err != nil { panic(err) }
 return p
}
func maintenanceDevice(sn string) bool {
 for _, d := range rows[Device]("devices") { if d.SN == sn { return true } }
 return false
}
// A known brand and an exact model name are required; custom nicknames never
// guess at a manufacturer's lubrication or replacement schedule.
func maintenanceAutoProfile(d Device) string {
 name := strings.ToLower(strings.TrimSpace(d.Name))
 brand := strings.ToLower(strings.TrimSpace(d.Brand))
 for _, p := range maintenanceProfiles() {
  if p.Brand == "" { continue }
  pb := strings.ToLower(p.Brand)
  for _, model := range p.Models {
   model = strings.ToLower(model)
   if (brand == pb && (name == model || name == pb+" "+model)) ||
    (brand == "moonraker" && name == pb+" "+model) { return p.ID }
  }
 }
 return "generic-fdm"
}
func maintenanceNormalize(e maintenanceEntry) maintenanceEntry {
 if e.Marks == nil { e.Marks = map[string]maintenanceMark{} }
 // Older versions confirmed the entire inspection as a single task. Keep that
 // baseline for all five checks, without overwriting newer individual marks.
 if e.Profile == "generic-fdm" {
  if old,ok:=e.Marks["general_inspection"];ok{
   for _,p:=range maintenanceProfiles(){if p.ID=="generic-fdm"{for _,t:=range p.Tasks{
    if _,exists:=e.Marks[t.ID];!exists{e.Marks[t.ID]=old}
   }}}
  }
 }
 return e
}
func maintenanceEntryFor(sn string) maintenanceEntry {
 for _, e := range rows[maintenanceEntry]("maintenance") { if e.SN == sn { return maintenanceNormalize(e) } }
 for _, d := range rows[Device]("devices") { if d.SN == sn { return maintenanceEntry{SN:sn,Profile:maintenanceAutoProfile(d),Marks:map[string]maintenanceMark{}} } }
 return maintenanceEntry{SN:sn, Profile:"generic-fdm", Marks:map[string]maintenanceMark{}}
}
func maintenanceSeconds(sn string) int64 {
 var total int64
 for _, job := range rows[Job]("jobs") { if job.SN == sn && job.Seconds > 0 { total += job.Seconds } }
 return total
}
func maintenanceRequest(op string, d Device) (any,error) {
 maintenanceMu.Lock()
 defer maintenanceMu.Unlock()
 if op == "maintenanceState" {
  entries:=[]maintenanceEntry{}
  for _,d:=range rows[Device]("devices"){entries=append(entries,maintenanceEntryFor(d.SN))}
  return map[string]any{"Catalog":json.RawMessage(maintenanceCatalog),"Entries":entries},nil
 }
 if !maintenanceDevice(d.SN) { return nil,fmt.Errorf("Drucker nicht eingerichtet") }
 e := maintenanceEntryFor(d.SN)
 if op == "maintenanceSelect" {
  for _, p := range maintenanceProfiles() {
   if p.ID == d.Name {
    if e.Profile != p.ID { e.Profile = p.ID; e.Marks = map[string]maintenanceMark{} }
    return true,save("maintenance",d.SN,e)
   }
  }
  return nil,fmt.Errorf("Wartungsprofil unbekannt")
 }
 if op == "maintenanceDone" {
  // Retain compatibility with clients that confirmed the old combined task.
  if e.Profile=="generic-fdm" && d.Name=="general_inspection" {
   mark:=maintenanceMark{time.Now().Unix(),maintenanceSeconds(d.SN)}
   e.Marks["general_inspection"]=mark
   for _,p:=range maintenanceProfiles(){if p.ID==e.Profile{for _,task:=range p.Tasks{e.Marks[task.ID]=mark}}}
   return true,save("maintenance",d.SN,e)
  }
  for _, p := range maintenanceProfiles() {
   if p.ID != e.Profile { continue }
   for _, task := range p.Tasks {
    if task.ID != d.Name { continue }
    if e.Marks == nil { e.Marks = map[string]maintenanceMark{} }
    e.Marks[task.ID]=maintenanceMark{time.Now().Unix(),maintenanceSeconds(d.SN)}
    return true,save("maintenance",d.SN,e)
   }
  }
 }
 return nil,fmt.Errorf("Wartungsaufgabe unbekannt")
}

type maintenanceTrigger struct{
 Kind string
 Min,Max int
 Intervals []maintenanceTrigger
}
func maintenanceMonth(t time.Time,n int)time.Time{
 first:=time.Date(t.Year(),t.Month(),1,t.Hour(),t.Minute(),t.Second(),0,t.Location()).AddDate(0,n,0)
 last:=first.AddDate(0,1,-1).Day()
 return first.AddDate(0,0,min(t.Day(),last)-1)
}
func maintenanceReached(tr maintenanceTrigger,m maintenanceMark,seconds int64,now time.Time)bool{
 if m.At<=0||m.At>now.Unix(){return false}
 base:=time.Unix(m.At,0).In(now.Location())
 switch tr.Kind{
 case "print_hours":return seconds>=m.Seconds && seconds-m.Seconds>=int64(tr.Min)*3600
 case "calendar_days":return !now.Before(base.AddDate(0,0,tr.Min))
 case "calendar_months":return !now.Before(maintenanceMonth(base,tr.Min))
 case "any_of":
  for _,i:=range tr.Intervals{if maintenanceReached(i,m,seconds,now){return true}}
 }
 return false
}
// Only confirmed baselines can trigger reminders. A maintenance window starts at
// the manufacturer's earliest recommended interval, not an invented deadline.
func maintenanceReminders(s *NotificationState,jobs []Job,now time.Time)[]Notification{
 maintenanceMu.Lock()
 defer maintenanceMu.Unlock()
 totals:=map[string]int64{}
 for _,j:=range jobs{if j.Seconds>0{totals[j.SN]+=j.Seconds}}
 names:=map[string]string{}
 for _,d:=range rows[Device]("devices"){names[d.SN]=d.Name}
 notified:=map[string]int64{}
 fresh:=[]Notification{}
 profiles:=maintenanceProfiles()
 for _,e:=range rows[maintenanceEntry]("maintenance"){
  e=maintenanceNormalize(e)
  name,ok:=names[e.SN];if !ok{continue}
  for _,p:=range profiles{if p.ID!=e.Profile{continue}
   for _,task:=range p.Tasks{
    mark,ok:=e.Marks[task.ID];if !ok{continue}
    key:=e.SN+"/"+e.Profile+"/"+task.ID
    label:=task.Label.DE
    // A migrated combined inspection should not produce five simultaneous reminders.
    if old,ok:=e.Marks["general_inspection"];p.ID=="generic-fdm"&&ok&&old==mark {
     key=e.SN+"/"+e.Profile+"/general_inspection"
     label="Allgemeine Sicht- und Funktionsprüfung"
     if notified[key]==mark.At { continue }
    }
    if s.MaintenanceNotified[key]==mark.At{notified[key]=mark.At;continue}
    if maintenanceReached(task.Trigger,mark,totals[e.SN],now){
     notified[key]=mark.At
     fresh=append(fresh,Notification{Title:"Wartung prüfen",Text:name+": "+label+". Bitte Wartungsübersicht und Modellanleitung beachten.",At:now.Unix()})
    }
   }
  }
 }
 s.MaintenanceNotified=notified
 s.Events=append(fresh,s.Events...)
 if len(s.Events)>150{s.Events=s.Events[:150]}
 return fresh
}

