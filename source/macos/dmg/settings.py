# Einstellungen für dmgbuild: das übliche Fenster „App in Programme ziehen“.
# Aufruf in finish.sh mit -D app=PFAD und -D assets=ORDNER.
app = defines["app"]  # noqa: F821 (stellt dmgbuild bereit)
assets = defines["assets"]  # noqa: F821

format = "UDZO"
filesystem = "HFS+"
files = [(app, "itzStats.app")]
symlinks = {"Programme": "/Applications"}
icon = assets + "/../../branding/itzStats.icns"
background = assets + "/background.png"  # background@2x.png wird automatisch ergänzt

window_rect = ((200, 160), (660, 448))
default_view = "icon-view"
show_status_bar = show_tab_view = show_toolbar = show_pathbar = show_sidebar = False
icon_size = 128
text_size = 14
icon_locations = {"itzStats.app": (165, 225), "Programme": (495, 225)}
