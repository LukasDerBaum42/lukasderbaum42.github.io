package main

import (
	"syscall/js"
	"math/rand"
	"time"
	"fmt"
)

var document js.Value

const canvasWidth float64 = 1600
const canvasHeight float64 = 600

var tubeWidth float64 = 50
var birdSize float64 = 50

var spacePressed bool

type tube struct {
	X float64
	Y float64
	height float64
	top float64
	bottom float64
}


type Game struct {
	birdPos float64
	birdVel float64
	score int
	isGameOver bool
	tubes []tube
	
}

func (g *Game) printBird(ctx js.Value) {
	ctx.Call("fillRect", birdSize, g.birdPos, birdSize, birdSize)
}

func (g *Game) printTubes(ctx js.Value) {
	for _, t := range g.tubes {

		ctx.Call("fillRect", t.X, 0, tubeWidth, t.top)
		ctx.Call("fillRect", t.X, t.bottom, tubeWidth, canvasHeight-t.bottom)	}
}

func (g *Game) print(ctx js.Value) {
	//ctx := document.Call("getContext", "2d")
	ctx.Call("clearRect", 0, 0, canvasWidth, canvasHeight)
	g.printBird(ctx)
	g.printTubes(ctx)
}

func (g *Game) genTubes() {
	y := (rand.Float64() * ((canvasHeight/3))* 2) + (canvasHeight/6)
	height := (birdSize*3)  + (rand.Float64() * (canvasHeight/2))
	topH := y - (height / 2)
	if topH < 10 {
		topH = 10
	}
	bottomH := y + (height / 2)
	if bottomH > canvasHeight-10 {
		bottomH = canvasHeight - 10
	}
	g.tubes = append(g.tubes, tube{X: canvasWidth, Y: y, height: height, top: topH, bottom: bottomH})
}

func (g *Game) tick() {
	g.birdPos += g.birdVel
	if g.birdPos < 0 {
		g.birdPos = 0
		g.birdVel = 0 
	}
	if g.birdVel < 20 {
		g.birdVel += 0.3
	}
	
	for i, t := range g.tubes {
		t.X -= 2
		g.tubes[i] = t
	}
	for i, t := range g.tubes {
		if t.X+tubeWidth < 0 {
			g.tubes = append(g.tubes[:i], g.tubes[i+1:]...)
			g.score++
		}
	}
	
	if len(g.tubes) < 5 && g.tubes[len(g.tubes)-1].X+tubeWidth < canvasWidth - tubeWidth*4 && rand.Int() % 200 == 0 {
		g.genTubes()
	}
}

func (g *Game) gameOver(ctx js.Value) bool {
	gameOver := false
	for _, t := range g.tubes {
		if t.X+tubeWidth > birdSize && t.X < birdSize*2 {
			if t.top > g.birdPos || t.bottom < g.birdPos+birdSize {
				fmt.Println("tube collision", t.top, t.bottom, t.height, g.birdPos, g.birdVel)
				gameOver = true
			}
		}
	}
	if g.birdPos < 0 || g.birdPos > canvasHeight {
		gameOver = true
	}
	if gameOver {
		ctx.Set("font", "64px sans-serif")
		ctx.Call("fillText", "GAME OVER", canvasWidth/2-200, canvasHeight/2)
	}
	return gameOver
}

func (g *Game) reset() {
	g.birdPos = 250
	g.birdVel = 0
	g.score = 0
	g.tubes = []tube{}
	g.genTubes()
	g.isGameOver = false
}

func main() {
	window := js.Global()
	document = js.Global().Get("document")
	canvas := document.Call("getElementById", "game")
	ctx := canvas.Call("getContext", "2d")
	// ctx.Call("font", "48px serif")
	g := Game{birdPos: 250, birdVel: 0, score: 0, tubes: []tube{}}
	g.genTubes()

	keyDown := js.FuncOf(func(this js.Value, args []js.Value) any {
			event := args[0]
	
			key := event.Get("key").String()
	
			if key == " " || key == "ArrowUp" {
				spacePressed = true
				if g.isGameOver {
					g.reset()
				} else {
					g.birdVel -= 6
					if g.birdVel < -20 {
						g.birdVel = -20
					}
					// fmt.Println("jump")
				}
				// fmt.Println("jump")
			}
	
			return nil
		})
	
		keyUp := js.FuncOf(func(this js.Value, args []js.Value) any {
			event := args[0]
	
			key := event.Get("key").String()
	
			if key == " " || key == "ArrowUp" {
				spacePressed = false
			}
	
			return nil
		})
	
		window.Call("addEventListener", "keydown", keyDown)
		window.Call("addEventListener", "keyup", keyUp)

	
	go func() {
		for {
			time.Sleep(time.Millisecond * 16)
			if g.isGameOver {
				continue
			}
			g.tick()
			g.print(ctx)
			if g.gameOver(ctx) {
				g.isGameOver = true
			}
		}
	}()
	//ctx.Call("fillRect", 50, 60, 60, 100)
	select {}
}
