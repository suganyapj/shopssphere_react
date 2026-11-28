package repositories
import (
        "errors"
	"shopsphere_backend/config"
	"shopsphere_backend/models"
       "gorm.io/gorm"
)
var ErrProductAlreadyExists = errors.New("product already exists")

func GetAllProducts(page, limit int, search, category string) ([]models.Product, int64, error) {
    var products []models.Product
    var total int64

    query := config.DB.Model(&models.Product{})

    // Search by product name
    if search != "" {
        query = query.Where("name ILIKE ?", "%"+search+"%")
    }

    // Filter by category
    if category != "" {
        query = query.Where("category ILIKE ?", category)
    }

    // Count matching products before pagination
    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    // Calculate offset
    offset := (page - 1) * limit

    // Fetch paginated products
    result := query.
        Limit(limit).
        Offset(offset).
        Find(&products)

    if result.Error != nil {
        return nil, 0, result.Error
    }

    return products, total, nil
}

func CreateProducts(products []models.Product) error {
    for _, product := range products {
        var existingProduct models.Product

        result := config.DB.First(&existingProduct, product.ID)

        if result.Error == nil {
            return ErrProductAlreadyExists
        }

        if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
            return result.Error
        }
    }

    result := config.DB.Create(&products)
    return result.Error
}

func GetProductByID(id int) (models.Product, error) {
    var product models.Product

    result := config.DB.First(&product, id)

    if result.Error != nil {
        if result.Error == gorm.ErrRecordNotFound {
            return product, gorm.ErrRecordNotFound
        }

        return product, result.Error
    }
    

    return product, nil
}

func UpdateProduct(id int, updatedProduct *models.ProductUpdate) error {
    updates := map[string]interface{}{}

    if updatedProduct.Name != nil {
        updates["name"] = *updatedProduct.Name
    }

    if updatedProduct.Price != nil {
        updates["price"] = *updatedProduct.Price
    }

    if updatedProduct.Category != nil {
        updates["category"] = *updatedProduct.Category
    }

    if updatedProduct.Rating != nil {
        updates["rating"] = *updatedProduct.Rating
    }

    if updatedProduct.Image != nil {
        updates["image"] = *updatedProduct.Image
    }

    if updatedProduct.Description != nil {
        updates["description"] = *updatedProduct.Description
    }

    result := config.DB.Model(&models.Product{}).
        Where("id = ?", id).
        Updates(updates)

    return result.Error
}

func DeleteProduct(id int) error {
    result := config.DB.Delete(&models.Product{}, id)

    return result.Error
}



func CreateUser(user *models.User) error {
    result := config.DB.Create(user)
    return result.Error
}

func GetUserByEmail(email string) (models.User, error) {
    var user models.User

    result := config.DB.Where("email = ?", email).First(&user)

    if result.Error != nil {
        return user, result.Error
    }

    return user, nil
}
