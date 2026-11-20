
package seed

import (
	"encoding/json"
	"fmt"
	"os"

	"shopsphere_backend/config"
	"shopsphere_backend/models"
)

func SeedProducts() error {
	var count int64

	// Check whether products already exist
	config.DB.Model(&models.Product{}).Count(&count)

	if count > 0 {
		fmt.Println("Products already exist. Skipping seed.")
		return nil
	}

	seedPath := "seed/product.json"
	if _, err := os.Stat(seedPath); err != nil {
		fallbackPaths := []string{"seed/products.json", "product.json", "products.json"}
		found := false
		for _, path := range fallbackPaths {
			if _, statErr := os.Stat(path); statErr == nil {
				seedPath = path
				found = true
				break
			}
		}
		if !found {
			return err
		}
	}

	// Read product data from JSON file
	data, err := os.ReadFile(seedPath)
	if err != nil {
		return err
	}

	var products []models.Product

	err = json.Unmarshal(data, &products)
	if err != nil {
		return err
	}

	// Insert products into PostgreSQL
	result := config.DB.Create(&products)

	if result.Error != nil {
		return result.Error
	}

	fmt.Printf("Successfully inserted %d products!\n", result.RowsAffected)

	return nil
}
