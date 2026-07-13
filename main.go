package main

import "fmt"

type mapString = map[string]string

func main() {
	bookmarks := mapString{}
	fmt.Println(bookmarks)
	fmt.Println("Приложение Просмотр и добавление закладок")

Menu:
	for {
		variant := getMenu()
		fmt.Printf("Ваш вариант %d \n", variant)

		switch variant {
		case 4:
			break Menu
		}
	}
}

func getMenu() int {
	var variant int
	fmt.Println("Нажмите 1 для просмотра закладки")
	fmt.Println("Нажмите 2 для добавление закладки")
	fmt.Println("Нажмите 3 для удаления закладки")
	fmt.Println("Нажмите 4 для выхода")
	fmt.Scan(&variant)
	return variant
}
