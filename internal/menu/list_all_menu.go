package menu

import (
	"github.com/pabloduke/naviterm/data"
	"github.com/pabloduke/naviterm/data/color"
)

func ListAllMenu() data.Menu {
	return data.Menu{
		Title:       "List All",
		TitleColor:  color.WHITE,
		MenuItems:   []data.MenuItem{},
		MaxHeight:   20,
		BorderColor: color.WHITE,
		Vpad:        1,
		Hpad:        4,
		IsNumbered:  false,
	}
}
