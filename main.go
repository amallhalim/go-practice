package main

import (
	"fmt"
	"strings"
)

func wordCounts(s string)[]string {
	 return  strings.Split(s, "_")
}

func main(){

 result:=wordCounts("go_is_fun_and_go_is_fast")
 fmt.Println("result", len(result))
 count:=make(map[string]int)
 for _,word :=range(result){
count[word]++
 }
    fmt.Println("count:", count)

 


//Exercise 2 (30 min): Inventory

//Create type Product with Name, Price and Qty.
//  Make a slice of four products. 
// Write total(ps) 
// to return the total value,
//  and lowStock(ps, min) to return products with quantity below min.




//createstruct 
type Product struct{
	Name string 
	Price float32
    Qty   int
	LowStock int
}

producct1:=Product{
	Name: "camera",
	Price :11,
	Qty :3,
	LowStock: 5,
}

mySlice:=[]Product{producct1}

fmt.Println("producct1", producct1)
fmt.Println(len(mySlice))


for i :=range mySlice{
			fmt.Println("mySlice[i].Qty",mySlice[i].Qty)
			fmt.Println("mySlice[i].lowStock",mySlice[i].LowStock)
			fmt.Println("mySlice[i].Qty <= mySlice[i].LowStock",
			
		mySlice[i].Qty <= mySlice[i].LowStock)

 if mySlice[i].Qty <= mySlice[i].LowStock { 
	fmt.Println("low stock")
		fmt.Println("mySlice[i].Qty =============",mySlice[i].Qty)

}
}
}


 
