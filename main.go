package main

import (
	"encoding/json"
	"fmt"
)

// structura
type user struct {
	Name     string   `json:"user_name,omitempty"`
	Age      int      `json:"user_age"`
	Password string   `json:"-"`
	Role     []string `json:"role"`
}

func main() {

	// MARSHALING

	//pishem danniye
	u := user{
		Name:     "Malika",
		Age:      19,
		Password: "my-password",
		Role:     []string{"admin", "collaborator"},
	}

	// Marshal delaem, tipo danniye v json pishem
	b, err := json.Marshal(u)
	if err != nil { // chekaem na err
		fmt.Println("Error marshalling json: ", err)
		panic(err)
	}

	// printim s string() potomu chto ono vozvrashet bytes
	fmt.Println(string(b))

	// UNMARSHALING

	// pishem danniye json
	jsonData := `{"user_name":"Malika", "user_age": 19, "role":["student"]}`

	// sozdayem novuyu peremenuyu potomu chto
	// json.Unmarshal needs the address of a variable, so use a variable name instead of the type name.
	var c user
	// unmarshal delaem, tipo danniye iz json berem
	err = json.Unmarshal([]byte(jsonData), &c)
	if err != nil { // chekaem na err
		fmt.Println("Error unmarshalling json: ", err)
		panic(err)
	}

	// vivodim danniye
	fmt.Println(c.Name)
	fmt.Println(c.Age)
	fmt.Println(c.Password)
	fmt.Println(c.Role)

}
