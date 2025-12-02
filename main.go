package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"time"

	imagetoMatrix "github.com/DwifteJB/framework-led-matrix-gif-player/image-to-matrix"
	"go.bug.st/serial"
)

const (
	DRAW_CMD = 0x06
	WIDTH    = 9
	HEIGHT   = 34
)

var ALLOWED_PREFIXES = []string{"png", "jpg", "jpeg", "gif"}

type CacheMatrix struct {
	matrix   imagetoMatrix.Matrix
	fileName string
	order    int
}

var cachedMatrixes = make(map[string]CacheMatrix)

func prepareValsForDrawing(matrix imagetoMatrix.Matrix) []byte {
	vals := make([]byte, 39)

	for col := 0; col < WIDTH; col++ {
		for row := 0; row < HEIGHT; row++ {
			if matrix[row][col] {
				i := col + row*WIDTH
				vals[i/8] |= 1 << (i % 8)
			}
		}
	}
	return vals
}

func sendToDisplay(port serial.Port, matrix imagetoMatrix.Matrix) error {
	vals := prepareValsForDrawing(matrix)

	bytes := []byte{0x32, 0xAC, DRAW_CMD}
	bytes = append(bytes, vals...)

	_, err := port.Write(bytes)
	return err
}

func findPort() (string, error) {
	ports, err := serial.GetPortsList()
	if err != nil {
		return "", err
	}

	if len(ports) == 0 {
		return "", fmt.Errorf("no serial ports found")
	}

	for _, port := range ports {
		fmt.Printf("Found port: %v\n", port)
	}

	return ports[0], nil
}

func main() {

	speed := 350 // default speed in milliseconds

	// args system
	argsWithoutProg := os.Args[1:]

	folder := "./split/"

	// if -f or --folder argument is given, use that folder instead of default ./split/
	for _, arg := range argsWithoutProg {
		if arg == "-f" || arg == "--folder" {
			// get next argument as folder
			for i, a := range argsWithoutProg {
				if a == arg && i+1 < len(argsWithoutProg) {
					folder = argsWithoutProg[i+1]
					break
				}
			}
			if folder != "" {
				fmt.Printf("Using folder: %s\n", folder)
			}
		}
		if arg == "-s" || arg == "--speed" {
			// get next argument as speed
			for i, a := range argsWithoutProg {
				if a == arg && i+1 < len(argsWithoutProg) {
					// check if its all digits
					if _, err := fmt.Sscanf(argsWithoutProg[i+1], "%d", &speed); err != nil {
						fmt.Println("Speed must be a number")
						os.Exit(1)
					}
					fmt.Sscanf(argsWithoutProg[i+1], "%d", &speed)
					break
				}
			}
			fmt.Printf("Using speed: %d ms\n", speed)
		}
		if arg == "-h" || arg == "--help" {
			fmt.Println("Usage: ")
			fmt.Println("  -f, --folder [folder]   Specify folder containing split images (default: ./split/)")
			fmt.Println("  -s, --speed [speed]     Specify speed in milliseconds (default: 350)")
			fmt.Println("  -h, --help              Show this help message")
			os.Exit(0)
			return
		}
	}

	portName, err := findPort()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Using port: %s\n", portName)

	port, err := serial.Open(portName, &serial.Mode{
		BaudRate: 115200,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer port.Close()

	// check if cached matrixes exist
	// get list of all files in folder
	files, err := os.ReadDir(folder)

	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		println("Caching: " + folder + file.Name())
		matrixData, err := imagetoMatrix.GetMatrixFromFile(folder + file.Name())
		if err != nil {
			log.Fatal(err)
		}
		cachedMatrixes[file.Name()] = CacheMatrix{
			matrix:   matrixData,
			fileName: file.Name(),
			// file names are 1.gif or 12.gif etc, so remove .gif and convert to int
			order: func() int {
				var order int
				fmt.Sscanf(file.Name(), "%d.gif", &order)
				return order
			}(),
		}
	}

	for {

		// sort cached matrixes by order
		keys := make([]string, 0, len(cachedMatrixes))
		for k := range cachedMatrixes {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			return cachedMatrixes[keys[i]].order < cachedMatrixes[keys[j]].order
		})

		for _, key := range keys {
			cacheMatrix := cachedMatrixes[key]
			if err := sendToDisplay(port, cacheMatrix.matrix); err != nil {
				log.Fatal(err)
			}

			println(cacheMatrix.fileName)
			println(cacheMatrix.order)

			time.Sleep(time.Duration(speed) * time.Millisecond)
		}

		// repeat forever

	}

}
