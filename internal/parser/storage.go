package storage

import (
	"productStorage/internal/models"
	"productStorage/internal/storage"
)

type productStorage interface{
	Add(product *models.Product)
	GetAll() []*models.Product
}

type Storage struct{
	Products []*models.Product
}

func NewStorage() productStorage{
	return &Storage{
		products: make([]*models.Product, 0)
	}
}

func (storage *Storage) Add (product *models.Product) {
	storage.product = append(storage.products, product)
}

func (storage *Storage) GetAll() []*models.Product