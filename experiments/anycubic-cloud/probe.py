"""Experimental REST-only Anycubic cloud probe. No credentials are bundled."""
import getpass
import hashlib
import json
import secrets
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid

ROOT = "https://cloud-universe.anycubic.com/p/p/workbench/api"

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None

def request_headers(app_id, secret, token, timestamp, nonce):
    version = "1.0.0"
    sig = hashlib.md5((app_id + timestamp + version + secret + nonce + app_id).encode()).hexdigest()
    return {"Xx-Device-Type":"web", "Xx-Is-Cn":"1", "Xx-Nonce":nonce,
            "Xx-Signature":sig, "Xx-Timestamp":timestamp, "Xx-Version":version,
            "Content-Type":"application/json", "XX-Token":token, "XX-LANGUAGE":"US",
            "Origin":"https://uc.makeronline.com",
            "User-Agent":"itzStats Cloud capability test"}

def api(path, creds, params=None):
    if path not in ("/user/profile/userInfo", "/work/printer/getPrinters", "/work/project/getProjects"):
        raise ValueError("Endpoint not permitted")
    url = ROOT + path + ("?" + urllib.parse.urlencode(params) if params else "")
    headers = request_headers(*creds, str(int(time.time()*1000)), str(uuid.uuid1(node=secrets.randbits(48) | (1 << 40))))
    req = urllib.request.Request(url, headers=headers, method="GET")
    with urllib.request.build_opener(NoRedirect()).open(req, timeout=20) as res:
        raw = res.read(8*1024*1024+1)
    if len(raw)>8*1024*1024:
        raise ValueError("Response too large")
    doc = json.loads(raw)
    if not isinstance(doc, dict) or doc.get("data") is None:
        raise ValueError("Cloud response contains no data")
    return doc["data"]

def obj(x):
    if isinstance(x,str):
        try: x=json.loads(x)
        except (ValueError,TypeError): return {}
    return x if isinstance(x,dict) else {}

def records(x):
    return [v for v in x if isinstance(v,dict)] if isinstance(x,list) else []

def fields(obj, names):
    return {k:obj[k] for k in names if k in obj and isinstance(obj[k],(str,int,float,bool))}

def summarise(printers, jobs):
    output=[]
    for p in records(printers):
        if p.get("id") is None: continue
        boxes=p.get("multi_color_box")
        if isinstance(boxes,dict): boxes=[boxes]
        entry=fields(p,("model","device_status","is_printing","material_used","print_totaltime"))
        entry["ace"]=[]
        for box in records(boxes):
            b=fields(box,("model_id","loaded_slot"))
            b["slots"]=[fields(slot,("index","type","sku","edit_status")) for slot in records(box.get("slots"))]
            for slot,raw in zip(b["slots"],records(box.get("slots"))):
                color=raw.get("color")
                if isinstance(color,list) and len(color)==3 and all(isinstance(v,int) and 0<=v<=255 for v in color): slot["rgb"]=color
            entry["ace"].append(b)
        recent=next((j for j in records(jobs) if j.get("printer_id") is not None and str(j["printer_id"])==str(p["id"])),None)
        if recent:
            job=fields(recent,("print_status","progress","print_time","remain_time","pause"))
            actual=obj(recent.get("settings")).get("supplies_usage")
            job["actual_material_mm"]=actual if isinstance(actual,(int,float)) and not isinstance(actual,bool) and actual>=0 else None
            paint=records(obj(recent.get("slice_param")).get("paint_infos"))
            job["planned_material"]=[fields(v,("paint_index","material_type","filament_used")) for v in paint]
            entry["latest_job"]=job
        output.append(entry)
    return output

def main():
    print("itzStats – Anycubic Cloud / Nur Lesetest (Europa)")
    print("Nur eigene, autorisierte API-Zugangsdaten. Keine Passwörter oder CN-Codes.")
    creds=(getpass.getpass("Autorisierte App-ID: "),getpass.getpass("Autorisierter App-Secret: "),getpass.getpass("Web-Sitzungstoken: "))
    if not all(creds):
        print("Abbruch: Zugangsdaten fehlen."); return 1
    try:
        account=api("/user/profile/userInfo",creds)
        if not isinstance(account,dict) or account.get("id") is None:
            print("Anmeldung nicht bestätigt."); return 1
        printers=api("/work/printer/getPrinters",creds)
        jobs=api("/work/project/getProjects",creds,{"page":1,"limit":100})
        if not isinstance(printers,list) or not isinstance(jobs,list): raise ValueError("Unknown schema")
        print(json.dumps(summarise(printers,jobs),ensure_ascii=False,indent=2))
        print("Fertig. Keine Rohdaten, Tokens oder Kontodaten ausgegeben.")
        return 0
    except urllib.error.HTTPError as ex:
        print("HTTP-Fehler:",ex.code)
    except (OSError,ValueError,TypeError):
        print("Cloud nicht erreichbar oder Antwort nicht auswertbar.")
    return 1

if __name__=="__main__":
    raise SystemExit(main())
