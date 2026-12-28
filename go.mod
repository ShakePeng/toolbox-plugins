module github.com/ShakePeng/toolbox-plugins

go 1.27.3

require (
	github.com/ShakePeng/toolbox/sdk v0.0.0
	github.com/fsnotify/fsnotify v1.9.0
)

require golang.org/x/sys v0.13.0 // indirect

replace github.com/ShakePeng/toolbox/sdk => ./sdk
