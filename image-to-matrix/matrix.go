package imagetoMatrix

import (
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"strings"
)

const (
	DRAW_CMD = 0x06
	WIDTH    = 9
	HEIGHT   = 34
)

type Matrix [HEIGHT][WIDTH]bool

func GetMatrixFromFile(fileName string) (Matrix, error) {
	// get extension from fileName
	ext := ""
	splitted := strings.Split(fileName, ".")
	if len(splitted) > 1 {
		ext = splitted[len(splitted)-1]
	} else {
		return Matrix{}, fmt.Errorf("file has no extension")
	}

	switch strings.ToLower(ext) {
	case "gif":
		image.RegisterFormat("gif", "gif", gif.Decode, gif.DecodeConfig)
	case "png":
		image.RegisterFormat("png", "png", png.Decode, png.DecodeConfig)
	case "jpg", "jpeg":
		image.RegisterFormat("jpeg", "jpeg", jpeg.Decode, jpeg.DecodeConfig)
		image.RegisterFormat("jpg", "jpg", jpeg.Decode, jpeg.DecodeConfig)
	default:
		return Matrix{}, fmt.Errorf("unsupported file extension: %s (supported: gif, png, jpg, jpeg)", ext)
	}

	file, err := os.Open(fileName)

	if err != nil {
		fmt.Println("Error: File could not be opened")
		os.Exit(1)
	}

	defer file.Close()

	pixels, err := getPixels(file)

	if err != nil {
		fmt.Println("Error: Image could not be decoded")
		os.Exit(1)
	}

	return pixels, nil
}

func getPixels(file io.Reader) (Matrix, error) {
	img, _, err := image.Decode(file)

	if err != nil {
		return Matrix{}, err
	}

	bounds := img.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y

	if width != WIDTH || height != HEIGHT {
		return Matrix{}, fmt.Errorf("image dimensions must be %dx%d pixels", WIDTH, HEIGHT)
	}

	var pixels Matrix

	for y := 0; y < HEIGHT; y++ {
		for x := 0; x < WIDTH; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			pixels[y][x] = rgbaToPixel(r, g, b, a)
		}
	}

	return pixels, nil
}

func rgbaToPixel(r uint32, g uint32, b uint32, a uint32) bool {
	if a/257 == 0 {
		return false
	} else {
		return true
	}
}
