package main
import "fmt"

func main() {
fmt.Println("Sloth Shell (Slosh) V1.0.0")
fmt.Println()
prompt: fmt.Print("Slosh ~ % ")

var input string

fmt.Scan(&input)

switch input {
case "info":
  fmt.Println("Copyright 2026 Osyncar: Sloth Shell (Slosh) Version/Release 1.0.0")
  goto prompt
case "commands":
  fmt.Println("info - shell info. commands - all commands. sites - public official Osyncar sites.")
  goto prompt
case "eastereggs":
  fmt.Println("Nice try. Not telling you.")
  goto prompt
default:
  fmt.Println("Invalid Input")
  goto prompt }
}
