from pathlib import Path

app = Path(defines["app"]).resolve()
files = [str(app)]
symlinks = {"Applications": "/Applications"}

background = str(Path(defines["background"]).resolve())
window_rect = ((100, 100), (600, 400))
icon_size = 88
icon_locations = {app.name: (98, 210), "Applications": (502, 210)}
hide_extensions = [app.name]
show_toolbar = False
show_sidebar = False
