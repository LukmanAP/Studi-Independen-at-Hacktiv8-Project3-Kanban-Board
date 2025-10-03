package handler

import (
	"final_project_3/dto"
	"final_project_3/pkg/errs"
	"final_project_3/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type userHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) userHandler {
	return userHandler{userService: userService}
}

// CreateUser godoc
// @Summary Register user baru
// @Description Mendaftarkan user baru
// @Tags Users
// @Accept json
// @Produce json
// @Param payload body dto.NewUserRequest true "User payload"
// @Success 201 {object} dto.NewUserResponse
// @Failure 422 {object} errs.ErrorData
// @Router /users/register [post]
func (uh *userHandler) CreateUser(ctx *gin.Context) {
	var userPayload dto.NewUserRequest
	if err := ctx.ShouldBindJSON(&userPayload); err != nil {
		errBind := errs.NewUnprocessableEntityResponse("invalid request body")
		ctx.JSON(errBind.Status(), errBind)
		return
	}
	response, err := uh.userService.CreateUser(&userPayload)
	if err != nil {
		ctx.JSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusCreated, response)
}

// Login godoc
// @Summary Login user
// @Description Menghasilkan JWT token untuk autentikasi
// @Tags Users
// @Accept json
// @Produce json
// @Param payload body dto.NewLoginRequest true "Login payload"
// @Success 200 {object} dto.NewLoginResponse
// @Failure 422 {object} errs.ErrorData
// @Router /users/login [post]
func (uh *userHandler) Login(ctx *gin.Context) {
	var loginPayload dto.NewLoginRequest

	if err := ctx.ShouldBindJSON(&loginPayload); err != nil {
		errBindJson := errs.NewUnprocessableEntityResponse("invalid json request body")
		ctx.AbortWithStatusJSON(errBindJson.Status(), errBindJson)
		return
	}

	resp, err := uh.userService.Login(&loginPayload)
	if err != nil {
		ctx.AbortWithStatusJSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusOK, resp)
}

// UpdateUser godoc
// @Summary Update data user
// @Description Mengupdate data user yang sedang login
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body dto.UpdateUserRequest true "Update user payload"
// @Success 200 {object} dto.UpdateUserResponse
// @Failure 401 {object} errs.ErrorData
// @Failure 422 {object} errs.ErrorData
// @Router /users/update-account [put]
func (uh *userHandler) UpdateUser(ctx *gin.Context) {
	var userPayload dto.UpdateUserRequest

	if err := ctx.ShouldBindJSON(&userPayload); err != nil {
		errBindJson := errs.NewUnprocessableEntityResponse("invalid json request body")
		ctx.AbortWithStatusJSON(errBindJson.Status(), errBindJson)
		return
	}

	jwtClaims := ctx.MustGet("user").(jwt.MapClaims)
	userPayload.ID = uint(jwtClaims["id"].(float64))

	resp, err := uh.userService.UpdateUser(&userPayload)
	if err != nil {
		ctx.AbortWithStatusJSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusOK, resp)
}

// DeleteUser godoc
// @Summary Hapus akun user
// @Description Menghapus akun user yang sedang login
// @Tags Users
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 401 {object} errs.ErrorData
// @Router /users/delete-account [delete]
func (uh *userHandler) DeleteUser(ctx *gin.Context) {
	jwtClaims := ctx.MustGet("user").(jwt.MapClaims)
	userId := uint(jwtClaims["id"].(float64))

	err := uh.userService.DeleteUser(userId)
	if err != nil {
		ctx.AbortWithStatusJSON(err.Status(), err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Your account has been successfully deleted",
	})
}