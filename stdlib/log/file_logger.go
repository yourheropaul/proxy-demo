package log

import (
	"io"
	"log"
)

type FileLogger struct {
	*StdioLogger
	errorFileCloser io.Closer
}

func (s *FileLogger) Close() {
	_ = s.errorFileCloser.Close()
}

func NewFileLogger(stdOut, stdErr io.Writer, file io.WriteCloser) (*FileLogger, error) {
	stdioLogger := NewStdioLogger(stdOut, stdErr)
	stdioLogger.errorLogger = log.New(io.MultiWriter(file, stdErr), "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)

	return &FileLogger{
		StdioLogger:     stdioLogger,
		errorFileCloser: file,
	}, nil
}
