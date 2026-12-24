package main

import (
	"errors"
	"fmt"

	"github.com/yylego/erero"
)

func validateAge(age int) error {
	if age < 0 {
		return fmt.Errorf("invalid age: %d", age)
	}
	if age < 18 {
		return errors.New("minimum age is 18")
	}
	return nil
}

func validateScore(score int) error {
	if score < 0 || score > 100 {
		return fmt.Errorf("invalid score: %d", score)
	}
	return nil
}

func processData(age, score int) error {
	if err := validateAge(age); err != nil {
		return erero.WithMessage(err, "validate age")
	}
	if err := validateScore(score); err != nil {
		return erero.WithMessage(err, "validate score")
	}
	return nil
}

func main() {
	if err := processData(20, 105); err != nil {
		return
	}
	fmt.Println("Data accepted")
}
