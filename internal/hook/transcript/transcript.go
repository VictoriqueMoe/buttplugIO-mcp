package transcript

import (
	"bufio"
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type (
	Said struct {
		UUID string
		Text string
	}

	entry struct {
		Type        string `json:"type"`
		UUID        string `json:"uuid"`
		IsSidechain bool   `json:"isSidechain"`
		Message     struct {
			Content jsontext.Value `json:"content"`
		} `json:"message"`
	}

	block struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
)

const phrase = "absolutely right"

var lenient = json.JoinOptions(jsontext.AllowInvalidUTF8(true), jsontext.AllowDuplicateNames(true))

func Matches(projects, path string) ([]Said, error) {
	inside, err := filepath.Rel(projects, path)
	if err != nil {
		return nil, fmt.Errorf("find the transcript: %w", err)
	}

	file, err := os.OpenInRoot(projects, inside)
	if err != nil {
		return nil, fmt.Errorf("open the transcript: %w", err)
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	var (
		said       []Said
		unreadable int
	)
	for {
		line, err := reader.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return said, fmt.Errorf("read the transcript: %w", err)
		}

		found, err := spokenIn(line)
		if err != nil {
			unreadable++
			continue
		}
		said = append(said, found...)
	}

	if unreadable > 0 {
		return said, fmt.Errorf("%d lines of %s: %w", unreadable, path, ErrUnreadable)
	}

	return said, nil
}

func spokenIn(line []byte) ([]Said, error) {
	if len(bytes.TrimSpace(line)) == 0 {
		return nil, nil
	}

	var found entry
	if err := json.Unmarshal(line, &found, lenient); err != nil {
		return nil, err
	}

	if found.Type != "assistant" || found.IsSidechain {
		return nil, nil
	}

	var blocks []block
	if err := json.Unmarshal(found.Message.Content, &blocks, lenient); err != nil {
		var words string
		if json.Unmarshal(found.Message.Content, &words, lenient) != nil {
			return nil, err
		}
		blocks = []block{{Type: "text", Text: words}}
	}

	var said []Said
	for _, written := range blocks {
		if written.Type == "text" && Mentions(written.Text) {
			said = append(said, Said{UUID: found.UUID, Text: written.Text})
		}
	}

	return said, nil
}

func Mentions(text string) bool {
	return strings.Contains(strings.ToLower(text), phrase)
}
