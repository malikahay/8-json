package main

import (
	"encoding/json"
	"fmt"
	"structs"
)

/*
JSON

	{
		"field": "value",
		"field1": 67,
		"field2": true",
		"field3": 3.14,
		"field4": [1,2,3],
		"field4": {
			"f1": "v1"
		}
	}
*/

type User struct {
	Name      string `json:"name"`
	Age       int    `json:"age"`
	IsBlocked bool   `json:"isBlocked"`
	Book      []book1 `json:"book"`
}

type book1 struct{
	Name string `json:"name"`
	Year int    `json:"year"`
}

func main() {
	//	sv := map[string]string{"field1": "A", "field2": "B", "field3": "C"}
	//	sv := map[string]inerface{}{"field1": "A", "field2": 123, "field3": true}

	var books []book1

	books:=books{
		Name: "Tosltoy",
		Age: 1977,
	}
	books = append(books, books)
	sv := User{
		Name:      "Malika",
		Age:       19,
		IsBlocked: true,
		Book books
	boor_var, _ := json.Marshal(sv)
	fmt.Println(string(boor_var))
	//json.Unmarshal()
}