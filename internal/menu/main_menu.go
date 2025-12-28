package menu

import (
	"github.com/pabloduke/naviterm/data"
	"github.com/pabloduke/naviterm/data/color"
)

func MainMenu() data.Menu {
	return data.Menu{
		Title:      "Habitton",
		TitleColor: color.WHITE,
		MenuItems: []data.MenuItem{
			ListAllMenuItem(),
			QuiteMenuItem(),
		},
		BorderColor: color.WHITE,
		Vpad:        1,
		Hpad:        4,
		IsNumbered:  true,
	}
}

func ListAllMenuItem() data.MenuItem {
	return data.MenuItem{
		Name:  "List all",
		Color: color.WHITE,
	}
}

func QuiteMenuItem() data.MenuItem {
	return data.MenuItem{
		Name:  "Quit",
		Color: color.WHITE,
	}
}
