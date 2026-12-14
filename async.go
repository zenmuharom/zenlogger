package zenlogger

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// AsyncConfig turns on asynchronous writing: Info/Debug/Error/... still build,
// mask and marshal the line synchronously (so the returned string and the
// caller field stay correct), but the actual print to screen or file is done
// by a single background goroutine. BufferSize is the number of lines that can
// be queued before callers block waiting for the writer (default 1024).
// Blocking instead of dropping keeps every line and keeps them in order.
type AsyncConfig struct {
	Enabled    bool
	BufferSize int
}

const defaultAsyncBufferSize = 1024

type asyncEntry struct {
	line   []byte
	output Output
}

var (
	asyncOnce    sync.Once
	asyncQueue   chan asyncEntry
	asyncPending sync.WaitGroup
)

// enqueue hands a formatted line to the background writer, starting it on
// first use. The buffer size of the first logger that writes asynchronously
// wins; later values are ignored.
func enqueue(line []byte, output Output, bufferSize int) {
	asyncOnce.Do(func() {
		if bufferSize <= 0 {
			bufferSize = defaultAsyncBufferSize
		}
		asyncQueue = make(chan asyncEntry, bufferSize)
		go func() {
			for entry := range asyncQueue {
				emit(entry.line, entry.output)
				asyncPending.Done()
			}
		}()
	})

	asyncPending.Add(1)
	asyncQueue <- asyncEntry{line: line, output: output}
}

// Flush blocks until every queued line has been written. Call it before the
// process exits so buffered lines are not lost.
func Flush() {
	asyncPending.Wait()
}

// emit writes one formatted line to the screen or to the configured log file.
// It is used directly in synchronous mode and by the writer goroutine in
// asynchronous mode.
func emit(logStr []byte, output Output) {
	if output.Path == "" {
		fmt.Print(string(logStr))
		return
	}

	fileName := fmt.Sprintf("%s.log", time.Now().Format(output.Format))
	filePath := filepath.Join(output.Path, fileName)
	err := os.MkdirAll(output.Path, os.ModePerm)
	if err != nil {
		fmt.Println(err.Error())
	}

	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer file.Close()
	if err != nil {
		fmt.Println(err.Error())
	}

	datawriter := bufio.NewWriter(file)
	defer datawriter.Flush()
	_, err = datawriter.Write(logStr)
	if err != nil {
		fmt.Println(err.Error())
	}
	_, err = datawriter.WriteString("\n")
	if err != nil {
		fmt.Println(err.Error())
	}
}
