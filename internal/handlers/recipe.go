package handlers

import (
	"recipes_api/internal/models"
	"recipes_api/pkg/utils"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

var recipes []models.Recipe
var nextID = 1

// GetRecipes godoc
// @Summary Get all recipes
// @Description Get a list of all recipes
// @Tags recipes
// @Accept json
// @Produce json
// @Param apikey query string true "API Key for authentication"
// @Security ApiKeyAuth || ApiKeyHeader || BearerAuth
// @Success 200 {object} utils.Response{data=[]models.Recipe} "Recipes retrieved successfully"
// @Failure 401 {object} utils.Response "Unauthorized - API key required"
// @Router /recipes [get]
func GetRecipes(c *fiber.Ctx) error {
	return utils.SuccessResponse(c, "Recipes retrieved successfully", recipes)
}

// GetRecipeByID godoc
// @Summary Get recipe by ID
// @Description Get a single recipe by its ID
// @Tags recipes
// @Accept json
// @Produce json
// @Param id path int true "Recipe ID"
// @Param apikey query string true "API Key for authentication"
// @Security ApiKeyAuth || ApiKeyHeader || BearerAuth
// @Success 200 {object} utils.Response{data=models.Recipe} "Recipe retrieved successfully"
// @Failure 400 {object} utils.Response "Invalid recipe ID"
// @Failure 401 {object} utils.Response "Unauthorized - API key required"
// @Failure 404 {object} utils.Response "Recipe not found"
// @Router /recipes/{id} [get]
func GetRecipeByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid recipe ID")
	}

	for _, recipe := range recipes {
		if recipe.ID == id {
			return utils.SuccessResponse(c, "Recipe retrieved successfully", recipe)
		}
	}

	return utils.ErrorResponse(c, fiber.StatusNotFound, "Recipe not found")
}

// CreateRecipe godoc
// @Summary Create a new recipe
// @Description Create a new recipe with the provided information
// @Tags recipes
// @Accept json
// @Produce json
// @Param recipe body models.CreateRecipeRequest true "Recipe data"
// @Param apikey query string true "API Key for authentication"
// @Security ApiKeyAuth || ApiKeyHeader || BearerAuth
// @Success 200 {object} utils.Response{data=models.Recipe} "Recipe created successfully"
// @Failure 400 {object} utils.Response "Invalid request body or missing required fields"
// @Failure 401 {object} utils.Response "Unauthorized - API key required"
// @Router /recipes [post]
func CreateRecipe(c *fiber.Ctx) error {
	var recipe models.CreateRecipeRequest
	if err := c.BodyParser(&recipe); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body")
	}
	if recipe.Title == "" || recipe.Description == "" || len(recipe.Ingredients) == 0 || len(recipe.Categories) == 0 {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "All fields are required")
	}
	newRecipe := models.Recipe{
		ID:          nextID,
		Title:       recipe.Title,
		Description: recipe.Description,
		Ingredients: recipe.Ingredients,
		Categories:  recipe.Categories,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	recipes = append(recipes, newRecipe)
	nextID++
	return utils.SuccessResponse(c, "Recipe created successfully", newRecipe)
}

// UpdateRecipe godoc
// @Summary Update a recipe
// @Description Update an existing recipe by ID
// @Tags recipes
// @Accept json
// @Produce json
// @Param id path int true "Recipe ID"
// @Param recipe body models.UpdateRecipeRequest true "Updated recipe data"
// @Param apikey query string true "API Key for authentication"
// @Security ApiKeyAuth || ApiKeyHeader || BearerAuth
// @Success 200 {object} utils.Response{data=models.Recipe} "Recipe updated successfully"
// @Failure 400 {object} utils.Response "Invalid recipe ID or request body"
// @Failure 401 {object} utils.Response "Unauthorized - API key required"
// @Failure 404 {object} utils.Response "Recipe not found"
// @Router /recipes/{id} [put]
func UpdateRecipe(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid recipe ID")
	}
	var recipe models.UpdateRecipeRequest
	if err := c.BodyParser(&recipe); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body")
	}
	for i, r := range recipes {
		if r.ID == id {
			recipes[i].Title = recipe.Title
			recipes[i].Description = recipe.Description
			recipes[i].Ingredients = recipe.Ingredients
			recipes[i].Categories = recipe.Categories
			recipes[i].UpdatedAt = time.Now()
			return utils.SuccessResponse(c, "Recipe updated successfully", recipes[i])
		}
	}
	return utils.ErrorResponse(c, fiber.StatusNotFound, "Recipe not found")
}

// DeleteRecipe godoc
// @Summary Delete a recipe
// @Description Delete a recipe by ID
// @Tags recipes
// @Accept json
// @Produce json
// @Param id path int true "Recipe ID"
// @Param apikey query string true "API Key for authentication"
// @Security ApiKeyAuth || ApiKeyHeader || BearerAuth
// @Success 200 {object} utils.Response "Recipe deleted successfully"
// @Failure 400 {object} utils.Response "Invalid recipe ID"
// @Failure 401 {object} utils.Response "Unauthorized - API key required"
// @Failure 404 {object} utils.Response "Recipe not found"
// @Router /recipes/{id} [delete]
func DeleteRecipe(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid recipe ID")
	}
	for i, r := range recipes {
		if r.ID == id {
			recipes = append(recipes[:i], recipes[i+1:]...)
			return utils.SuccessResponse(c, "Recipe deleted successfully", nil)
		}
	}
	return utils.ErrorResponse(c, fiber.StatusNotFound, "Recipe not found")
}
