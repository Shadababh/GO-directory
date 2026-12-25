package main

import(
	"fmt"
	"time"
)

func main()  {
	today := time.Now().Weekday()
	fmt.Println("when s saturday?")
	fmt.Println(time.Saturday)
	switch time.Saturday {
	case today + 0:

		fmt.Println(today)
		fmt.Println("today")
	case today + 1:
		fmt.Println("tomorrow")
	case today + 2:
		fmt.Println("in 2 days")
	default:
		fmt.Println("too far away")


	}


	
}