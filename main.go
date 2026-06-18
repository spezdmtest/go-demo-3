package main

import "fmt"

/* Створити застосунок, який спочатку відображає меню:

	1. Переглянути закладки
	2. Додати закладку
	3. Видалити закладку
	4. Вихід

	При виборі пункту 1 — вивести список закладок.

    При виборі пункту 2 — запропонувати ввести назву та адресу закладки, після чого додати її.

    При виборі пункту 3 — запропонувати ввести назву закладки та видалити її за цією назвою.

    При виборі пункту 4 — завершити роботу програми.
*/
type bookmarkMap = map[string]string

func add(a [1]string) {
	a[0] = "2"
	fmt.Println(a)

}
func main() {
	a := [1]string{"1"}
	add(a)
	fmt.Println(a)

	// m := make(bookmarkMap, 3)
	// m["A"] = "1"
	// m["B"] = "2"
	// m["C"] = "3"
	// fmt.Println(len(m))

	bookmarks := bookmarkMap{}
	fmt.Println("Застосунок для керування закладками")
Menu:
	for {
		variant := getMenu()
		switch variant {
		case 1:
			printBookmarks(bookmarks)
		case 2:
			addBookmarks(bookmarks)
		case 3:
			deleteBoomarks(bookmarks)
		case 4:
			break Menu
		}
	}

	// m := map[string]int{"a": 1, "b": 2}
	// for key, value := range m {
	// 	fmt.Println(key, value)
	// }

	//key - значение, value
	// m := map[string]string{
	// 	"FoxmindEd": "foxminded.ua",
	// }
	// fmt.Println(m)
	// fmt.Println(m["FoxmindEd"])
	// m["FoxmindEd"] = "https://foxminded.com"
	// fmt.Println(m)
	// m["Google"] = "https://google.com"
	// fmt.Println(m)
	// m["Facebook"] = "https://facebook.com"
	// fmt.Println(m)
	// delete(m, "Facebook")
	// fmt.Println(m)
	// delete(m, "Twitter")
	// fmt.Println(m["Twitter"])
}

func getMenu() int {
	var variant int
	fmt.Println("Виберіть варіант:")
	fmt.Println("1. Подивитися закладки")
	fmt.Println("2. Додайте закладку")
	fmt.Println("3. Видалити закладку")
	fmt.Println("4. Вихід")
	fmt.Scan(&variant)
	return variant
}

func printBookmarks(bookmarks bookmarkMap) {
	if len(bookmarks) == 0 {
		fmt.Println("Поки немає закладок")
	}
	for key, value := range bookmarks {
		fmt.Println(key, ": ", value)
	}
}

func addBookmarks(bookmarks bookmarkMap) {
	var newBookmarkKey string
	var newBookmarkValue string
	fmt.Print("Введіть назву: ")
	fmt.Scan(&newBookmarkKey)
	fmt.Print("Введіть посилання:  ")
	fmt.Scan(&newBookmarkValue)
	bookmarks[newBookmarkKey] = newBookmarkValue

}

func deleteBoomarks(bookmarks bookmarkMap) {
	var bookmarkKeyToDelete string
	fmt.Print("Введіть значення:")
	fmt.Scan(&bookmarkKeyToDelete)
	delete(bookmarks, bookmarkKeyToDelete)
}
