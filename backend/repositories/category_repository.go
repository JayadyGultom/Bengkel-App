package repositories

import (
	"gultom_motor/config"
	"gultom_motor/models"
	"log"
)

func GetAllCategories() ([]models.Category, error){
	query := "SELECT id, name, description, created_at FROM categories ORDER BY name ASC"

	rows, err := config.DB.Query(query)
	if err != nil{
		log.Println("error querying categories:", err)
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category

	for rows.Next() {
		var category models.Category

		err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Description,
			&category.CreatedAt,
		)

		if err != nil {
			log.Println("error scanning category:", err)
			continue
	}

		categories = append(categories, category)
	}

	if err = rows.Err(); err != nil {
		log.Println("Error iterating rows:", err)
		return nil, err
	}
	return categories, nil
}