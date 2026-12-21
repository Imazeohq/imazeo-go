package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Imazeohq/imazeo-go"
)

func main() {
	client, err := imazeo.New(imazeo.WithAPIKey(os.Getenv("IMAZEO_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	if len(os.Args) != 2 {
		log.Fatal("Pass the path to a PDF.")
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.PDF.PageNumbers(ctx, data, imazeo.PDFPageNumbersOptions{
		Position: "bottom-center", NumberFormat: "page-of-total", Preview: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := save("numbered.pdf", result.PDF); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Saved numbered.pdf (%d pages)\n", result.PageCount)
	if len(result.FirstPage) > 0 {
		if err := save("preview.png", result.FirstPage); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Saved preview.png")
	}
}

func save(name string, data []byte) error {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
