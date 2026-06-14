package repository

import entity "testing/entity/Category"

type CategoryRepository interface {
	FindById(id string) *entity.Category
}
