package main

import "fmt"

type mapString = map[string]string

func main() {
	bookmarks := mapString{}
	fmt.Println(bookmarks)
	fmt.Println("Приложение Просмотр и добавление закладок")
}
