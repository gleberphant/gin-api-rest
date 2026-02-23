package controllers

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gleberphant/gin-api-rest/database"
	"github.com/gleberphant/gin-api-rest/models"
	"gorm.io/gorm"
)

// controller
func Index(c *gin.Context) {
	c.JSON(200, map[string]any{
		"msg":    "ola gin",
		"status": "true",
	})

}

func AlunosList(c *gin.Context) {
	var alunos []models.Aluno

	database.DB.Find(&alunos)
	c.JSON(200, alunos)

}

func AlunoCreate(c *gin.Context) {
	var aluno models.Aluno

	if err := c.ShouldBindJSON(&aluno); err != nil {
		c.JSON(http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	if err := models.ValidarDados(&aluno); err != nil {
		c.JSON(http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	database.DB.Create(&aluno)
	c.JSON(200, aluno)

}

func AlunoBuscarPorId(c *gin.Context) {
	var aluno models.Aluno

	id := c.Params.ByName("id")

	database.DB.First(&aluno, id)

	if aluno.ID == 0 {
		c.JSON(http.StatusNotFound, map[string]string{
			"error": "Aluno Não Encontrado",
		})
		return
	}
	c.JSON(200, aluno)

}

func AlunoAtualiza(c *gin.Context) {
	var aluno models.Aluno

	id := c.Params.ByName("id")

	database.DB.First(&aluno, id)

	if err := c.ShouldBindBodyWithJSON(&aluno); err != nil {
		c.JSON(http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	if err := models.ValidarDados(&aluno); err != nil {
		c.JSON(http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	database.DB.Model(&aluno).UpdateColumns(&aluno)

	c.JSON(200, aluno)

}

func AlunoDelete(c *gin.Context) {

	var aluno models.Aluno

	id := c.Params.ByName("id")

	database.DB.Delete(&aluno, id)

	c.JSON(200, map[string]string{
		"msg": "aluno deletado",
	})

}

func AlunoBuscar(c *gin.Context) {
	var aluno models.Aluno

	filtro := strings.ToLower(c.Param("filtro"))
	valor := strings.ToLower(c.Param("valor"))

	if !slices.Contains([]string{"cpf", "id", "rg", "nome"}, filtro) {
		c.JSON(http.StatusNotFound, map[string]string{
			"error": "filtro inválido",
		})
		return

	}

	var result *gorm.DB

	if filtro == "nome" {
		result = database.DB.Where(filtro+" ILIKE ?", "%"+valor+"%")
	} else {
		result = database.DB.Where(map[string]any{
			filtro: valor,
		})

	}

	if result.Error != nil {
		c.JSON(http.StatusBadRequest, result.Error.Error())
		return
	}

	result.First(&aluno)

	c.JSON(200, aluno)

}
