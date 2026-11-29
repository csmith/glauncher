package assets

import (
	"embed"
	"image"

	xgio "chameth.com/x/ui/gio"
)

//go:embed *.svg
var svgs embed.FS

var icons = xgio.NewIcons(svgs, ".")

func load(name string, size int) image.Image {
	return icons.Icon(name).Image(size)
}

func Arch(size int) image.Image        { return load("arch", size) }
func ArchAlt(size int) image.Image     { return load("arch-alt", size) }
func Calculator(size int) image.Image  { return load("calculator", size) }
func Code(size int) image.Image        { return load("code", size) }
func Error(size int) image.Image       { return load("error", size) }
func File(size int) image.Image        { return load("file", size) }
func Folder(size int) image.Image      { return load("folder", size) }
func Loading(size int) image.Image     { return load("loading", size) }
func Placeholder(size int) image.Image { return load("placeholder", size) }
func Copy(size int) image.Image        { return load("copy", size) }
func Search(size int) image.Image      { return load("search", size) }
