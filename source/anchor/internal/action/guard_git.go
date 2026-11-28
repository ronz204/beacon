package action

import "strings"

const noVerify = "--no-verify"

var valueOptions = map[string]bool{
	"-c": true, "-C": true, "--git-dir": true, "--work-tree": true,
	"--namespace": true, "--exec-path": true, "--super-prefix": true,
}

var valueLetters = "mFCcSu"

func skipsHook(args []string) bool {
	command, rest := subcommand(args)

	switch command {
	case "commit":
		return skipsInCommit(rest)
	case "commit-tree":
		return true
	}

	return false
}

func subcommand(args []string) (string, []string) {
	for index := 0; index < len(args); index++ {
		token := args[index]

		switch {
		case valueOptions[token]:
			index++
		case strings.HasPrefix(token, "-"):
			continue
		default:
			return token, args[index+1:]
		}
	}

	return "", nil
}

func skipsInCommit(args []string) bool {
	for _, token := range args {
		switch {
		case strings.HasPrefix(token, "--"):
			if isNoVerify(token) {
				return true
			}
		case strings.HasPrefix(token, "-") && len(token) > 1:
			if hasShortSkip(token[1:]) {
				return true
			}
		}
	}

	return false
}

func isNoVerify(option string) bool {
	return len(option) >= len("--no-v") &&
		strings.HasPrefix(noVerify, option)
}

func hasShortSkip(letters string) bool {
	for _, letter := range letters {
		if letter == 'n' {
			return true
		}
		if strings.ContainsRune(valueLetters, letter) {
			return false
		}
	}

	return false
}

func gitArguments(tokens segment) ([]string, bool) {
	for index, token := range tokens {
		if baseName(token) == "git" {
			return tokens[index+1:], true
		}
	}

	return nil, false
}
