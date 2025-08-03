package models

import "time"

// Recipe represents a recipe in the system
type Recipe struct {
	ID          int       `json:"id" example:"1"`
	Title       string    `json:"title" example:"Pasta Carbonara"`
	Description string    `json:"description" example:"Classic Italian pasta dish with eggs, cheese, and pancetta"`
	Ingredients []string  `json:"ingredients" example:"pasta,eggs,cheese,pancetta"`
	Categories  []string  `json:"categories" example:"italian,pasta,main course"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RecipeCategory represents a recipe category
type RecipeCategory struct {
	ID          int       `json:"id" example:"1"`
	Name        string    `json:"name" example:"Italian"`
	Description string    `json:"description" example:"Traditional Italian cuisine"`
	Recipes     []Recipe  `json:"recipes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RecipeIngredient represents a recipe ingredient
type RecipeIngredient struct {
	ID          int       `json:"id" example:"1"`
	Name        string    `json:"name" example:"Pasta"`
	Description string    `json:"description" example:"Italian pasta"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateRecipeRequest represents the request payload for creating a recipe
type CreateRecipeRequest struct {
	Title       string   `json:"title" validate:"required" example:"Pasta Carbonara"`
	Description string   `json:"description" validate:"required" example:"Classic Italian pasta dish"`
	Ingredients []string `json:"ingredients" validate:"required" example:"pasta,eggs,cheese,pancetta"`
	Categories  []string `json:"categories" validate:"required" example:"italian,pasta,main course"`
}

// UpdateRecipeRequest represents the request payload for updating a recipe
type UpdateRecipeRequest struct {
	Title       string   `json:"title" example:"Updated Pasta Carbonara"`
	Description string   `json:"description" example:"Updated classic Italian pasta dish"`
	Ingredients []string `json:"ingredients" example:"pasta,eggs,cheese,pancetta,black pepper"`
	Categories  []string `json:"categories" example:"italian,pasta,main course,classic"`
}

type SearchRecipesRequest struct {
	Query string `json:"query"`
}

type SearchRecipesByIngredientRequest struct {
	Query string `json:"query"`
}

type GetRecipesByCategoryRequest struct {
	CategoryID int `json:"category_id"`
}

type GetRecipesByIngredientRequest struct {
	IngredientID int `json:"ingredient_id"`
}

type GetCategoriesByIngredientRequest struct {
	IngredientID int `json:"ingredient_id"`
}

type GetRecipesByIngredientAndCategoryRequest struct {
	IngredientID int `json:"ingredient_id"`
	CategoryID   int `json:"category_id"`
}

type GetRecipesByIngredientIDRequest struct {
	IngredientID int `json:"ingredient_id"`
}
