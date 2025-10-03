package handler

import (
	"final_project_3/dto"
	"final_project_3/pkg/errs"
	"final_project_3/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type taskHandler struct {
	taskService service.TaskService
}

func NewTaskHandler(taskService service.TaskService) taskHandler {
	return taskHandler{taskService: taskService}
}

// CreateTask godoc
// @Summary Buat task baru
// @Description Membuat task baru untuk user yang login
// @Tags Tasks
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body dto.NewTaskRequest true "Task payload"
// @Success 201 {object} dto.NewTaskResponse
// @Failure 401 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Router /tasks/ [post]
func (th *taskHandler) CreateTask(ctx *gin.Context) {
	var taskPayload dto.NewTaskRequest
	if err := ctx.ShouldBindJSON(&taskPayload); err != nil {
		errBind := errs.NewUnprocessableEntityResponse("invalid request body")
		ctx.JSON(errBind.Status(), errBind)
		return
	}
	jwtClaims := ctx.MustGet("user").(jwt.MapClaims)
	taskPayload.UserID = uint(jwtClaims["id"].(float64))
	response, err := th.taskService.CreateTask(&taskPayload)
	if err != nil {
		ctx.JSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusCreated, response)
}

// GetTasks godoc
// @Summary Ambil semua tasks
// @Description Mendapatkan daftar semua tasks
// @Tags Tasks
// @Security BearerAuth
// @Produce json
// @Success 200 {array} dto.GetTasksResponse
// @Failure 401 {object} errs.ErrorData
// @Router /tasks/ [get]
func (th *taskHandler) GetTasks(ctx *gin.Context) {
	response, err := th.taskService.GetTasks()
	if err != nil {
		ctx.JSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// UpdateTask godoc
// @Summary Update task
// @Description Mengupdate task milik user (atau admin)
// @Tags Tasks
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param taskId path int true "Task ID"
// @Param payload body dto.UpdateTaskRequest true "Update task payload"
// @Success 200 {object} dto.UpdateTaskResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} errs.ErrorData
// @Failure 403 {object} map[string]string
// @Failure 422 {object} errs.ErrorData
// @Router /tasks/{taskId} [put]
func (th *taskHandler) UpdateTask(ctx *gin.Context) {
	var taskPayload dto.UpdateTaskRequest
	if err := ctx.ShouldBindJSON(&taskPayload); err != nil {
		errBind := errs.NewUnprocessableEntityResponse("invalid request body")
		ctx.JSON(errBind.Status(), errBind)
		return
	}
	param := ctx.Param("taskId")
	taskId, errConv := strconv.Atoi(param)
	if errConv != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": errConv.Error(),
		})
		return
	}
	taskPayload.ID = uint(taskId)
	response, err := th.taskService.UpdateTask(&taskPayload)
	if err != nil {
		ctx.JSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// UpdateTaskStatus godoc
// @Summary Update status task
// @Description Mengupdate status (boolean) task
// @Tags Tasks
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param taskId path int true "Task ID"
// @Param payload body dto.UpdateTaskStatusRequest true "Update task status payload"
// @Success 200 {object} dto.UpdateTaskResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} errs.ErrorData
// @Failure 403 {object} map[string]string
// @Failure 422 {object} errs.ErrorData
// @Router /tasks/update-status/{taskId} [patch]
func (th *taskHandler) UpdateTaskStatus(ctx *gin.Context) {
	var taskPayload dto.UpdateTaskStatusRequest
	if err := ctx.ShouldBindJSON(&taskPayload); err != nil {
		errBind := errs.NewUnprocessableEntityResponse("invalid request body")
		ctx.JSON(errBind.Status(), errBind)
		return
	}
	param := ctx.Param("taskId")
	taskId, errConv := strconv.Atoi(param)
	if errConv != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": errConv.Error(),
		})
		return
	}
	taskPayload.ID = uint(taskId)
	response, err := th.taskService.UpdateTaskStatus(&taskPayload)
	if err != nil {
		ctx.JSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// UpdateTaskCategory godoc
// @Summary Update category task
// @Description Mengupdate category dari task
// @Tags Tasks
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param taskId path int true "Task ID"
// @Param payload body dto.UpdateTaskCategoryRequest true "Update task category payload"
// @Success 200 {object} dto.UpdateTaskResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} errs.ErrorData
// @Failure 403 {object} map[string]string
// @Failure 422 {object} errs.ErrorData
// @Router /tasks/update-category/{taskId} [patch]
func (th *taskHandler) UpdateTaskCategory(ctx *gin.Context) {
	var taskPayload dto.UpdateTaskCategoryRequest
	if err := ctx.ShouldBindJSON(&taskPayload); err != nil {
		errBind := errs.NewUnprocessableEntityResponse("invalid request body")
		ctx.JSON(errBind.Status(), errBind)
		return
	}
	param := ctx.Param("taskId")
	taskId, errConv := strconv.Atoi(param)
	if errConv != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": errConv.Error(),
		})
		return
	}
	taskPayload.ID = uint(taskId)
	response, err := th.taskService.UpdateTaskCategory(&taskPayload)
	if err != nil {
		ctx.JSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// DeleteTask godoc
// @Summary Hapus task
// @Description Menghapus task milik user (atau admin)
// @Tags Tasks
// @Security BearerAuth
// @Produce json
// @Param taskId path int true "Task ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} errs.ErrorData
// @Failure 403 {object} map[string]string
// @Router /tasks/{taskId} [delete]
func (th *taskHandler) DeleteTask(ctx *gin.Context) {
	param := ctx.Param("taskId")
	taskId, errConv := strconv.Atoi(param)
	if errConv != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": errConv.Error(),
		})
		return
	}
	err := th.taskService.DeleteTask(taskId)
	if err != nil {
		ctx.JSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Task has been successfully deleted",
	})
}