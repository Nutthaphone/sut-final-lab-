package entity

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)
type Employee struct {
	gorm.Model
	Name string `valid:"required~Name is required"`
	Salary float64 `valid:"range(150000|20000)~Salary is must be between 15000 to 20000"`
	EmployeeCode string `valid:"EmployeeCode must be 2 uppercase English letters (A-Z) followed by ‘-’ and 4 digits (0-9)”"`
} 