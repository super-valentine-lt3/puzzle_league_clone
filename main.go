package main
   
import (
   "github.com/elgopher/pi"          // import pi core package
   "github.com/elgopher/pi/picofont" // import very small pico-8 font
   "github.com/elgopher/pi/piebiten" // import backend
   "fmt"
   "strings"
   "math/rand"
   "github.com/elgopher/pi/pikey"
   "github.com/elgopher/pi/pievent"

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

var CursorGridX, CursorGridY int = 3, 11 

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


func DrawCursor(gridX, gridY int) {
	x := GridToPixelX(gridX)
	y := GridToPixelY(gridY)

	var prev pi.Color
	prev = pi.SetColor(pi.Color(7))
	pi.Rect(x, y, x + BlockSize + 1, y + BlockSize + 1)
	newX := x+BlockSize+1
	pi.Rect(newX, y, newX + BlockSize + 1, y + BlockSize + 1)
	pi.SetColor(prev)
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
func FindRun(length int, colorAt func(i int) *pi.Color, mark func(i int)) {
    start := 0

    for i := 1; i <= length; i++ {
        endRun := false

        if i == length {
            endRun = true
        } else {
            c1 := colorAt(start)
            c2 := colorAt(i)

            if c1 == nil || c2 == nil || *c1 != *c2 {
                endRun = true
            }
        }

        if endRun {
            if colorAt(start) != nil && i-start >= 3 {
                for j := start; j < i; j++ {
                    mark(j)
                }
            }
            start = i
        }
    }
}
func FindMatches(board *pi.Surface[Cel]) {
	matched := make([][]bool, GridWidth)
	for x := 0; x < GridWidth; x++ {
		matched[x] = make([]bool, GridHeight)
	}

	// Matching Horizontal
	for y := 0; y < GridHeight; y++ {
	    FindRun(
	        GridWidth,
	        func(x int) *pi.Color {
	            return board.Get(x, y).Color
	        },
	        func(x int) {
	            matched[x][y] = true
	        },
	    )
	}
	
	// Matching vertical
	for x := 0; x < GridWidth; x++ {
	    FindRun(
	        GridHeight,
	        func(y int) *pi.Color {
	            return board.Get(x, y).Color
	        },
	        func(y int) {
	            matched[x][y] = true
	           	fmt.Println("matched vert")

	        },
	    )
	}	
	
	// Removing matches 
	for x := 0; x < GridWidth; x++ {
		for y := 0; y < GridHeight; y++ {
		    if matched[x][y] {
		        board.Set(x, y, Cel{})
		    }
		}
	}
}

func ApplyGravity(board *pi.Surface[Cel]) {
    for x := 0; x < GridWidth; x++ {
        writeY := GridHeight - 1

        // Move non-empty cells down.
        for y := GridHeight - 1; y >= 0; y-- {
            cell := board.Get(x, y)
            if cell.Color != nil {
                if y != writeY {
                    board.Set(x, writeY, cell)
                    board.Set(x, y, Cel{}) // empty
                }
                writeY--
            }
        }

        // Fill remaining cells at the top with empty cells.
        for y := writeY; y >= 0; y-- {
            board.Set(x, y, Cel{})
        }
    }
}

var DoSwap bool = false 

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
   		for j := 9; j < GridHeight; j++ {
   			color := RandomColor()
   			cel := Cel{&color}
   			Board.Set(i, j, cel)
   		}
   }

   fmt.Println(Board)

   pi.SetScreenSize(240, 160) // set custom screen size
  pikey.Target().SubscribeAll(func(e pikey.Event, h pievent.Handler){
    if e.Type == pikey.EventDown  {
        if e.Key == pikey.Up  {
            CursorGridY -= 1 
            if CursorGridY < 0 {
            	CursorGridY = 11 
            }
        } else if e.Key == pikey.Down {
            CursorGridY += 1 
            if CursorGridY > 11 {
            	CursorGridY = 0  
            }
        } else if e.Key == pikey.Left {
        	CursorGridX -= 1 
        	if CursorGridX < 0 {
        		CursorGridX = 4
        	}
        } else if e.Key == pikey.Right {
        	CursorGridX += 1
        	if CursorGridX > 4 {
        		CursorGridX = 0
        	}
        } else if e.Key == pikey.Space {
        	DoSwap = true 
        }
    }
})

   pi.Update = func() {
   		if DoSwap {
   			block1 := Board.Get(CursorGridX, CursorGridY)
   			block2 := Board.Get(CursorGridX+1, CursorGridY)
   			Board.Set(CursorGridX, CursorGridY, block2)
   			Board.Set(CursorGridX+1, CursorGridY, block1)
   			DoSwap = false 
   			FindMatches(&Board)
   			ApplyGravity(&Board)
   		}
   }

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

	  DrawCursor(CursorGridX, CursorGridY)
   }
   piebiten.Run() // run backend
}