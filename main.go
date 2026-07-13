package main

import (
	"fmt"
)

type mapString = map[string]string

func main() {
	bookmarks := mapString{}
	fmt.Println("Приложение Просмотр и добавление закладок")

Menu:
	for {
		variant := getMenu()

		switch variant {
		case 1:
			showBookmarks(bookmarks)
		case 2:
			bookmarks = addNewBookmark(bookmarks)
		case 3:
			bookmarks = deleteBookmarks(bookmarks)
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

func showBookmarks(bookmark mapString) {
	if len(bookmark) == 0 {
		fmt.Println("Закладок ещё нет")
	}

	for key, value := range bookmark {
		fmt.Println(key+":", value)
	}
}

func addNewBookmark(bookmark mapString) mapString {
	var newKeyBookmark string
	var newValueBookmark string
	fmt.Print("Введите новое название: ")
	fmt.Scan(&newKeyBookmark)
	fmt.Print("Введите ссылку: ")
	fmt.Scan(&newValueBookmark)
	bookmark[newKeyBookmark] = newValueBookmark
	return bookmark
}

func deleteBookmarks(bookmark mapString) mapString {
	var keyBookmark string
	fmt.Print("Введите название ссылки, которую хотите удалить: ")
	fmt.Scan(&keyBookmark)

	delete(bookmark, keyBookmark)
	return bookmark
}
