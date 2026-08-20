package main

import "fmt"

func main() {
	/*
		CONDITIONS
	*/

	/*
		Temporary variable
		di pengkondisian dapat menyatakan varbaru
		sembari memasukan nilai hasil dari ekspresi matematika
	*/
	var currentYear = 2021

	if age := currentYear - 1998; age < 17 {
		fmt.Println("Kamu belum boleh membuat kartu sim")
	} else {
		fmt.Println("Kamu boleh membuat kartu sim")
	}

	/* SWITCH */
	fmt.Println("")
	var score = 8
	switch score {
	case 8:
		fmt.Println("perfect")
	case 7:
		fmt.Println("awesome")
	default:
		fmt.Println("not bad")
	}

	/* SWITCH RELATIONAL OPERATOR */
	fmt.Println()
	var score1 = 4
	switch {
	case score1 == 8:
		fmt.Println("perfect")
	case (score1 < 8 && (score1 > 3)):
		fmt.Println("not bad")
	default:
		{
			fmt.Println("study harder")
			fmt.Println("you need to learn more")
		}
	}

	/* SWITCH FALLTHROUGH */
	fmt.Println()
	var score2 = 7
	switch {
	case score2 == 8:
		fmt.Println("perfect")
	case (score2 < 8 && (score2 > 3)):
		fmt.Println("not bad")
		fallthrough
	default:
		{
			fmt.Println("study harder")
			fmt.Println("you need to learn more")
		}
	}

	/* LOOPING  */
	for i := 0; i < 3; i++ {
		fmt.Println("Angka", i)
	}

	/* #2 Loopings */
	i := 0
	for i < 3 {

		i++
	}

	/* #2 Loopings */
	j := 0
	for {

		if j == 3 {
			break
		}
		j++
	}
}
