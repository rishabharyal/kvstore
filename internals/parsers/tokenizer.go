package parsers

import (
	"strings"
)

type Token struct {
	Type  TokenType
	Value string
}

type TokenType struct {
	Type string
}

type Tokenizer struct {
	payload string
	tokens  []Token
}

var ACTION_TYPES = []string{"SET", "GET", "DEL"}

func NewTokenizer(payload string) Tokenizer {
	return Tokenizer{
		payload: payload,
		tokens:  []Token{},
	}
}

func contains(slice []string, element string) (bool, string) {
	for _, v := range slice {
		if v == element {
			return true, v
		}
	}
	return false, ""
}

func (t *Tokenizer) Tokenize() {
	// split the text into tokens
	for token := range strings.SplitSeq(t.payload, "\n") {
		line := strings.TrimSpace(token)
		if line == "" {
			continue
		}

		lineTokens := strings.Split(line, " ")
		actionType := lineTokens[0]
		validToken, ttype := contains(ACTION_TYPES, actionType)
		if !validToken {
			continue
		}

		t.tokens = append(t.tokens, Token{
			Type: TokenType{
				Type: ttype,
			},
			Value: lineTokens[1],
		})
	}
}
