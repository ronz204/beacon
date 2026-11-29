package action

import "strings"

type segment []string

func segmentsOf(command string) []segment {
	scan := scanner{}

	runes := []rune(joinLines(command))
	for index := 0; index < len(runes); index++ {
		scan.read(runes, &index)
	}

	scan.flush()
	scan.cut()

	return scan.found
}

func joinLines(command string) string {
	joined := command

	for _, pair := range []string{"\\\r\n", "\\\n", "`\r\n", "`\n"} {
		joined = strings.ReplaceAll(joined, pair, " ")
	}

	return joined
}

type scanner struct {
	found   []segment
	current segment
	word    strings.Builder
	started bool
	single  bool
	double  bool
}

func (s *scanner) read(runes []rune, index *int) {
	char := runes[*index]

	switch {
	case s.single:
		s.inSingle(char)
	case s.double:
		s.inDouble(runes, index)
	case char == '\'':
		s.single, s.started = true, true
	case char == '"':
		s.double, s.started = true, true
	case char == ' ' || char == '\t' || char == '\r':
		s.flush()
	case strings.ContainsRune(";|&\n()`", char):
		s.flush()
		s.cut()
	case char == '>' || char == '<':
		s.flush()
		s.current = append(s.current, string(char))
	default:
		s.word.WriteRune(char)
		s.started = true
	}
}

func (s *scanner) inSingle(char rune) {
	if char == '\'' {
		s.single = false

		return
	}

	s.word.WriteRune(char)
}

func (s *scanner) inDouble(runes []rune, index *int) {
	char := runes[*index]
	escaped := char == '\\' && *index+1 < len(runes) && runes[*index+1] == '"'

	switch {
	case char == '"':
		s.double = false
	case escaped:
		s.word.WriteRune('"')
		*index++
	default:
		s.word.WriteRune(char)
	}
}

func (s *scanner) flush() {
	if !s.started {
		return
	}

	s.current = append(s.current, s.word.String())
	s.word.Reset()
	s.started = false
}

func (s *scanner) cut() {
	if len(s.current) > 0 {
		s.found = append(s.found, s.current)
		s.current = nil
	}
}

func baseName(token string) string {
	cut := strings.LastIndexAny(token, `/\`)
	name := strings.ToLower(token[cut+1:])

	return strings.TrimSuffix(name, ".exe")
}

var interpreters = map[string]bool{
	"bash": true, "sh": true, "zsh": true, "dash": true, "ksh": true,
	"cmd": true, "powershell": true, "pwsh": true, "eval": true,
	"python": true, "python3": true, "node": true, "ruby": true,
	"perl": true, "env": true, "xargs": true, "start": true,
}

func hasInterpreter(tokens segment) bool {
	for _, token := range tokens {
		if interpreters[baseName(token)] {
			return true
		}
	}

	return false
}

func hasSubstitution(token string) bool {
	return strings.Contains(token, "$(") || strings.Contains(token, "`")
}
