package main

import (
	"fmt"
	"image"
	"os"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/go-vgo/robotgo"
	hook "github.com/robotn/gohook"
)

func imgColor(img *image.RGBA, x, y int) string {
	c := img.RGBAAt(x, y)
	return fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
}

var dif int = 66
var run int = 0

// edge: 000000
// border inner 4c4c4c
var healthHealRatio float64 = 0.5
var manaHealRatio float64 = 0.5

func main() {

	go exit()
	a := app.NewWithID("io.github.felixshepherd.pixelquest")
	w := a.NewWindow("pixelQuest")

	healthLabel := widget.NewLabel(fmt.Sprintf("Health Heal ratio: %.0f%%", healthHealRatio*100))
	manaLabel := widget.NewLabel(fmt.Sprintf("Mana Heal ratio: %.0f%%", manaHealRatio*100))

	healthSlider := widget.NewSlider(0, 100)
	healthSlider.Value = healthHealRatio * 100
	manaSlider := widget.NewSlider(0, 100)
	manaSlider.Value = manaHealRatio * 100

	healthSlider.OnChanged = func(v float64) {
		healthHealRatio = v / 100
		healthLabel.SetText(fmt.Sprintf("Health Heal ratio: %.0f%%", v))

	}
	manaSlider.OnChanged = func(v float64) {
		manaHealRatio = v / 100
		manaLabel.SetText(fmt.Sprintf("Mana Heal ratio: %.0f%%", v))
	}

	healthNote := widget.NewLabel("heals when health drops below this threshold, needs some time to react so recomended to keet it above 20%")
	manaNote := widget.NewLabel("heals when mana drops below this threshold")

	healthRow := container.NewVBox(healthLabel, healthSlider, healthNote)
	manaRow := container.NewVBox(manaLabel, manaSlider, manaNote)
	healthRow.Hide()
	manaRow.Hide()

	healthCheck := widget.NewCheck("Auto Health Heal", func(checked bool) {
		if checked {
			healthRow.Show()
		} else {
			healthRow.Hide()
		}
	})
	manaCheck := widget.NewCheck("Auto Mana Heal", func(checked bool) {
		if checked {
			manaRow.Show()
		} else {
			manaRow.Hide()
		}
	})
	itemPickupCheck := widget.NewCheck("Auto Item Pickup", nil)

	scanBtn := widget.NewButton("Scan", func() {
		go scan()
	})

	runBtn := widget.NewButton("Run Script", func() {
		go func() {
			robotgo.ActiveName("roblox")
			setScales()
			shotgunScan()

			go watchResize()

			if healthCheck.Checked {
				go checkHealth()
			}
			if manaCheck.Checked {
				go manaManagement()
			}
			if itemPickupCheck.Checked {
				go scanItems()
			}
		}()
	})

	w.SetContent(container.NewVBox(healthCheck, healthRow, manaCheck, manaRow, itemPickupCheck, scanBtn, runBtn))
	w.Resize(fyne.NewSize(500, 500))
	w.ShowAndRun()
}

func setScales() {
	setScale()
	fmt.Print("scale set \n")
	setHpPos()
	fmt.Print("hp set \n")
	setMpPos()
	fmt.Print("mp set \n")
}

var color string

var uiBorderLeft int = 0
var uiBorderRight int = 0
var uiBorderTop int = 0
var uiBorderBottom int = 0

var HpX int
var HpY int

var MpX int
var MpY int

var borderColor string = "4c4c4c"
var outerColor string = "000000"
var uiBackGroundColor string = "191919"

var healthColor string = "ca0033"
var outerHealthColor string = "de4647"
var depleetedHealthColor string = "6c051d"

var manaColor string = "268ee2"
var outerManaColor string = "5fabc4"

var img *image.RGBA

var healthBorderLeft int
var healthBorderRight int

var winWidth int
var winHeight int

var mpBoarderLeft int
var mpBoarderRight int

var invLeft int
var invRight int
var invTop int
var invBottom int

var foundInv bool = false

var xs []int
var ys []int
var cellPositions [][]int
var clickPositions [][]int
var robloxPID int

func setScale() {

	pids, err := robotgo.FindIds("roblox")
	if err != nil || len(pids) == 0 {
		fmt.Println("roblox not found")
		return
	}
	robloxPID = pids[0]
	x, y, w, h := robotgo.GetBounds(robloxPID)
	winWidth = w
	winHeight = h
	winLeft := x
	winTop := y
	winRight := x + w
	winBottom := y + h

	fmt.Printf("window bounds - left: %d, top: %d, right: %d, bottom: %d\n", winLeft, winTop, winRight, winBottom)
	cImg := robotgo.CaptureScreen()
	img = robotgo.ToRGBA(cImg)
	robotgo.FreeBitmap(cImg)

	bottomScanStart := winTop + int(float64(winBottom-winTop)*0.93)
	topScanStart := (winLeft + winRight) / 2

	for x := winLeft; x <= winRight; x++ {
		check := imgColor(img, x, bottomScanStart)
		if check == borderColor && imgColor(img, x-1, bottomScanStart) == outerColor {
			uiBorderLeft = x
			break
		}
	}
	for x := winRight - 1; x >= winLeft; x-- {
		check := imgColor(img, x, bottomScanStart)
		if check == borderColor && imgColor(img, x+1, bottomScanStart) == outerColor {
			uiBorderRight = x
			break
		}
	}
	for y := winTop; y <= winBottom; y++ {
		check := imgColor(img, topScanStart, y)
		if check == borderColor && imgColor(img, topScanStart, y-1) == outerColor {
			uiBorderTop = y
			break
		}
	}
	for y := winBottom; y >= winTop; y-- {
		check := imgColor(img, topScanStart, y)
		if check == borderColor && imgColor(img, topScanStart, y+1) == outerColor {
			uiBorderBottom = y
			break
		}
	}
	//check
	fmt.Printf("Borders - Left!: %d, Right!: %d, Top!: %d, Bottom!: %d\n", uiBorderLeft, uiBorderRight, uiBorderTop, uiBorderBottom)

	if uiBorderBottom == 0 || uiBorderTop == 0 || uiBorderLeft == 0 || uiBorderRight == 0 {
		fmt.Print("error finding borders: ")
		uiBorderLeft, uiBorderRight, uiBorderTop, uiBorderBottom = 0, 0, 0, 0
		time.Sleep(800 * time.Millisecond)
		setScale()
		return
	}
	// bottomScanStart i think. problem for tomorrow thoughm, allso loop works so thats cool

	//ratio to hp point average: (0.235, 0.234)
	// ratio is off. make test senarios with real border values to fix
	// or use the bottom part of the bar that is not converd by text at any point(more reliable i think.) would not be hard to find eather.

	fmt.Print(uiBorderLeft, uiBorderRight, uiBorderTop, uiBorderBottom, "\n")
	//1,0,0,1

	//make rest® scaled from these positions
	//make a function to check if the game is in focus
	//eather make it so the function only runs once game is in foucs, or make it repeat of fail, or both actualy.

	//b1002b bottom health
}

func shotgunScan() {
	scanY := uiBorderTop - (uiBorderBottom-uiBorderTop)/2
	scanXEnd := uiBorderRight - (uiBorderRight-uiBorderLeft)/2

	colors := []string{"6b3a0f", "98795c", "bc6300", "60320d"}

	for !foundInv {
		for x := uiBorderRight; x >= scanXEnd; x-- {
			c := robotgo.GetPixelColor(x, scanY)
			if slices.Contains(colors, c) {
				foundInv = true
				fmt.Println("found inv")
				getInvPos()
				convertToCellpos()
				getItemPos()
				formatPositions()
				getPositions()

				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// just make this scan from ui border to ui border looking for invUi inner bottom left pixle. make it use bitmap, that user has to trigger themselves when inv is open.
// 7f3b00 --bottomL inv color (slighlyh darkened compared to the other shit)
func getInvPos() {

	cImg := robotgo.CaptureScreen()
	img = robotgo.ToRGBA(cImg)
	robotgo.FreeBitmap(cImg)

	pointX := uiBorderRight
	pointY := uiBorderTop
scanLoop:
	for pointY > 0 {
		for pointX > uiBorderLeft {
			if imgColor(img, pointX, pointY) == "7f3b00" {
				if imgColor(img, pointX+1, pointY) == "000000" {

					print(pointX, " here ", pointY)
					break scanLoop

				}
				println("found")
			}
			pointX -= 1
		}
		pointY -= 1
		pointX = uiBorderRight
	}
	testX := pointX
	testY := pointY
	//L
	for {
		if imgColor(img, testX, testY) == "000000" {
			if imgColor(img, testX+1, testY) != "000000" {
				invRight = testX
				testX = pointX
				break
			}
		}
		testX += 1
	}
	// T
	for {
		if imgColor(img, testX, testY) == "000000" {
			if imgColor(img, testX, testY+1) != "000000" {
				invBottom = testY
				testY = pointY
				break
			}
		}
		testY += 1
	}

	for {
		if imgColor(img, testX, testY) == "000000" {
			if imgColor(img, testX-1, testY) != "000000" {
				invLeft = testX
				testX = pointX
				break
			}
		}
		testX -= 1
	}
	for {
		if imgColor(img, testX, testY) == "000000" {
			if imgColor(img, testX-50, testY-1) != "000000" {
				invTop = testY
				break
			}
		}
		testY -= 1

	}
	println("Inventory borders set")
	println("Top:", invTop, "Bottom:", invBottom, "Left:", invLeft, "Right:", invRight)
}

var topCornerC1x int
var topCornerC1y int

// top and right side borderr color 60320d
// top bottle 76513c
func convertToCellpos() {
topCornerFinder:
	for x := invLeft; x < invRight; x++ {
		for y := invTop; y < invBottom; y++ {
			if imgColor(img, x, y) == "60320d" {
				topCornerC1x = x
				topCornerC1y = y
				break topCornerFinder
			}
		}
	}
	// 4x 2y
	var last string
	var current string
xCheck:
	for x := topCornerC1x; x < invRight; x++ {
		current = imgColor(img, x, topCornerC1y)
		if current != last {
			if current == "60320d" {
				xs = append(xs, x)
			} else {
				xs = append(xs, x-1)
			}
		}
		last = current
		if len(xs) > 8 {
			break xCheck
		}
	}
	last = ""
	inMargin := false
	ys = append(ys, topCornerC1y)
ycheck:
	for y := topCornerC1y; y < invBottom; y++ {
		current = imgColor(img, topCornerC1x, y)
		if current == "bc6300" && !inMargin {
			ys = append(ys, y-1)
			inMargin = true
		} else if current != "bc6300" && inMargin {
			ys = append(ys, y)
			inMargin = false
		}
		if len(ys) >= 5 {
			break ycheck
		}
	}
	fmt.Println("xs:  ", xs)
	fmt.Println("ys:  ", ys)

	var itemPositions [][]int

	for col := 1; col+1 < len(xs); col += 2 {
		left := xs[col] + 1
		right := xs[col+1] - 1
		if left > right {
			continue
		}

		for row := 1; row+1 < len(ys); row += 2 {
			top := ys[row] + 1
			bottom := ys[row+1] - 1
			if top > bottom {
				continue
			}

		cellLoop:
			for y := top; y <= bottom; y++ {
				for x := left; x <= right; x++ {
					if imgColor(img, x, y) == "76513c" {
						itemPositions = append(itemPositions, []int{x, y})
						break cellLoop
					}
				}
			}
		}
	}
	fmt.Println("1st cell: ")
	//we gonna have to fix ys so we can use it to get the relative positioning of item top, since no shit we cant scan for it dumbass holy shit im retarded
}

// bc6300
func getItemPos() {
	for y := ys[0]; y <= ys[2]; y++ {
		for x := xs[0]; x <= xs[1]; x++ {
			if imgColor(img, x, y) == "76513c" {
				fmt.Println("found item at:", x, y)
				return
			}
		}
	}
	fmt.Println("no item found in first cell")
	//from first item pos, the distance on x axis is fixe, just the distance between xs[0] and xs[2], y is fixed too, same but down maybe, check this again in the morning
}

func formatPositions() {
	numCols := len(xs) / 2
	numRows := len(ys) / 2

	cellPositions = make([][]int, 0, numCols*numRows)

	for row := 0; row < numRows; row++ {
		top := ys[row*2]
		bottom := ys[row*2+1]

		for col := 0; col < numCols; col++ {
			left := xs[col*2]
			right := xs[col*2+1]

			cellPositions = append(cellPositions, []int{left, top, right, bottom})
		}
	}

}

func getPositions() {
	clickPositions = make([][]int, 0, len(cellPositions))

	for _, cell := range cellPositions {
		left, top, right, bottom := cell[0], cell[1], cell[2], cell[3]

		cx := left + int(float64(right-left)*0.8039)
		cy := top + int(float64(bottom-top)*0.2245)

		clickPositions = append(clickPositions, []int{cx, cy})
	}

}

func setHpPos() {
	startPosX, startPosY := uiBorderLeft, uiBorderTop
outer:
	for x := startPosX; x < uiBorderRight; x++ {
		for y := startPosY; y < uiBorderBottom; y++ {
			color = imgColor(img, x, y)
			if color == outerHealthColor {
				HpY = y
				healthBorderLeft = x
				for sx := x + 1; sx < uiBorderRight; sx++ {
					if imgColor(img, sx, y) == uiBackGroundColor {
						healthBorderRight = sx - 1
						break outer
					}
				}
			}
		}
	}
	HpX = int(float64(healthBorderLeft) + (float64(healthBorderRight)-float64(healthBorderLeft))*healthHealRatio)
	println("hp pos set")
	println(HpX, HpY)
	println("left:", healthBorderLeft, "right:", healthBorderRight, "mid:", HpX)

}

// rememeber to use a procent variable to dictate hp heal point
func setMpPos() {
	startPosX, startPosY := uiBorderLeft, uiBorderTop
outer:
	for x := startPosX; x < uiBorderRight; x++ {
		for y := startPosY; y < uiBorderBottom; y++ {
			color = imgColor(img, x, y)
			if color == outerManaColor {
				MpY = y
				mpBoarderLeft = x
				for sx := x + 1; sx < uiBorderRight; sx++ {
					if imgColor(img, sx, y) == uiBackGroundColor {
						mpBoarderRight = sx - 1
						break outer
					}
				}
			}
		}
	}
	MpX = int(float64(mpBoarderLeft) + (float64(mpBoarderRight)-float64(mpBoarderLeft))*manaHealRatio)
	println("mp pos set")
	println(MpX, MpY)
	println("left:", mpBoarderLeft, "right:", mpBoarderRight, "mid:", MpX)
}

//IMPORTANT ADD CONDITION IF SETTINGS HP POS FAILS, RETRY

// make this return the values instead so it can be used for manna too, or dont ig i can also just cp this shit and
//  cnage some values, that might even be beqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqtter so i can optimise for futre projects instead of getting bogged on this one

func checkHealth() {
	for {
		x, y := HpX, HpY
		color := robotgo.GetPixelColor(x, y)
		if color == depleetedHealthColor {
			stop := make(chan bool, 1)
			go enforce(stop)
			for color != healthColor {
				robotgo.KeyPress("q")
				fmt.Print("healed \n")
				time.Sleep(80 * time.Millisecond)
				color = robotgo.GetPixelColor(x, y)

			}
			stop <- true
			time.Sleep(100 * time.Millisecond)
		} else {
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func enforce(stop chan bool) {
	select {
	case <-stop:
		fmt.Print("killed")
		return
	case <-time.After(500 * time.Millisecond):
		robotgo.KeyPress("r")
		fmt.Print("returned \n")
	}
}

func watchResize() {
	for {
		_, _, w, h := robotgo.GetBounds(robloxPID)
		if w != winWidth || h != winHeight {
			fmt.Println("window resized, exiting")
			os.Exit(0)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func exit() {
	hook.Register(hook.MouseDown, []string{}, func(e hook.Event) {
		if e.Button == 3 {
			os.Exit(0)
		}
	})
	s := hook.Start()
	<-hook.Process(s)
}

func scanItems() {
	fmt.Println("scanItems started, positions:", len(clickPositions))
	for {
		for i, pos := range clickPositions {
			i += 1
			cx, cy := pos[0], pos[1]
			check := robotgo.GetPixelColor(cx, cy)
			// fmt.Printf("  slot %d at (%d,%d): %s\n", i, cx, cy, check)
			if check == "5b3323" {
				// fmt.Printf("  clicking slot %d!\n", i)
				mx, my := robotgo.Location()
				doubbleClick(cx, cy)
				robotgo.Move(mx, my)
				time.Sleep(5 * time.Millisecond)
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func doubbleClick(x, y int) {
	robotgo.MoveClick(x, y)
	time.Sleep(5 * time.Millisecond)
	robotgo.MoveClick(x, y)
}

func manaManagement() {
	for {
		x, y := MpX, MpY
		color := robotgo.GetPixelColor(x, y)
		if color == outerManaColor {
			stop := make(chan bool, 1)
			go enforce(stop)
			for color != manaColor {
				robotgo.KeyPress("e")
				fmt.Print("mana restored \n")
				time.Sleep(80 * time.Millisecond)
				color = robotgo.GetPixelColor(x, y)
			}
			stop <- true
			time.Sleep(100 * time.Millisecond)
		} else {
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func scan() {
	hook.Register(hook.MouseDown, []string{}, func(e hook.Event) {
		x, y := robotgo.Location()
		if e.Button == 3 {
			os.Exit(0)
		}
		if e.Button == 2 {
			col := robotgo.GetPixelColor(x, y)
			fmt.Print(col, "\n")
		}
		if e.Button == 1 {
			fmt.Print(x, y, "\n")
		}
	})
	s := hook.Start()
	<-hook.Process(s)
}

//
// func getElementsPos() {    ///edx diddyblud thought he could just devide the screen lmfao
// 	screenHeight := robotgo.GetScreenRect().H
// 	screenWidth := robotgo.GetScreenRect().W
// 	fmt.Print(screenHeight, screenWidth)
//
