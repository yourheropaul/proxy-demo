package test

type (
	Writer interface {
		WriteExample(ex Example, status []Status)
		WriteError(...any)
	}

	WriterFactoryFunc func() Writer

	ParallelWriter interface {
		Writer
		ForExample(Example)
	}

	ParallelWriterFactoryFunc func(workers int) ParallelWriter
)
