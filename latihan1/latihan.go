package main

import "fmt"

/* LATIHAN 2 */
func lat2() {
	// identifier
	var name = "Maria"
	fmt.Println(name)

}

/* LATIHAN 3  - identifier */
// constant name
const siteName = "GeeksforGeeks"

type Student struct {
	Name string
}

// function name
func display() {
	fmt.Println(siteName)
}

// function name
func calculateSum() {}

// blank identifier
func blankIdentifier() {
	_, b := 10, 20
	fmt.Println(b)
}

// exported and non exported identifier
// exported
var TotalMarks = 100

// non-exported
var totalMarks = 99

func main() {
	// lat2()

	/* lathian3 */
	// var age = 20
	// var Age = 90
	// display()
	// fmt.Println(age)
	// fmt.Println(Age)

	blankIdentifier()
}
