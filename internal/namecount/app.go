package namecount

import (
	"bufio"
	"fmt"
	"io"
	"sync"
)

func Run(r io.Reader, w io.Writer, workersNum int) error {
	scanner := bufio.NewScanner(r)

	countByNames := sync.Map{}

	jobs := make(chan string)
	var wg sync.WaitGroup

	for i := 0; i < workersNum; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for line := range jobs {
				err := CountOne(line, &countByNames)
				if err != nil {
					_, err = w.Write([]byte("Name: " + line + " CountOne: " + err.Error() + "\n"))
					// Unhandled error?
				}
			}
		}()
	}

	for scanner.Scan() {
		jobs <- scanner.Text()
	}

	close(jobs)
	wg.Wait()

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner scan: %w", err)
	}

	err := ShowResults(w, &countByNames)
	if err != nil {
		return fmt.Errorf("ShowResults: %w", err)
	}

	return nil
}
