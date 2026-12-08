


// Instead of:
// func add(x int, y int) int {
//     return x + y
// }

// only when multi argument of same type

package main 
import "fmt"


func main(){
	x,y := 2,3
	result:= add(2,3)
	fmt.Printf("The sum of %d and %d is %d\n", x, y, result)
}



func add(x,y int) int {
	return x +y
}