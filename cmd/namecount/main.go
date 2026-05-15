package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/gituser549/tatlin-object-core-test/internal/namecount"
)

func main() {
	filePath := flag.String("file", "names.txt", "path to file")
	workersNum := flag.Int("workers", 4, "number of workers")

	file, err := os.Open(*filePath)
	if err != nil {
		fmt.Println("FileOpen:", err)
		return
	}

	defer file.Close()

	if err = namecount.Run(file, os.Stdout, *workersNum); err != nil {
		fmt.Println("run error:", err)
	}
}
