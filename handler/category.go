package handler

import (
	"final_project_3/dto"
	"final_project_3/pkg/errs"
	"final_project_3/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type categoryHandler struct {
	categoryService service.CategoryService
}

func NewCategoryHandler(categoryService service.CategoryService) categoryHandler {
	return categoryHandler{categoryService: categoryService}
}

// CreateCategory godoc
// @Summary Buat category baru
// @Description Admin membuat category baru
// @Tags Categories
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body dto.NewCategoryRequest true "Category payload"
// @Success 201 {object} dto.NewCategoryResponse
// @Failure 401 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Router /categories/ [post]
func (ch *categoryHandler) CreateCategory(ctx *gin.Context) {
	var categoryPayload dto.NewCategoryRequest
	if err := ctx.ShouldBindJSON(&categoryPayload); err != nil {
		errBind := errs.NewUnprocessableEntityResponse("invalid request body")
		ctx.JSON(errBind.Status(), errBind)
		return
	}
	response, err := ch.categoryService.CreateCategory(&categoryPayload)
	if err != nil {
		ctx.JSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusCreated, response)
}

// GetCategories godoc
// @Summary Ambil semua categories beserta tasks
// @Description Mendapatkan daftar categories dengan relasi tasks
// @Tags Categories
// @Security BearerAuth
// @Produce json
// @Success 200 {array} dto.GetCategoriesResponse
// @Failure 401 {object} errs.ErrorData
// @Router /categories/ [get]
func (ch *categoryHandler) GetCategories(ctx *gin.Context) {
	response, err := ch.categoryService.GetCategoriesWithTasks()
	if err != nil {
		ctx.JSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// UpdateCategory godoc
// @Summary Update category
// @Description Admin mengupdate category
// @Tags Categories
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param categoryId path int true "Category ID"
// @Param payload body dto.UpdateCategoryRequest true "Update category payload"
// @Success 200 {object} dto.UpdateCategoryResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Router /categories/{categoryId} [patch]
func (ch *categoryHandler) UpdateCategory(ctx *gin.Context) {
	var categoryPayload dto.UpdateCategoryRequest
	if err := ctx.ShouldBindJSON(&categoryPayload); err != nil {
		errBind := errs.NewUnprocessableEntityResponse("invalid request body")
		ctx.JSON(errBind.Status(), errBind)
		return
	}
	param := ctx.Param("categoryId")
	categoryId, errConv := strconv.Atoi(param)
	if errConv != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": errConv.Error(),
		})
		return
	}
	categoryPayload.ID = uint(categoryId)
	response, err := ch.categoryService.UpdateCategory(&categoryPayload)
	if err != nil {
		ctx.JSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// DeleteCategory godoc
// @Summary Hapus category
// @Description Admin menghapus category
// @Tags Categories
// @Security BearerAuth
// @Produce json
// @Param categoryId path int true "Category ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} errs.ErrorData
// @Router /categories/{categoryId} [delete]
func (ch *categoryHandler) DeleteCategory(ctx *gin.Context) {
	param := ctx.Param("categoryId")
	categoryId, errConv := strconv.Atoi(param)
	if errConv != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": errConv.Error(),
		})
		return
	}
	err := ch.categoryService.DeleteCategory(categoryId)
	if err != nil {
		ctx.JSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Category has been successfully deleted",
	})
}