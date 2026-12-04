package api

import (
	ops "apimockbuilder/operacoes"
	"apimockbuilder/projetos"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/bytedance/gopkg/util/logger"
	"github.com/gin-gonic/gin"
)

var versao string = "?"

type metrica struct {
	Vida_requests       int
	Vida_tempo          int64
	Vida_max_tempo      int64
	Vida_codigos_status map[string]int
	Vida_metodos        map[string]int

	Tempos_de_resposta []int64
	Codigos_status    []int
	Metodos          []string
}

var metricas = make(map[string]metrica)
var metricas_recente_qtd = 25

func get_corpo_string(c *gin.Context) string {
	corpo_bytes, err := c.GetRawData()
	if err != nil {
		logger.Error("Falha pegando corpo da requisicao", "endpoint", c.Request.URL.Path, "erro", err)
		return ""
	}
	return string(corpo_bytes)
}

func injetar_variaveis_ambiente(c *gin.Context, ambiente map[string]ops.Valor) t_ambiente {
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

	return ambiente
}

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

//----

func config_debug(eng *gin.Engine) {
	eng.Any("/feedback/*resto", func(c *gin.Context) {
		metodo := c.Request.Method
		caminho := c.Param("resto")
		parametro := c.Query("info")
		header := c.GetHeader("Content-Type")
		corpo := get_corpo_string(c)

		metricas_registrar(c.Request.URL.Path)

		c.Header("Date", "laura")
		c.JSON(200, gin.H{
			"corpo":     corpo,
			"metodo":    metodo,
			"caminho":   caminho,
			"parametro": parametro,
			"header":    header,
		})
	})

	eng.Any("/resposta", func(c *gin.Context) {
		corpo := get_corpo_string(c)
		ambiente := make(map[string]ops.Valor)
		ambiente = injetar_variaveis_ambiente(c, ambiente)

		metricas_registrar(c.Request.URL.Path)

		_, resposta := Executar_regras(corpo, ambiente)
		responder(resposta, c)
	})
}

func bytes_para_megabytes(b uint64) float64 {
	c := float64(b)
	return c / (1024 * 1024)
}
func config_logs(eng *gin.Engine) {
	eng.GET("/health", func(c *gin.Context) {
		metricas_registrar("/health")
		c.JSON(http.StatusOK, gin.H{
			"status": "tudo ok",
			"versao": versao,
		})
	})

	eng.GET("/metricas", func(c *gin.Context) {
		c.JSON(http.StatusOK, metricas)
	})
	eng.GET("/uso", func(c *gin.Context) {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		c.JSON(http.StatusOK, gin.H{
			"HeapMB": bytes_para_megabytes(m.Alloc),
		})
	})

	//metricas_registrar("/metricas")
}

func config_projetos(eng *gin.Engine) {
	eng.GET("/lista", func(c *gin.Context) {
		metricas_registrar("/lista")
		c.JSON(http.StatusOK, projetos.Lista_projetos())
	})

	//criar projeto
	eng.POST("/projeto/:projeto", func(c *gin.Context) {
		metricas_registrar(c.Request.URL.Path)
		nome_projeto := c.Param("projeto")

		if projetos.Novo_projeto(nome_projeto) != nil {
			c.String(http.StatusConflict, "Projeto já existe!")
			return
		}

		c.String(http.StatusOK, "Criado novo projeto: "+nome_projeto)
	})

	//criar e atualizar endpoint no projeto
	eng.Any("/config/:projeto/*endpoint", func(c *gin.Context) {
		metricas_registrar(c.Request.URL.Path)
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
		metricas_registrar(c.Request.URL.Path)
		projeto := c.Param("projeto")
		endpoint := c.Param("endpoint")

		regras, err := projetos.Get_projeto_endpoint(projeto, endpoint)
		if err != nil {
			c.String(http.StatusNotFound, err.Error())
			return
		}

		ambiente := make(map[string]ops.Valor)
		ambiente = injetar_variaveis_ambiente(c, ambiente)

		_, resposta := Executar_regras(regras, ambiente)
		responder(resposta, c)
		//no futuro, listar endpoints disponiveis do projeto.
		//c.String(http.StatusOK, "projeto funcionando: [ "+endpoint+" ]")
	})
}

func medidor_metricas() gin.HandlerFunc {
	var mutex_medidor_metricas sync.Mutex

	return gin.LoggerWithFormatter(func(c gin.LogFormatterParams) string {
		duracao := c.Latency.Microseconds()
		status := c.StatusCode
		endpoint := strings.Split(c.Path, "?")[0]

		mutex_medidor_metricas.Lock()
		defer mutex_medidor_metricas.Unlock()

		if _, existe := metricas[endpoint]; !existe {
			return ""
		}
		dados := metricas[endpoint]

		dados.Vida_requests += 1

		if len(dados.Tempos_de_resposta) >= metricas_recente_qtd {
			dados.Tempos_de_resposta = dados.Tempos_de_resposta[1:]
			dados.Codigos_status = dados.Codigos_status[1:]
			dados.Metodos = dados.Metodos[1:]
		}
		dados.Tempos_de_resposta = append(dados.Tempos_de_resposta, duracao)
		dados.Vida_tempo += duracao

		dados.Codigos_status = append(dados.Codigos_status, status)
		dados.Metodos = append(dados.Metodos, c.Method)
		dados.Vida_metodos[c.Request.Method]++
		dados.Vida_codigos_status[strconv.Itoa(status)]++
		dados.Vida_max_tempo = max(dados.Vida_max_tempo, duracao)

		metricas[endpoint] = dados
		return ""
	})
}

func metricas_registrar(path string) {
	if _, existe := metricas[path]; !existe {
		metricas[path] = metrica{0, 0, 0, make(map[string]int), make(map[string]int), []int64{}, []int{}, []string{}}
	}
}

func Start(appv string) {
	versao = appv
	gin.SetMode(gin.ReleaseMode)
	eng := gin.New()
	eng.Use(medidor_metricas())
	eng.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Next()
	})
	eng.Use(gin.LoggerWithConfig(gin.LoggerConfig{
		SkipPaths: []string{
			"/health",
			"/metricas",
			"/uso",
		},
	}))
	eng.RedirectTrailingSlash = false

	config_debug(eng)
	config_logs(eng)
	config_projetos(eng)

	err := eng.Run(":6767")
	if err != nil {
		logger.Error("Erro iniciando API...", "erro", err)
	}
}
