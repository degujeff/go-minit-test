package controllers

import (
	"training/configs/database"
	m "training/models"

	"github.com/gofiber/fiber/v2"
)
//ABCDEFG
func CreateUser(c *fiber.Ctx) error {
	db := database.DB
	var user m.UserProfile

	if err := c.BodyParser(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}

	var count int64
	if err := db.Model(&m.UserProfile{}).Where("employee_id = ?", user.EmployeeID).Count(&count).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	if count > 0 {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"message": "employee_id already exists"})
	}

	if err := db.Create(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

func GetUsers(c *fiber.Ctx) error {
	db := database.DB
	var users []m.UserProfile

	if err := db.Find(&users).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(users)
}

func GetUser(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	var user m.UserProfile

	if err := db.First(&user, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "User not found"})
	}

	return c.Status(fiber.StatusOK).JSON(user)
}

func UpdateUser(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")

	var existing m.UserProfile
	if err := db.First(&existing, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "User not found"})
	}

	var input m.UserProfile
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": err.Error()})
	}

	updates := map[string]any{
		"employee_id": input.EmployeeID,
		"name":        input.Name,
		"lastname":    input.Lastname,
		"birthday":    input.Birthday,
		"age":         input.Age,
		"email":       input.Email,
		"tel":         input.Tel,
	}

	if err := db.Model(&existing).Updates(updates).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(existing)
}
///dadasd
func DeleteUser(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	var user m.UserProfile

	result := db.Delete(&user, id)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": result.Error.Error()})
	}

	if result.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "User not found"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Deleted"})
}

func GetUserGenerationSummary(c *fiber.Ctx) error {
	db := database.DB
	var users []m.UserProfile

	if err := db.Find(&users).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}

	data := make([]m.UserGenerationItem, 0, len(users))
	var sumGenZ, sumGenY, sumGenX, sumBabyBoomer, sumGIGeneration int

	for _, u := range users {
		var gen string
		switch {
		case u.Age < 24:
			gen = "GenZ"
			sumGenZ++
		case u.Age <= 41:
			gen = "GenY"
			sumGenY++
		case u.Age <= 56:
			gen = "GenX"
			sumGenX++
		case u.Age <= 75:
			gen = "Baby Boomer"
			sumBabyBoomer++
		default:
			gen = "G.I. Generation"
			sumGIGeneration++
		}

		data = append(data, m.UserGenerationItem{
			EmployeeID: u.EmployeeID,
			Name:       u.Name,
			Lastname:   u.Lastname,
			Birthday:   u.Birthday,
			Age:        u.Age,
			Email:      u.Email,
			Tel:        u.Tel,
			Generation: gen,
		})
	}

	return c.Status(fiber.StatusOK).JSON(m.UserGenerationSummaryResponse{
		Count:           len(data),
		Data:            data,
		Name:            "user-generation-summary",
		SumGenZ:         sumGenZ,
		SumGenY:         sumGenY,
		SumGenX:         sumGenX,
		SumBabyBoomer:   sumBabyBoomer,
		SumGIGeneration: sumGIGeneration,
	})
}

func SearchUsers(c *fiber.Ctx) error {
	search := c.Query("search")
	if search == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "search query parameter is required"})
	}

	db := database.DB
	var users []m.UserProfile
	pattern := "%" + search + "%"

	if err := db.Where("employee_id LIKE ? OR name LIKE ? OR lastname LIKE ?", pattern, pattern, pattern).Find(&users).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}

	data := make([]m.UserSearchItem, 0, len(users))
	for _, u := range users {
		data = append(data, m.UserSearchItem{
			EmployeeID: u.EmployeeID,
			Name:       u.Name,
			Lastname:   u.Lastname,
			Birthday:   u.Birthday,
			Age:        u.Age,
			Email:      u.Email,
			Tel:        u.Tel,
		})
	}

	return c.Status(fiber.StatusOK).JSON(m.UserSearchResponse{
		Count: len(data),
		Data:  data,
	})
}

