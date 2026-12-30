package main

import (
	"encoding/json"
	"strings"
	"sync"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// The printer names its own model in the answer to the version query. Serial
// numbers identify the older models, as listed in Bambu Lab's documentation:
// https://wiki.bambulab.com/en/general/find-sn
var bambuSerialModels = map[string]string{
	"00M": "X1 Carbon", "00W": "X1", "01P": "P1S", "01S": "P1P", "030": "A1 mini", "039": "A1",
}

const bambuModelBucket = "printerModels"

type bambuModelEntry struct{ SN, Model string }

var bambuModels sync.Map

func requestModel(c mqtt.Client, sn string) {
	c.Publish("device/"+sn+"/request", 0, false, `{"info":{"sequence_id":"1","command":"get_version"}}`)
}

func bambuModelFrom(b []byte) string {
	var msg struct {
		Info struct {
			Module []struct {
				Product string `json:"product_name"`
			} `json:"module"`
		} `json:"info"`
	}
	if json.Unmarshal(b, &msg) != nil {
		return ""
	}
	for _, m := range msg.Info.Module {
		// Units such as the AMS report their own product name.
		if model, ok := strings.CutPrefix(strings.TrimSpace(m.Product), "Bambu Lab "); ok && bambuProfileFor(model) != "" {
			return model
		}
	}
	return ""
}

func noteBambuModel(sn string, b []byte) {
	model := bambuModelFrom(b)
	if model == "" {
		return
	}
	if old, _ := bambuModels.Load(sn); old == model {
		return
	}
	if save(bambuModelBucket, sn, bambuModelEntry{sn, model}) == nil {
		bambuModels.Store(sn, model)
	}
}

func bambuModel(sn string) string {
	for _, e := range rows[bambuModelEntry](bambuModelBucket) {
		if e.SN == sn {
			return e.Model
		}
	}
	if len(sn) < 15 {
		return ""
	}
	return bambuSerialModels[strings.ToUpper(sn[:3])]
}

func bambuProfileFor(model string) string {
	if model == "" {
		return ""
	}
	for _, p := range maintenanceProfiles() {
		if p.Brand != "Bambu Lab" {
			continue
		}
		for _, m := range p.Models {
			if strings.EqualFold(m, model) {
				return p.ID
			}
		}
	}
	return ""
}

func maintenanceBambuProfile(sn string) string { return bambuProfileFor(bambuModel(sn)) }
