package main

import (
	"BlenderRenderManager/gui"
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed assets/icon-light.png
var iconLightBytes []byte

//go:embed assets/icon-dark.png
var iconDarkBytes []byte

func main() {
	lightIcon := fyne.NewStaticResource("icon-light.png", iconLightBytes)
	darkIcon := fyne.NewStaticResource("icon-dark.png", iconDarkBytes)
	gui.RunMainWindow(lightIcon, darkIcon)
}
