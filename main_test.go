package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gleberphant/gin-api-rest/controllers"
	"github.com/gleberphant/gin-api-rest/database"
	"github.com/gleberphant/gin-api-rest/models"
	"github.com/stretchr/testify/assert"
)

func SetupServer() *gin.Engine {
	r := gin.Default()

	return r
}

func TestIndex(t *testing.T) {
	r := SetupServer()
	r.GET("/", controllers.Index)

	req := httptest.NewRequest("GET", "/", nil)
	res := httptest.NewRecorder()

	r.ServeHTTP(res, req)

	assert.Equal(t, http.StatusOK, res.Code)

	bodyEsperado, _ := json.Marshal(map[string]string{
		"msg":    "ola gin",
		"status": "true",
	})

	assert.Equal(t, string(bodyEsperado), res.Body.String())

}

func TestAlunoBuscarPorId(t *testing.T) {
	r := SetupServer()
	r.GET("/alunos/:id", controllers.AlunoBuscarPorId)

	req := httptest.NewRequest("GET", "/alunos/5", nil)
	res := httptest.NewRecorder()

	r.ServeHTTP(res, req)

	var aluno models.Aluno

	database.ConectaComBancoDados()

	database.DB.First(&aluno, 5)

	var bodyEsperado []byte

	if aluno.ID == 0 {
		bodyEsperado, _ = json.Marshal(map[string]string{
			"error": "Aluno Não Encontrado",
		})

	} else {
		bodyEsperado, _ = json.Marshal(aluno)
	}

	assert.Equal(t, string(bodyEsperado), res.Body.String())
}
