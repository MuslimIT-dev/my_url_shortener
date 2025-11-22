package main

import (
	"database/sql"
	"fmt"
)

func processAdd(db *sql.DB, urls []string) {
	for _, u := range urls {
		id, err := insertURL(db, u)
		if err != nil {
			fmt.Printf("Error adding %s: %v\n", u, err)
			continue
		}
		fmt.Println(encode(id))
	}
}

func processTranslate(db *sql.DB, urls []string) {
	for _, u := range urls {
		id := decode(u)
		long, err := getURL(db, id)
		if err != nil {
			fmt.Println("./my_url_shortener: entry not found")
			continue
		}
		fmt.Println(long)
	}
}

func processDelete(db *sql.DB) {
	clearDB(db)
	fmt.Println("Database clear.")
}