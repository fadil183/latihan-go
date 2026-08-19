package main

import "fmt"

func main() {
	/*
	   VARIABLES
	*/
	fmt.Print("hellow world")
	// short declaration
	name := "fadil"
	age := 23
	//print text with format
	fmt.Printf("%T, %T", "\n"+name, age)
	fmt.Println("\n")

	//multiple variable declaration
	var student1, student2 string = "satu", "dua"
	fmt.Println(student1, student2)

	// underscore variable tandai variable yang tidak akan digunakan sehingga saat dicompile tidak akan error
	var firstVariable string
	var name1, age1, address = "Afriel", 23, "jalan sudirman"

	_, _, _, _ = firstVariable, name1, age1, address

	fmt.Println(name1, age1, address)

	// fmt.printf usage
	var nama2, age2, address1 = "fadil", 23, "jalan sudirman"
	fmt.Printf("halo nama ku %s usiaku %d beralamat di %s", nama2, age2, address1)
	/*
		%s -> string value
		%d -> tipe data int base(0-9)
	*/

	/*
	   DATA TYPES
	*/

	// integer
	var first = 89
	var second = -12
	fmt.Println("")

	fmt.Println("")
	fmt.Printf("tipe data first:%T\n", first)
	fmt.Printf("bilangan second :%T\n", second)

	var first1 uint8 = 89
	var second1 int8 = -12
	fmt.Println("")

	fmt.Println("")
	fmt.Printf("tipe data first:%T\n", first1)
	fmt.Printf("bilangan second :%T\n", second1)

	// decimal
	fmt.Println("")
	var decimalNumber float32 = 3.33
	fmt.Printf("decimal number: %f\n", decimalNumber)
	fmt.Printf("decimal number: %.1f\n", decimalNumber)

}
