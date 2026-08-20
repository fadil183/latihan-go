package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

func main() {
	// ng_challenge_1_variable()
	// ng_challenge_1_variable2()
	// ng_challenge_cli()

	// ng_challenge1_arrayslice()
	// ng_challenge1_arrayslice2()

	// ng_challenge1_conditional1()
	// ng_challenge1_conditional2()

	// ng_challenge1_loop1()

	// ng_challenge1_loop2(slice1)
	// ng_challenge1_loop2(slice2)

	// fmt.Println(ng_challenge1_logic1("Bakso"))
	// fmt.Println(ng_challenge1_logic1("radar"))
	// fmt.Println(ng_challenge1_logic1("Madam"))
	// fmt.Println(ng_challenge1_logic1("dad"))
	ng_challenge1_logic2("xoxo")
}

/*
Variable
*/

func ng_challenge_1_variable() {
	var mynum int32 = 50
	fmt.Println(mynum)
	var mynum2 float32 = 51
	fmt.Println(mynum2)
	var mynumStr string = "50"
	fmt.Println(mynumStr)
	fmt.Println("")

}

// variable 2
func ng_challenge_1_variable2() {
	var x int32 = 5
	var y int32 = 10
	z := x + y
	fmt.Println(z)
	fmt.Println("")

}

// CLI
func ng_challenge_cli() {
	var str string
	// fmt.Print("masukan nama ")
	// fmt.Scanln(&str)
	fmt.Println("Hallo", str)
}

// array&slice
func ng_challenge1_arrayslice() {
	var people = []string{
		"Walt", "Jesse", "Burd",
	}
	fmt.Println("panjang slice people: ", len(people))
	fmt.Println(people)

	people = append(people, "fadil", "lidaf")
	fmt.Println("panjang slice people: ", len(people))
	fmt.Println(people)

}

// array&slice2
func ng_challenge1_arrayslice2() {
	type person struct {
		name   string
		gender string
	}

	people := []person{
		{name: "hank", gender: "M"},
		{name: "Heisenberg", gender: "M"},
		{name: "Skyler", gender: "F"},
	}

	i := 0
	for _, p := range people {

		if p.gender == "M" {
			people[i].name = "Mr." + p.name
			// fmt.Println(p)

		} else {
			people[i].name = "Mrs." + p.name
		}

		i++
	}
	fmt.Println(people)
}

// conditional
func ng_challenge1_conditional1() {
	var input string
	fmt.Scanln(&input)
	var random int = rand.IntN(100) + 1

	switch {
	case random > 80:
		fmt.Println("selamat ", input, ", anda sangat beruntung")
	case random <= 80 && random > 60:
		fmt.Println("selamat ", input, ", anda beruntung")
	case random <= 60 && random > 40:
		fmt.Println("mohon maaf ", input, ", anda kurang beruntung")
	default:
		fmt.Println("mohon maaf ", input, ", anda kurang beruntung")
	}

}

// conditional2
func ng_challenge1_conditional2() {
	var nama string
	var umur int
	fmt.Print("Masukan Nama :")
	fmt.Scan(&nama)
	fmt.Print("Masukan umur :")
	fmt.Scanln(&umur)

	if umur < 0 {
		fmt.Println("umur tidak boleh kurang dari 0")
	} else if umur > 100 {
		fmt.Println("umur tidak boleh lebih dari 100")
	} else {
		if umur > 18 {
			fmt.Println("Silahkan masuk")
		} else {
			fmt.Println("Umur harus berupa angka")
			fmt.Println("Dilarang masuk, minimal 19 tahun")
		}
	}

}

// looping
func ng_challenge1_loop1() {

	type User struct {
		name string
		age  int
		job  string
	}

	people := []User{
		{name: "hank", age: 30, job: "analyst"},
		{name: "hesinberg", age: 75, job: "retired"},
		{name: "skywalker", age: 45, job: "troop "},
	}

	for _, b := range people {
		fmt.Println("Hi perkenalkan, nama saya", b.name, " umur saya ", b.age, " dan saya bekerja  sebagai ", b.job)
	}
	fmt.Println("")
}

/*
Looping
*/
var slice1 = []float64{1, 5, 7, 8, 10, 24, 33}
var slice2 = []float64{1.1, 5.4, 6.7, 9.2, 11.3, 25.2, 33.1}

func ng_challenge1_loop2(slice []float64) {
	// rata-rata, jumlah, median
	var avg float64 = 0
	var sum float64 = 0
	var med float64 = 0

	for _, s1 := range slice {
		// jumlah
		sum += s1

		//  rata-rata
		avg = sum / float64(len(slice))
	}

	fmt.Println("SUM: ", sum)
	fmt.Println("Average: ", avg)

	//median
	if len(slice)%2 != 0 {
		// odd
		pointer := (len(slice) - 1) / 2
		med = slice[pointer]
		fmt.Println("median: ", med)
	} else {
		//even
		pointer1 := len(slice)
		pointer2 := len(slice) + 1
		med = (slice[pointer1] + slice[pointer2]) / 2
		fmt.Println("median: ", med)
	}
	fmt.Println("")
}

func ng_challenge1_logic1(kata string) bool {
	var var_kata []string
	var isPalindrome bool
	// var char_reverse_kata []string

	var_kata = strings.Split(kata, "")

	fmt.Println("")
	fmt.Println(var_kata)

	for i, j := 0, len(var_kata)-1; i < j; i, j = i+1, j-1 {
		if var_kata[i] == var_kata[j] {
			isPalindrome = true
			return isPalindrome
		}
	}
	return isPalindrome
}

func ng_challenge1_logic2(input string) {
	status := false
	var inputArr []string
	oCount, xCount := 0, 0
	inputArr = strings.Split(input, "")

	for _, char := range inputArr {
		if char == "o" {
			oCount++
		} else {
			xCount++
		}
	}
	if oCount == xCount {
		status = true
	}
	fmt.Println("x :", xCount, "| O :", oCount, "| status :", status)
}

// TODO ng_challenge1_func1
// TODO ng_challenge1_func2
