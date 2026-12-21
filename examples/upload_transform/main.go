package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Imazeohq/imazeo-go"
)

func main() {
	client, err := imazeo.New(imazeo.WithAPIKey(os.Getenv("IMAZEO_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	if len(os.Args) != 2 {
		log.Fatal("Pass the path to a JPEG, PNG or WebP file.")
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		log.Fatal("Choose a JPEG, PNG or WebP image.")
	}
	image, err := client.Images.Upload(ctx, data, &imazeo.UploadOptions{
		Filename: filepath.Base(os.Args[1]), ContentType: contentType,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Stored original", image.ID)
	width, quality := 800, 80
	result, err := client.Transforms.Create(ctx, imazeo.TransformRequest{
		ImageID: image.ID, Mode: imazeo.TransformModeEphemeral,
		Transform: &imazeo.TransformSpec{Width: &width, Format: "webp", Quality: &quality},
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := save("out.webp", result.Data); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Saved out.webp", result.RequestID)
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
