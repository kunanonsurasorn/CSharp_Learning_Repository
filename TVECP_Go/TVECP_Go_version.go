package main

import "fmt"

func condition_operator(firstnumber float64, secondnumber float64, operatorinput string) {
	switch operatorinput {
	case "+":
		fmt.Println("Addition")
		fmt.Println(firstnumber, "+", secondnumber, "=", firstnumber+secondnumber)
	case "-":
		fmt.Println("Subtraction")
		fmt.Println(firstnumber, "-", secondnumber, "=", firstnumber-secondnumber)
	case "*":
		fmt.Println("Multiplication")
		fmt.Println(firstnumber, "*", secondnumber, "=", firstnumber*secondnumber)
	case "/":
		fmt.Println("Division")
		fmt.Println(firstnumber, "/", secondnumber, "=", firstnumber/secondnumber)
	}
}

func main() {

	var firstnumber float64
	var secondnumber float64
	var operatorinput string

	fmt.Println("TVECP GO VERSION")

	fmt.Println("Enter the first number :")
	fmt.Scan(&firstnumber)
	fmt.Printf("The first number is %f\n", firstnumber)

	fmt.Println("Enter the second number :")
	fmt.Scan(&secondnumber)
	fmt.Printf("The second number is %f\n", secondnumber)

	fmt.Println("Enter the operator :")
	fmt.Scan(&operatorinput)
	fmt.Printf("The operator is %s\n", operatorinput)

	condition_operator(firstnumber, secondnumber, operatorinput)
}
