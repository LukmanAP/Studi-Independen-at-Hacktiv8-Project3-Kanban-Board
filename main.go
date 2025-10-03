// @title Kanban Board API
// @version 1.0
// @description REST API untuk manajemen tugas (Kanban) dengan autentikasi JWT dan otorisasi role.
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package main

import "final_project_3/handler"

func main() {
	handler.StartApp()
}