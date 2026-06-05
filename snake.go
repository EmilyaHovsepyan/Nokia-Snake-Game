package main
import (
    "fmt"
    "os"
    "math/rand"
	"golang.org/x/term"
)

type Point struct {
    x int 
    y int
}

type Snake struct {
    Body []Point
}


func Newsnake(x, y, length int) Snake{
    body := make([]Point, length)

    for i := range length{
        body[i] = Point{x - i, y}
    }

    return Snake{Body: body}
}

func is_snake(s Snake, xx, yy int)bool  {

    body := s.Body
    for _, i := range body{
        if i.x == xx && i.y == yy{
            return true
        }
    }
    return false
}

func DrawGrid(s Snake, food Point, height, width int){
    // fmt.Print("eeeee")
    fmt.Print("\033[H\033[2J")

    for i:= range height {
        for j:= range width {
            if is_snake(s, j, i){
                fmt.Print("■ ")
            } else if i == food.y && j == food.x {
                fmt.Print("🍎")
            } else {
                fmt.Print(". ")
            }
        }
        fmt.Print("\r\n") 
    }
}

func SpawnFood(s Snake, width, height int) Point {
	for {
		p := Point{
			x: rand.Intn(width),
			y: rand.Intn(height),
		}
		if !is_snake(s, p.x, p.y) {
			return p
		}
	}
}

func MoveRight(s *Snake, width int){
    newbody := Point{
        x :(s.Body[0].x + 1 + width) % width,
        y :s.Body[0].y,
    }

    s.Body = append([]Point{newbody}, s.Body[:len(s.Body) - 1]...)
}

func MoveLeft(s *Snake, width int){

    newbody := Point{
        x :(s.Body[0].x - 1 + width) % width,
        y :s.Body[0].y,
    }

    s.Body = append([]Point{newbody}, s.Body[:len(s.Body) - 1]...)
}


func MoveUp(s *Snake, height int){
    newBody := Point{
        x : s.Body[0].x,
        y : (s.Body[0].y - 1 + height) % height,
    }

    s.Body = append([]Point{newBody}, s.Body[:len(s.Body) - 1]...)
}

func MoveDown(s *Snake, height int){
    newBody := Point{
        x : s.Body[0].x,
        y : (s.Body[0].y + 1 + height) % height,
    }

    s.Body = append([]Point{newBody}, s.Body[:len(s.Body) - 1]...)
}



func GrowLeft(s *Snake, width, height int, ss Snake, food Point){
    newpoint := Point{
        x : (s.Body[len(s.Body) - 1].x - 1 + width) % width,
        y : s.Body[len(s.Body) - 1].y,
    }
    s.Body = append(s.Body, []Point{newpoint}...)

    DrawGrid(ss, food, width, height)
}

func GrowDown(s *Snake, width, height int, ss Snake, food Point){
    newpoint := Point{
        x : s.Body[len(s.Body) - 1].x,
        y : (s.Body[len(s.Body) - 1].y - 1 + height) % height,
    }
    s.Body = append(s.Body, []Point{newpoint}...)

    DrawGrid(ss, food, width, height)
}



func main(){
    var width, height int = 10, 8
    snake := Newsnake(3, 1, 2)
    food := SpawnFood(snake, width, height)

    
    DrawGrid(snake, food, height, width) //h w

    oldstate, _ := term.MakeRaw(int(os.Stdin.Fd()))
    defer term.Restore(int(os.Stdin.Fd()), oldstate)
    buf := make([]byte, 3)

    for {
        n, _ := os.Stdin.Read(buf)

        fmt.Printf("%c", buf[0])
        if buf[0] == 3{ // ctrl c
            return 
        }
        if buf[0] == 27 && n >= 3 { 
            if buf[1] == 91{
                switch buf[2]{
                  
                case 65: // up
                    MoveUp(&snake, height)
                    DrawGrid(snake, food, height, width)

                case 66: //down   
                    MoveDown(&snake, height)
                    DrawGrid(snake, food, height, width)

                case 67: //right
                    MoveRight(&snake, width)
                    DrawGrid(snake, food, height, width)

                case 68:
                    MoveLeft(&snake, width)
                    DrawGrid(snake, food, height, width)
                }
            }
        }

        if snake.Body[0].x == food.x && snake.Body[0].y == food.y{ // food met
            var x1, x2, y1, y2 int = snake.Body[len(snake.Body)-1].x, snake.Body[len(snake.Body)-2].x, snake.Body[len(snake.Body)-1].y, snake.Body[len(snake.Body)-2].y
        
            fmt.Println(x1,x2,y1,y2)

            if x1 == x2 {
                GrowLeft(&snake, width, height, snake, food)
            } else {
                GrowLeft(&snake, width, height, snake, food)
            }
            food = SpawnFood(snake, width, height)
            DrawGrid(snake, food, height, width)
        }
    }
}
