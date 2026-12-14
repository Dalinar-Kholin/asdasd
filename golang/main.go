package main

import (
	"fmt"
	"reflect"
)

type User struct {
	ID   string `json:"id" uri:"id" binding:"required"`
	Name string `json:"name" cosLosowego:"42"`
}

func main() {
	t := reflect.TypeFor[User]()

	for field := range t.Fields() {
		fmt.Println("Nazwa pola:", field.Name)
		fmt.Println("Typ:", field.Type)
		fmt.Println("JSON:", field.Tag.Get("json"))
		fmt.Println("cosLosowego:", field.Tag.Get("cosLosowego"))
	}
}
