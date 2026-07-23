package main

import (
	"encoding/json"
	"fmt"
)

// structura
type user struct {
	Name string   `json:"user_name"`
	Age  int      `json:"user_age"`
	Role []string `json:"role"`
}

func main() {

	//pishem danniye
	u := user{
		Name: "Malika",
		Age:  19,
		Role: []string{"admin", "collaborator"},
	}

	// Marshal delaem, tipo danniye v json
	b, err := json.Marshal(u)
	if err != nil { // chekaem na err
		fmt.Println("Error marshalling json", err)
		panic(err)
	}

	// printim s string() potomu chto ono vozvrashet bytes
	fmt.Println(string(b))
}
