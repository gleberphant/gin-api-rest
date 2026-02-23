package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/gleberphant/gin-api-rest/controllers"
)

// rotas
func HandleRequests(r *gin.Engine) {
	r.GET("/", controllers.Index)
	r.GET("/alunos", controllers.AlunosList)
	r.POST("/alunos", controllers.AlunoCreate)
	r.GET("/alunos/:id", controllers.AlunoBuscarPorId)
	r.DELETE("alunos/:id", controllers.AlunoDelete)
	r.PATCH("alunos/:id", controllers.AlunoAtualiza)
	r.GET("/alunos/busca/:filtro/:valor", controllers.AlunoBuscar)
}
