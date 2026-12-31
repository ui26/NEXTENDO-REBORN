module github.com/NextendoNetwork/mario-tennis-aces

go 1.23.0

require github.com/NextendoNetwork/nextendo-nex v0.1.2

// Local dev: build the core from the neighboring checkout instead of the
// frozen module-cache copy. Same pattern as arms-mythrax on the VPS.
replace github.com/NextendoNetwork/nextendo-nex => ../nextendo-nex

require (
	github.com/klauspost/compress v1.17.9 // indirect
	github.com/lxzan/gws v1.10.0 // indirect
)
