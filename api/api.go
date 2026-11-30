package api

import (
	ops "apimockbuilder/operacoes"
	"apimockbuilder/projetos"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

var versao string = "0.0.0"

func get_corpo_string(c *gin.Context) string {
	corpo_bytes, err := c.GetRawData()
	if err != nil {
		return ""
	}
	return string(corpo_bytes)
}

func injetar_variaveis_ambiente(c *gin.Context, ambiente map[string]ops.Valor) (t_ambiente, error) {
	metodo := c.Request.Method

	ambiente["req.metodo"] = ops.Novo_valor_string(metodo)
	parametros := c.Request.URL.Query()
	for chave, valor := range parametros {
		if len(valor) == 0 {
			ambiente["req.params."+chave] = ops.Novo_valor_nil()
		} else {
			ambiente["req.params."+chave] = ops.Novo_valor_string(valor[0])
		}
	}

	headers := c.Request.Header
	for chave, valor := range headers {
		if len(valor) == 0 {
			ambiente["req.headers."+chave] = ops.Novo_valor_nil()
		} else {
			ambiente["req.headers."+chave] = ops.Novo_valor_string(valor[0])
		}
	}

	ambiente["req.corpo"] = ops.Novo_valor_string(get_corpo_string(c))

	return ambiente, nil
}

//----

func responder(resposta Resposta, c *gin.Context) {

	header := c.Writer.Header()
	for header_key, header_vals := range resposta.Headers {
		for _, val := range header_vals {
			header.Add(header_key, val)
		}
	}

	if resposta.Corpo == nil {
		c.Status(int(resposta.Status))
		return
	}

	if corpo_string, ok := resposta.Corpo.(string); ok {
		c.String(int(resposta.Status), corpo_string)
		return
	}

	c.JSON(int(resposta.Status), resposta.Corpo)

}

func config_debug(eng *gin.Engine) {
	eng.Any("/teste/*resto", func(c *gin.Context) {
		metodo := c.Request.Method
		caminho := c.Param("resto") // c.Request.URL.Path
		parametro := c.Query("info")
		header := c.GetHeader("Content-Type")

		corpo_bytes, err := c.GetRawData()
		if err != nil {
			c.String(http.StatusBadRequest, "Corpo podre")
			return
		}
		corpo := string(corpo_bytes)

		c.Header("Date", "laura")
		c.JSON(200, gin.H{
			"corpo":     corpo,
			"metodo":    metodo,
			"caminho":   caminho,
			"parametro": parametro,
			"header":    header,
		})
	})

	eng.Any("/resposta/", func(c *gin.Context) {
		corpo := get_corpo_string(c)
		ambiente := make(map[string]ops.Valor)

		_, resposta, err := Executar_regras(corpo, ambiente)
		if err != nil {
			c.String(http.StatusBadRequest, "Corpo podre")
			return
		}
		responder(resposta, c)

		fmt.Println("COISAS")
	})
}

func config_triviais(eng *gin.Engine) {
	eng.GET("/lista", func(c *gin.Context) {
		c.JSON(http.StatusOK, projetos.Lista_projetos())
	})

	eng.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "tudo ok",
			"versao": versao,
		})
	})
}

func config_projetos(eng *gin.Engine) {
	//criar projeto
	eng.POST("/projeto/:projeto", func(c *gin.Context) {
		nome_projeto := c.Param("projeto")

		if projetos.Novo_projeto(nome_projeto) != nil {
			c.String(http.StatusOK, "Projeto já existe!")
			return
		}

		c.String(http.StatusOK, "Criado novo projeto: "+nome_projeto)
	})

	//criar e atualizar endpoint no projeto
	eng.Any("/config/:projeto/*endpoint", func(c *gin.Context) {
		if c.Request.Method != "POST" && c.Request.Method != "PUT" {
			c.String(http.StatusMethodNotAllowed, "método sem suporte")
			return
		}

		projeto := c.Param("projeto")
		endpoint := c.Param("endpoint")
		corpo := get_corpo_string(c)

		err := projetos.Get_projeto(projeto)
		if err != nil {
			c.String(http.StatusNotFound, "projeto ainda nao existe..")
			return
		}

		if c.Request.Method == "POST" {
			err = projetos.Criar_endpoint(projeto, endpoint, corpo)
		} else {
			err = projetos.Editar_endpoint(projeto, endpoint, corpo)
		}

		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		if c.Request.Method == "POST" {
			c.String(http.StatusOK, "endpoint criado.")
		} else {
			c.String(http.StatusOK, "endpoint atualizado.")
		}

	})

	//acessar endpoint do projeto
	eng.Any("/live/:projeto/*endpoint", func(c *gin.Context) {
		projeto := c.Param("projeto")
		endpoint := c.Param("endpoint")

		regras, err := projetos.Get_projeto_endpoint(projeto, endpoint)
		if err != nil {
			c.String(http.StatusOK, err.Error())
			return
		}

		ambiente := make(map[string]ops.Valor)
		ambiente, err = injetar_variaveis_ambiente(c, ambiente)
		if err != nil {
			c.String(http.StatusBadRequest, "Endpoint mal configurado: "+err.Error())
			return
		}

		_, resposta, err := Executar_regras(regras, ambiente)
		if err != nil {
			c.String(http.StatusBadRequest, "Endpoint mal configurado: "+err.Error())
			return
		}
		responder(resposta, c)

		//no futuro, listar endpoints disponiveis do projeto.
		//c.String(http.StatusOK, "projeto funcionando: [ "+endpoint+" ]")
	})
}

func Start(appv string) {
	versao = appv
	eng := gin.Default()

	config_debug(eng)
	config_triviais(eng)
	config_projetos(eng)

	eng.Run(":6767")
}
