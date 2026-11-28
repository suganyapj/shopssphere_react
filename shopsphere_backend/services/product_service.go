
package services

import (
   
   
    "shopsphere_backend/models"
    "shopsphere_backend/repositories"
)

func GetAllProducts(page, limit int, search, category string) ([]models.Product, int64, error) {
    products, total, err := repositories.GetAllProducts(
        page,
        limit,
        search,
        category,
    )

    if err != nil {
        return nil, 0, err
    }

    return products, total, nil
}
func GetProductByID(id int) (models.Product, error) {
    product, err := repositories.GetProductByID(id)

    if err != nil {
        return models.Product{}, err
    }

    return product, nil
}
func CreateProduct(product *models.Product) error {
    err := repositories.CreateProducts([]models.Product{*product})

    if err != nil {
        return err
    }

    return nil
}
func UpdateProduct(id int, product *models.ProductUpdate) error {
    err := repositories.UpdateProduct(id, product)

    if err != nil {
        return err
    }

    return nil
}
func DeleteProduct(id int) error {
    err := repositories.DeleteProduct(id)

    if err != nil {
        return err
    }

    return nil
}



