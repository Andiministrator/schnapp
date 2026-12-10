module github.com/Andiministrator/schnapp

go 1.27.4

toolchain go1.27.5

require (
	gioui.org v0.10.3
	github.com/deepteams/webp v1.2.9
	github.com/godbus/dbus/v5 v5.2.4
	golang.org/x/image v0.48.0
	golang.org/x/sys v0.50.0
)

require (
	gioui.org/shader v1.0.9 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	golang.org/x/exp/shiny v0.0.0-20250408133849-7e4ce0ab07d0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

// Gepatchtes Gio im Repo (ADR-0015, third_party/gio-patch.sh).
replace gioui.org => ./third_party/gio
