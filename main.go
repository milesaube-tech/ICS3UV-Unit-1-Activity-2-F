/*
* Author: Miles Aube 
* Version: 1.0.0
* Date: 2025-09-30
* This is my program to display the sum,difference,product,quotient,and modulo for my brith year and expected graduation year
*/
package main

import "fmt"

func main() {
	//header
	fmt.Println("Year Born     Year Graduated     Result")

	// The sum of my birth year and graduation year
	fmt.Println("2009        +       2027       = " + fmt.Sprint( 2009 + 2027))

	// The difference of my birth year and graduation year is 
	fmt.Println("2009        -       2027       = " + fmt.Sprint( 2009 - 2027))

	// The product of my birth year and graduation year is 
	fmt.Println("2009        *       2027       =  "+ fmt.Sprint( 2009 * 2027))

	// The quotient of my birth year and graduation year is 
	fmt.Println("2009        /       2027       = "+ fmt.Sprint( 2009.0 / 2027.0))

	// The modulo of my birth year and graduation year is 
	fmt.Println("2009        %       2027       =  "+ fmt.Sprint( 2009 % 2027) )

	fmt.Println("\nDone.")
}