package service

import (
	"testing"
	entity "testing/entity/Category"
	"testing/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var categoryRepository = &repository.CategoryRepositoryMock{Mock: mock.Mock{}}
var categoryService = CategoryService{Repository: categoryRepository}

func TestCategoryService_Get(t *testing.T) {
	categoryRepository.Mock.On("FindById", "10").Return(nil)

	category, err := categoryService.Get("10")
	assert.Nil(t, category)
	assert.NotNil(t, err)
}

func TestCategoryService_GetFound(t *testing.T) {
	category := entity.Category{
		Id:   "11",
		Name: "Gadget",
	}
	categoryRepository.Mock.On("FindById", "11").Return(category)

	categoryResult, err := categoryService.Get("11")
	assert.NotNil(t, categoryResult)
	assert.Nil(t, err)
	assert.Equal(t, category.Id, categoryResult.Id)
	assert.Equal(t, category.Name, categoryResult.Name)
}
