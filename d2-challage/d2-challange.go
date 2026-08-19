package main

import (
	"encoding/hex"
	"fmt"
)

func main() {

	// menampilkan nilai i : 21 fmt.Printf("%T \n", i) // contoh : fmt.Printf("%v \n", i)
	var i int8 = 21
	fmt.Println(i)
	// fmt.Printf("value of i: %v \n", i)
	// menampilkan tipe data dari variabel i
	fmt.Printf("data types of i: %T\n", i)
	// menampilkan tanda %
	fmt.Println("%")
	// menampilkan nilai boolean j : true
	j := true
	fmt.Printf("%v\n", j)
	// menampilkan nilai boolean j : true
	// menampilkan unicode russia : Я (ya)
	fmt.Printf("%d\n", 'Я')
	// menampilkan nilai basis 10 : 21
	fmt.Printf("%d\n", 21)
	// menampilkan nilai base 8 :25
	fmt.Printf("%o\n", 25)
	// menampilkan nilai base 16 : f
	fmt.Printf("%v\n", (1*16^1)+(6*16))
	// menampilkan nilai base 16 : F 13
	data := "f 13"
	encoded := hex.EncodeToString([]byte(data))
	fmt.Println(encoded)
	// menampilkan unicode karakter Я : U+042F
	fmt.Printf("%U\n", 'Я')
	// menampilkan var k float64 = 123.456;
	var k float64 = 123.456
	fmt.Printf("%.3f\n", k)
	// menampilkan float : 123.456000
	var l = 123.456000
	fmt.Printf("Nilai: %.6f, Tipe data: %T\n", l, l)
	// menampilkan float scientific : 1.234560E+02
	fmt.Printf("%E\n", 1.234560e+02)
}
