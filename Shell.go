package main
import "fmt"

func main() {
fmt.Println("Sloth Shell (Slosh) V1.0.0")
fmt.Println()
prompt: fmt.Print("Slosh ~ % ")

var input string

fmt.Scan(&input)

switch input {
case "1":
fmt.Println("One")
goto promot
...tobecontinued...