import pathlib, plistlib, shutil, struct, sys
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
# ICNS with an image derived from the existing itzStats icon.
icns=b'ic07'+struct.pack('>I',len(icon)+8)+icon
(resources/'itzStats.icns').write_bytes(b'icns'+struct.pack('>I',len(icns)+8)+icns)
p=bundle/'Contents/Info.plist'
with p.open('rb') as f: info=plistlib.load(f)
info.update(CFBundleName='itzStats',CFBundleDisplayName='itzStats',CFBundleIdentifier='de.itzdruckt.itzstats.macos',CFBundleShortVersionString='0.6.17',CFBundleVersion='1',CFBundleIconFile='itzStats.icns',NSLocalNetworkUsageDescription='itzStats verbindet sich im Heimnetz mit 3D-Druckern und Statistik-Hubs.')
with p.open('wb') as f:plistlib.dump(info,f)
