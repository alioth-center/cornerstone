package logger

import (
	"bytes"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
)

type fileWatcher struct {
	currentFile   string
	currentWriter *os.File
	mutex         sync.RWMutex
}

func (w *fileWatcher) writer(filename string) (f *os.File, err error) {
	// first try to read lock to check if the current file matches
	w.mutex.RLock()
	if w.currentFile == filename && w.currentWriter != nil {
		defer w.mutex.RUnlock()

		return w.currentWriter, nil
	}

	// upgrade to write lock to open a new file
	w.mutex.RUnlock()
	w.mutex.Lock()
	defer w.mutex.Unlock()

	// double check if another goroutine has already opened the desired file
	if w.currentFile == filename && w.currentWriter != nil {
		return w.currentWriter, nil
	}

	// open the new file in append mode, create it if not exists
	newFile, openErr := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o755)
	if openErr != nil {
		return nil, openErr
	}
	w.currentFile, w.currentWriter = filename, newFile

	return w.currentWriter, nil
}

type fileWriter struct {
	rotator     Rotator
	watcher     *fileWatcher
	logBuffer   chan *bytes.Buffer
	closeChan   chan struct{}
	closed      atomic.Bool
	closeHold   sync.WaitGroup
	dropCount   atomic.Int64
	writeErrCnt atomic.Int64
}

func (w *fileWriter) WriteLog(content *bytes.Buffer) {
	// if the writer is not closed, send the log content to the buffer channel
	if !w.closed.Load() {
		select {
		case w.logBuffer <- content:
		default:
			// count dropped logs and print warning with exponential backoff
			count := w.dropCount.Add(1)
			// print on powers of 2: 1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024...
			if count&(count-1) == 0 {
				_, _ = fmt.Fprintf(os.Stderr, "[logger] buffer full, dropped %d log(s), latest size: %d bytes\n", count, content.Len())
			}
		}

		return
	}

	// if the writer is closed, drop the log content and write a message to stderr
	_, _ = fmt.Fprintf(os.Stderr, "[logger] writer closed, dropped log content: %s\n", content.String())
}

func (w *fileWriter) Close() error {
	// set the closed flag and signal the serving goroutine to exit
	w.closed.Store(true)
	w.closeChan <- struct{}{}
	close(w.logBuffer)

	// wait for the serving goroutine to finish
	w.closeHold.Wait()
	close(w.closeChan)

	// close the current writer if exists
	w.watcher.mutex.Lock()
	if w.watcher.currentWriter != nil {
		_ = w.watcher.currentWriter.Close()
		w.watcher.currentWriter = nil
	}

	return nil
}

func (w *fileWriter) serve() {
	// hold the close process, ensure all logs are written before exit
	w.closeHold.Add(1)
	defer w.closeHold.Done()

	for {
		select {
		case content := <-w.logBuffer:
			// write log content to file
			w.write(content)
		case <-w.closeChan:
			// drain the log buffer, write all remaining logs to file
			for content := range w.logBuffer {
				w.write(content)
			}

			return
		}
	}
}

func (w *fileWriter) write(content *bytes.Buffer) {
	if content == nil {
		return
	}

	// get the current writer from watcher and write the log content, if failed, write the error message to stderr
	if writeFile, rotateErr := w.watcher.writer(w.rotator.IndexKey()); rotateErr != nil {
		w.printWriteErr(rotateErr, content.Len())
	} else if _, writeErr := writeFile.Write(content.Bytes()); writeErr != nil {
		w.printWriteErr(writeErr, content.Len())
	}
}

// printWriteErr prints write errors with exponential backoff to reduce log spam
func (w *fileWriter) printWriteErr(err error, size int) {
	count := w.writeErrCnt.Add(1)
	// print on powers of 2: 1, 2, 4, 8, 16, 32...
	if count&(count-1) == 0 {
		_, _ = fmt.Fprintf(os.Stderr, "[logger] write log error: %s, dropped count: %d, size: %d bytes\n", err, count, size)
	}
}

// NewFileWriter creates a new file log writer with the given rotator
func NewFileWriter(rotator Rotator) LogWriter {
	// initialize file writer
	writer := &fileWriter{
		rotator:   rotator,
		watcher:   &fileWatcher{},
		logBuffer: make(chan *bytes.Buffer, 4096),
		closeChan: make(chan struct{}, 1),
		closed:    atomic.Bool{},
		closeHold: sync.WaitGroup{},
	}

	// start the log serving goroutine
	go writer.serve()

	return writer
}
