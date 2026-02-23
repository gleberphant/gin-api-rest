package models

import (
	"gopkg.in/validator.v2"
	"gorm.io/gorm"
)

type Aluno struct {
	gorm.Model
	Nome string `json:"nome" validate:"nonzero"`
	CPF  string `json:"CPF" validate:"len=9, regexp=^[0-9]*$"`
	RG   string `json:"RG"  validate:"len=6, regexp=^[0-9]*$"`
}

func ValidarDados(temp *Aluno) error {

	if err := validator.Validate(temp); err != nil {
		return err
	}
	return nil
}
