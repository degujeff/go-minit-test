package models

import "gorm.io/gorm"

type UserProfile struct {
	gorm.Model
	EmployeeID string `json:"employee_id" gorm:"column:employee_id;type:varchar(100);uniqueIndex"`
	Name       string `json:"name"        gorm:"column:name"`
	Lastname   string `json:"lastname"    gorm:"column:lastname"`
	Birthday   string `json:"birthday"    gorm:"column:birthday"`
	Age        int    `json:"age"         gorm:"column:age"`
	Email      string `json:"email"       gorm:"column:email"`
	Tel        string `json:"tel"         gorm:"column:tel"`
}

type UserGenerationItem struct {
	EmployeeID string `json:"employee_id"`
	Name       string `json:"name"`
	Lastname   string `json:"lastname"`
	Birthday   string `json:"birthday"`
	Age        int    `json:"age"`
	Email      string `json:"email"`
	Tel        string `json:"tel"`
	Generation string `json:"generation"`
}

type UserGenerationSummaryResponse struct {
	Count           int                  `json:"count"`
	Data            []UserGenerationItem `json:"data"`
	Name            string               `json:"name"`
	SumGenZ         int                  `json:"sum_gen_z"`
	SumGenY         int                  `json:"sum_gen_y"`
	SumGenX         int                  `json:"sum_gen_x"`
	SumBabyBoomer   int                  `json:"sum_baby_boomer"`
	SumGIGeneration int                  `json:"sum_gi_generation"`
}

type UserSearchItem struct {
	EmployeeID string `json:"employee_id"`
	Name       string `json:"name"`
	Lastname   string `json:"lastname"`
	Birthday   string `json:"birthday"`
	Age        int    `json:"age"`
	Email      string `json:"email"`
	Tel        string `json:"tel"`
}

type UserSearchResponse struct {
	Count int              `json:"count"`
	Data  []UserSearchItem `json:"data"`
}
