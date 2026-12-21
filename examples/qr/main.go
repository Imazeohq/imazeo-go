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

	code, err := client.QR.Generate(ctx, imazeo.QRGenerateInput{
		Content: "https://imazeo.com/docs/", Format: "png", Size: 384,
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := save("qr.png", code.Data); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Saved qr.png", code.RequestID)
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
