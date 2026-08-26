package model

import (
	"errors"
	"strconv"
)

var ErrInvalidGrade = errors.New("invalid light grade")

func Brightness(g Grade) int {
	switch g {
	case Grade1:
		return 10
	case Grade2:
		return 25
	case Grade3:
		return 45
	case Grade4:
		return 70
	case Grade5:
		return 100
	default:
		return 0
	}
}

func ParseGrade(text string) (Grade, error) {
	value, err := strconv.Atoi(text)
	if err != nil {
		return GradeOff, ErrInvalidGrade
	}
	grade := Grade(value)
	if !grade.Valid() {
		return GradeOff, ErrInvalidGrade
	}
	return grade, nil
}

func GradeNames() []string {
	return []string{"off", "1", "2", "3", "4", "5"}
}

func NormalizeGrade(g Grade) Grade {
	if !g.Valid() {
		return GradeOff
	}
	return g
}

func (g Grade) String() string {
	return strconv.Itoa(int(g))
}
