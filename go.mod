module c64dpainter

go 1.22

require (
	github.com/ebitengine/purego v0.10.0
	github.com/jezek/xgb v1.3.1
	golang.org/x/image v0.18.0
	golang.org/x/text v0.16.0
)

replace github.com/ebitengine/purego => ./third_party/purego

replace github.com/jezek/xgb => ./third_party/xgb

replace golang.org/x/image => ./third_party/ximage

replace golang.org/x/text => ./third_party/xtext
