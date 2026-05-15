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

	jobs := make(chan string, workersNum*2)

	// Важна первая фатальная ошибка записи
	errCh := make(chan error, 1)

	var wg sync.WaitGroup

	for i := 0; i < workersNum; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for line := range jobs {
				err := CountOne(line, &countByNames)
				if err != nil {
					_, err = w.Write([]byte("Name: " + line + " CountOne: " + err.Error() + "\n"))
					if err != nil {
						select {
						case errCh <- fmt.Errorf("write validation: %w", err):
						default:
						}
					}
				}
			}
		}()
	}

	for scanner.Scan() {
		jobs <- scanner.Text()
	}

	close(jobs)

	wg.Wait()

	close(errCh)

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner scan: %w", err)
	}

	if err, ok := <-errCh; ok && err != nil {
		return fmt.Errorf("worker err: %w", err)
	}

	err := ShowResults(w, &countByNames)
	if err != nil {
		return fmt.Errorf("ShowResults: %w", err)
	}

	return nil
}
