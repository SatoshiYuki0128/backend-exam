package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

func TrimAllStrings(a any) {
	visited := make(map[any]bool)
	var search func(reflect.Value)

	search = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Ptr:
			if v.IsNil() {
				return
			}

			ptr := v.Interface()
			if visited[ptr] {
				return
			}
			visited[ptr] = true
			search(v.Elem())

		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				search(v.Field(i))
			}

		case reflect.String:
			v.SetString(strings.TrimSpace(v.String()))
		}
	}

	search(reflect.ValueOf(a))
}

func main() {
	type Person struct {
		Name string
		Age  int
		Next *Person
	}

	a := &Person{
		Name: " name ",
		Age:  20,
		Next: &Person{
			Name: " name2 ",
			Age:  21,
			Next: &Person{
				Name: " name3 ",
				Age:  22,
			},
		},
	}

	TrimAllStrings(&a)

	m, err := json.Marshal(a)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(m))

	a.Next = a

	TrimAllStrings(&a)

	fmt.Println(a.Next.Next.Name == "name")
}
