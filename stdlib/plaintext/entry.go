package plaintext

import (
	"fmt"
	"io"
)

type Entry interface {
	Render(io.Writer) error
}

type SectionEntry struct {
	entries []Entry
}

func Email(entries ...Entry) *SectionEntry {
	return &SectionEntry{
		entries: entries,
	}
}

func Block(entries ...Entry) *SectionEntry {
	return &SectionEntry{
		entries: entries,
	}
}

func (e *SectionEntry) Render(w io.Writer) error {
	for _, entry := range e.entries {
		if err := entry.Render(w); err != nil {
			return err
		}
	}

	return nil
}

type ParagraphEntry struct {
	text string
}

func Paragraph(text string) *ParagraphEntry {
	return &ParagraphEntry{
		text: text,
	}
}

func Paragraphf(format string, args ...any) *ParagraphEntry {
	return &ParagraphEntry{
		text: fmt.Sprintf(format, args...),
	}
}

func (e *ParagraphEntry) Render(w io.Writer) error {
	_, err := w.Write([]byte(e.text + "\n\n"))
	return err
}

type LineEntry struct {
	text string
}

func Line(text string) *LineEntry {
	return &LineEntry{
		text: text,
	}
}

func Linef(format string, args ...any) *LineEntry {
	return &LineEntry{
		text: fmt.Sprintf(format, args...),
	}
}

func (e *LineEntry) Render(w io.Writer) error {
	_, err := w.Write([]byte(e.text + "\n"))
	return err
}
