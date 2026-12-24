package main

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/yylego/erero"
)

func parseCount(text string) (int, error) {
	count, err := strconv.Atoi(text)
	if err != nil {
		return 0, erero.Errorf("parse count: %w", err)
	}
	if count < 1 {
		return 0, erero.New("count must be positive")
	}
	return count, nil
}

func main() {
	count, err := parseCount("ten")
	if err != nil {
		if errors.Is(err, strconv.ErrSyntax) {
			fmt.Println("Use digits to set the count.")
		}
		return
	}
	fmt.Println(count)
}
