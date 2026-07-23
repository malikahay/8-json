package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// structura
type user struct {
	Name     string   `json:"user_name,omitempty"`
	Age      int      `json:"user_age"`
	Password string   `json:"-"`
	Role     []string `json:"role"`
}

type Person struct {
	Name     string `json:"user_name,omitempty"`
	Age      int    `json:"age"`
	IsActive bool   `json:"is_active"`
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

	// ENCODING
	p := Person{
		Name:     "jojo",
		Age:      19,
		IsActive: true,
	}

	f, err := os.Create("output.json")
	if err != nil {
		fmt.Println("Error creating file: ", err)
		panic(err)
	}
	defer f.Close()

	encoder := json.NewEncoder(f)
	err = encoder.Encode(p)
	if err != nil {
		fmt.Println("Error encoding file: ", err)
		panic(err)
	}

	// DECODING

	f, err = os.Open("output.json")
	if err != nil {
		fmt.Println("Error decoding file: ", err)
		panic(err)
	}
	decoder := json.NewDecoder(f)
	err = decoder.Decode(&p)
	if err != nil {
		fmt.Println("Error decoding file: ", err)
		panic(err)
	}

	fmt.Println(p)
}
