//go:build solution

package main

import (
	"math/rand"
	"time"

	"honnef.co/go/js/dom/v2"
)

var (
	body        *dom.HTMLBodyElement
	canvas      *dom.HTMLCanvasElement
	gopherImage *dom.HTMLImageElement
)

const (
	G              = 1000
	jumpDelta      = 600
	columnHeight   = 300
	columnWidth    = 100
	columnDistance = 500
	columnOffset   = 100

	gopherPosX = 100
)

type column struct{ x, y float64 }

var (
	now time.Duration

	running bool = false

	gopherX float64
	gopherY float64

	gopherVx float64
	gopherVy float64

	columns []column

	width  int
	height int
)

func reset() {
	gopherX = 100
	gopherY = 200

	gopherVx = 200
	gopherVy = 0

	columns = nil
}

func update(dt time.Duration) {
	width = int(body.GetBoundingClientRect().Width())
	height = int(body.GetBoundingClientRect().Height())

	if !running {
		return
	}

	gopherX += dt.Seconds() * gopherVx
	gopherY += dt.Seconds()*gopherVy + G*dt.Seconds()*dt.Seconds()/2
	gopherVy += G * dt.Seconds()

	if gopherY > float64(height) {
		running = false
		return
	}

	if len(columns) != 0 && columns[0].x < -columnWidth {
		columns = columns[1:]
	}

	if len(columns) == 0 || float64(width)-columns[len(columns)-1].x > columnDistance {
		y := columnOffset + rand.Float64()*(float64(height)-2*columnOffset-columnHeight)

		columns = append(columns, column{y: y, x: float64(width)})
	}

	for i := range columns {
		columns[i].x -= dt.Seconds() * gopherVx
	}
}

func render() {
	canvas.SetWidth(width)
	canvas.SetHeight(height)

	ctx := canvas.GetContext2d()
	ctx.ClearRect(0, 0, float64(width), float64(height))

	if !running {
		ctx.SetTextAlign("center")
		ctx.SetFont("60px Inter")
		ctx.FillText("press space to start", float64(width)/2, float64(height)/2, -1)
		return
	}

	ctx.Call("drawImage", gopherImage.Value, gopherPosX, gopherY)

	drawColumn := func(x, y float64) {
		ctx.SetFillStyle("#00FF00")
		ctx.FillRect(x, 0, columnWidth, y)
		ctx.FillRect(x, y+columnHeight, columnWidth, float64(width)-y-columnHeight)
	}

	for _, c := range columns {
		drawColumn(c.x, c.y)
	}
}

func scheduleUpdate() {
	dom.GetWindow().RequestAnimationFrame(func(t time.Duration) {
		if now == 0 {
			now = t
		}

		update(t - now)
		now = t

		render()
		scheduleUpdate()
	})
}

func main() {
	window := dom.GetWindow()
	document := window.Document()

	body = document.GetElementsByTagName("body")[0].(*dom.HTMLBodyElement)
	canvas = document.CreateElement("canvas").(*dom.HTMLCanvasElement)
	body.AppendChild(canvas)

	gopherImage = document.CreateElement("img").(*dom.HTMLImageElement)
	gopherImage.SetAttribute("src", "gopher.png")

	window.AddEventListener("keydown", false, func(e dom.Event) {
		keyboardEvent := e.(*dom.KeyboardEvent)

		if keyboardEvent.Get("code").String() == "Space" {
			if !running {
				reset()
				running = true
			} else {
				gopherVy = -jumpDelta
			}
		}
	})

	render()
	scheduleUpdate()

	select {}
}
