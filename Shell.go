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
  goto prompt
case "2":
  fmt.Println("Two")
  goto prompt
case "3":
  fmt.Println("Three")
  goto prompt
default:
  fmt.Println("Invalid Input")
  goto prompt }
}
