package action

import "strings"

const noVerify = "--no-verify"

const valueLetters = "mFCcSu"

var valueOptions = map[string]bool{
	"-c": true, "-C": true, "--git-dir": true, "--work-tree": true,
	"--namespace": true, "--exec-path": true, "--super-prefix": true,
}

var commitValueOptions = map[string]bool{
	"--message": true, "--file": true, "--author": true, "--date": true,
	"--template": true, "--reuse-message": true, "--reedit-message": true,
	"--fixup": true, "--squash": true, "--cleanup": true,
}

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
	for index := 0; index < len(args); index++ {
		token := args[index]

		switch {
		case strings.HasPrefix(token, "--"):
			if isNoVerify(token) {
				return true
			}
			if takesNext(token) {
				index++
			}
		case strings.HasPrefix(token, "-") && len(token) > 1:
			skip, takes := scanLetters(token[1:])
			if skip {
				return true
			}
			if takes {
				index++
			}
		}
	}

	return false
}

func takesNext(option string) bool {
	return commitValueOptions[option]
}

func isNoVerify(option string) bool {
	return len(option) >= len("--no-v") &&
		strings.HasPrefix(noVerify, option)
}

func scanLetters(letters string) (skip, takesNext bool) {
	for index, letter := range letters {
		if letter == 'n' {
			return true, false
		}
		if strings.ContainsRune(valueLetters, letter) {
			return false, index == len(letters)-1
		}
	}

	return false, false
}

func gitArguments(tokens segment) ([]string, bool) {
	for index, token := range tokens {
		if baseName(token) == "git" {
			return tokens[index+1:], true
		}
	}

	return nil, false
}
