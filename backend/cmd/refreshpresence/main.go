package main

import (
	"context"
	"log"
	"os"

	"localhost/deskfirework/internal/store"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	st, err := store.Open(url)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	if err := st.RefreshPresence(context.Background(), "p4-synthetic-demo"); err != nil {
		log.Fatal(err)
	}
	log.Println("presence refreshed")
}
