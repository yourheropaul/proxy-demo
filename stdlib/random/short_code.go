package random

var (
	distinguishableCharacters = []byte("ABCDEFGHJKLMNPQRSTUVWXYZ23456789")
)

func Shortcode(length int) (string, error) {
	return String(length, distinguishableCharacters)
}

type ShortcodeGenerator struct {
	length int
}

func NewShortcodeGenerator(length int) *ShortcodeGenerator {
	return &ShortcodeGenerator{
		length: length,
	}
}

func (s *ShortcodeGenerator) GenerateShortCode() (string, error) {
	return Shortcode(s.length)
}
