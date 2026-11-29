package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/ronz204/beacon/source/spider"
)

const (
	ExitOK      = 0
	ExitUsage   = 1
	ExitBlocked = 2
)

const nextLabel = "next:"

var emptyJSON = map[string]bool{"null": true, "{}": true, "[]": true}

type Printer struct {
	Stdout io.Writer
	Stderr io.Writer
	JSON   bool
	Exit   int
}

type Failure struct {
	Code    string
	Message string
	Hint    string
	Details any
	Exit    int
	Signals []spider.Signal
	Lines   []string
}

type Result struct {
	Data    any
	Signals []spider.Signal
	Skills  []string
	Hint    string
	Exit    int
	Lines   []string
}

type envelope struct {
	OK      bool            `json:"ok"`
	Data    any             `json:"data"`
	Signals []spider.Signal `json:"signals"`
	Skills  []string        `json:"skills,omitempty"`
	Hint    *string         `json:"hint"`
	Error   *envelopeError  `json:"error,omitempty"`
}

type envelopeError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func (p *Printer) Report(result Result, failure *Failure) {
	if failure != nil {
		p.fail(*failure)
		return
	}

	p.done(result)
}

func (p *Printer) done(result Result) {
	if p.JSON {
		p.writeEnvelope(envelope{
			OK:      true,
			Data:    result.Data,
			Signals: signalList(result.Signals),
			Skills:  result.Skills,
			Hint:    optionalHint(result.Hint),
		}, result.Exit)
		return
	}

	writeLines(p.Stdout, result.Lines)
	writeLines(p.Stdout, SignalLines(result.Signals))
	for _, skill := range result.Skills {
		fmt.Fprintf(p.Stdout, "skill: %s\n", skill)
	}
	if result.Hint != "" {
		fmt.Fprintf(p.Stdout, "%s %s\n", nextLabel, result.Hint)
	}

	p.Exit = result.Exit
}

func (p *Printer) fail(failure Failure) {
	code := failure.Exit
	if code == ExitOK {
		code = ExitUsage
	}

	if p.JSON {
		p.writeEnvelope(envelope{
			OK:      false,
			Signals: signalList(failure.Signals),
			Hint:    &failure.Hint,
			Error: &envelopeError{
				Code:    failure.Code,
				Message: failure.Message,
				Details: failure.Details,
			},
		}, code)
		return
	}

	fmt.Fprintf(p.Stderr, "%s: %s\n", failure.Code, failure.Message)
	writeLines(p.Stderr, failure.Lines)
	if len(failure.Lines) == 0 {
		p.writeDetails(failure.Details)
	}
	if failure.Hint != "" {
		fmt.Fprintf(p.Stderr, "%s %s\n", nextLabel, failure.Hint)
	}

	p.Exit = code
}

func (p *Printer) writeDetails(details any) {
	if details == nil {
		return
	}

	encoded, err := json.Marshal(details)
	if err != nil || emptyJSON[string(encoded)] {
		return
	}

	fmt.Fprintf(p.Stderr, "details: %s\n", encoded)
}

func optionalHint(hint string) *string {
	if hint == "" {
		return nil
	}

	return &hint
}

func (p *Printer) writeEnvelope(content envelope, code int) {
	encoder := json.NewEncoder(p.Stdout)
	encoder.SetEscapeHTML(false)

	if err := encoder.Encode(content); err != nil {
		fmt.Fprintln(p.Stderr, err)
		p.Exit = ExitUsage
		return
	}

	p.Exit = code
}

func writeLines(target io.Writer, lines []string) {
	for _, line := range lines {
		fmt.Fprintln(target, line)
	}
}
