package database

import (
	"context"
	data2 "habitton/internal/data"
	"strconv"
	"time"

	"github.com/nsf/termbox-go"
	"github.com/pabloduke/naviterm/data"
	"github.com/pabloduke/naviterm/data/color"
	"go.mongodb.org/mongo-driver/bson"
)

func ListAll(db *MongoDB) []data.MenuItem {
	activeWindows, err := listAll(context.Background(), nil, db)
	if err != nil {
		panic(err)
	}

	windowMap := make(map[string]int64) // key: string, value: int
	for _, window := range activeWindows {
		windowMap[window.Title] = window.ActiveTime + windowMap[window.Title]
	}

	y := 0
	termbox.Clear(termbox.ColorDefault, termbox.ColorDefault)
	listAll := []data.MenuItem{}

	for title, ttime := range windowMap {
		ttime /= 1000
		ttime /= 60
		//naviterm.PrintText(x, y, title+": "+strconv.FormatInt(ttime, 10))

		y++
		listAll = append(
			listAll,
			data.MenuItem{
				Name:  title + ": " + strconv.FormatInt(ttime, 10),
				Color: color.WHITE,
			},
		)
	}

	return listAll
}

func listAll(ctx context.Context, cancel context.CancelFunc, db *MongoDB) ([]data2.ActiveWindowData, error) {
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := db.Database.Collection("active_windows").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var results []data2.ActiveWindowData

	for cur.Next(ctx) {
		var event data2.ActiveWindowData
		err := cur.Decode(&event)
		if err != nil {
			return nil, err
		}
		results = append(results, event)
	}

	return results, nil
}
