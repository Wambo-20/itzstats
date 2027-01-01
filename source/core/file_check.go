package main

// Keep the latest explicit file check on that job, without changing its
// material totals, timestamps, state or identity.
func recordFileCheck(id string, err error) {
 mu.Lock()
 defer mu.Unlock()
 j:=readJob(id)
 if j.ID!=id||id==""||(j.State!="FINISH"&&j.State!="FAILED"){return}
 note:="Dateiprüfung abgeschlossen"
 if err!=nil{note=err.Error()}
 r:=[]rune(note);if len(r)>1800{note=string(r[:1800])}
 j.LastFileCheckNote=note
 j.LastFileCheckAt=now()
 if save("jobs",j.ID,j)==nil {
  if w:=fleet[j.SN];w!=nil&&w.job.ID==j.ID{w.job=j}
 }
}
