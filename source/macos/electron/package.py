import os, pathlib, plistlib, shutil, struct, sys
bundle=pathlib.Path(sys.argv[1])
core=pathlib.Path(sys.argv[2])
icon=pathlib.Path(sys.argv[3]).read_bytes()
src=pathlib.Path(__file__).parent
resources=bundle/'Contents/Resources'
app=resources/'app'
app.mkdir(exist_ok=True)
for f in ['main.js','preload.js','package.json']: shutil.copyfile(src/f,app/f)
shutil.copyfile(core, resources/'itzstats-core')
(resources/'itzstats-core').chmod(0o755)
default=resources/'default_app.asar'
if default.exists():default.unlink()
# Use the approved artwork with all native Retina icon representations.
shutil.copyfile(src.parents[1]/'branding'/'itzStats.icns',resources/'itzStats.icns')
(resources/'electron.icns').unlink(missing_ok=True)
for filename in ('itzStats.png','itzStatsTrayTemplate.png','itzStatsTrayTemplate@2x.png'):
    shutil.copyfile(src.parents[1]/'branding'/filename,resources/filename)
p=bundle/'Contents/Info.plist'
with p.open('rb') as f: info=plistlib.load(f)
info.update(CFBundleName='itzStats',CFBundleDisplayName='itzStats',CFBundleIdentifier='de.itzdruckt.itzstats.macos',CFBundleShortVersionString='0.0.0',CFBundleVersion='0.0.0',CFBundleIconFile='itzStats.icns',NSLocalNetworkUsageDescription='itzStats verbindet sich im Heimnetz mit 3D-Druckern und Statistik-Hubs.')
with p.open('wb') as f:plistlib.dump(info,f)
# Electron liefert den Ordner mit dem festen Datum 1980. Ohne neues Datum kann macOS nach
# einem Update das alte Symbol aus dem Zwischenspeicher weiterverwenden.
for folder in (bundle/'Contents',bundle):os.utime(folder)
