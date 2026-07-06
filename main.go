package main
   
import (
   "github.com/elgopher/pi"          // import pi core package
   "github.com/elgopher/pi/picofont" // import very small pico-8 font
   "github.com/elgopher/pi/piebiten" // import backend
   "fmt"
   "strings"
   "math/rand"
)

var BoardX1, BoardY1 int = 80, 10
var BoardX2, BoardY2 int = 175, 140 
var BoardWidth = BoardX2 - BoardX1
var BoardHeight = BoardY2 - BoardY1 

var GridWidth = 6
var GridHeight = 12 

var BlockSize = 11 
var BorderSize = 1 

var CellSize = BlockSize + BorderSize

// 6 colors 
// in palette, 1, 2, 3, 8, 9, 11
var Colors []pi.Color = []pi.Color{1, 2, 3, 8, 9, 11}

func RandomColor() pi.Color {
	randomIndex := rand.Intn(len(Colors))
	return Colors[randomIndex]
}

type Cel struct {
	Color *pi.Color 
}

var Board pi.Surface[Cel]

/*
	Puzzle league has a 6x12 board 
*/
func PiOut(output string, x, y int) {
	picofont.Print(strings.ToUpper(output), x, y)
}


func DrawBlock(gridX int, gridY int, color pi.Color) {
	//x := BoardX1 + 1 + gridX * CellSize 
	//y := BoardY1 + 1 + gridY * CellSize

	x := GridToPixelX(gridX)
	y := GridToPixelY(gridY)

	var prev pi.Color
	prev = pi.SetColor(pi.Color(0))
	pi.Rect(x, y, x + BlockSize + 1, y + BlockSize + 1)


	pi.SetColor(color)
	pi.RectFill(x+1, y+1, x+BlockSize, y+BlockSize)

	pi.SetColor(prev)
}

func GridToPixelX( gridX int ) int {
    return BoardX1 + 1 + gridX * CellSize;
}

func GridToPixelY(gridY int) int {
    return BoardY1 + 1 + gridY * CellSize;
}

func main() {
   pi.SetTransparency(15, true)
   pi.SetTransparency(0, false)

   // different math problem 
   // we want squares at 6x12 
   // what does the width and height of each block need to be 
   // No
   // make the boardwidth and boardheight based on what you determine the squares size should be
   // then determine the X2, Y2 based on that 
   // 
   Board := pi.NewSurface[Cel](6, 12)
   var BlockWidth = 12
   var BlockHeight = 12
   // 8 X 8 looks good 
   // 8 * 6 = 48 
   // 8 * 12 = 96

   for i := 0; i < GridWidth; i++ {
   		color := RandomColor()
   		cel := Cel{&color}
   		Board.Set(i, 11, cel)
   }

   fmt.Println(Board)

   pi.SetScreenSize(240, 160) // set custom screen size
   pi.Draw = func() {      // draw will be executed each frame
   	  pi.Screen().Clear(13) // using Pico 8 palette 
      picofont.Print("HELLO WORLD", 2, 2)
      //pi.Rect(BoardX1, BoardY1, BoardX1+ (GridWidth*BlockWidth), BoardY1 + (GridHeight*BlockHeight) )//BoardX2 ,BoardY2)
	  BoardWidth = GridWidth * CellSize + 1
	  BoardWidth += 1 // last square overlaps board if i don't do this 
	  BoardHeight = GridHeight * CellSize + 1
	  BoardHeight += 1 // last line block outline overlaps board if i don't do this 
	  //fmt.Println(BoardY1 + BoardHeight)
	  pi.Rect(BoardX1, BoardY1, 
	  		BoardX1 + BoardWidth, 
	  		BoardY1 + BoardHeight)
	  PiOut(fmt.Sprintf("Board Width: %d",  BoardWidth), 2, 10)
	  PiOut(fmt.Sprintf("Board Width: %d", BoardHeight), 2, 20)
	  PiOut(fmt.Sprintf("Block Width: %d", BlockWidth), 2, 30)
	  PiOut(fmt.Sprintf("Block Height: %d", BlockHeight), 2, 40)

	  for i := 0; i < GridWidth; i++ {
	  	for j := 0; j < GridHeight; j++ {
	  		block := Board.Get(i, j)
		  	if block.Color != nil {
		  		DrawBlock(i, j, *block.Color)  
		  	}
	  	}
	  }

   }
   piebiten.Run() // run backend
}