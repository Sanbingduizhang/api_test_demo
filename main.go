package main

import (
	"log"

	"api_test_demo/internal/api_test_demo"
)

func main() {
	log.Fatal(api_test_demo.NewRouter().Run("127.0.0.1:18081"))
}
