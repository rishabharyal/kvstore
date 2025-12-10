package parsers

import (
	"fmt"
)

type Parser struct {
	payload []byte
}

func NewParse(payload []byte) Parser {
	return Parser{
		payload: payload,
	}
}

func (p *Parser) Parse() {
	fmt.Println("Parsing payload")
	tokenizer := NewTokenizer(
		string(p.payload),
	)
	tokenizer.Tokenize()

	// loop through each of the tokens and handle the parsing
	// after parsing, we will have a list of tokens.
	// after that, we will create a lsit of the commands, and based off of that the action will be taken.
	// the question is, should we update after sending to all replications, or update and then send. 
}
