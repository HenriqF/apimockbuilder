package api

import (
	ops "apimockbuilder/operacoes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/bytedance/gopkg/util/logger"
)

type Resposta struct {
	Status  float64
	Headers map[string][]string
	Corpo   any

	valida bool
}

type t_ambiente map[string]ops.Valor
type t_casos map[string]any

/*
	MELHOR LISTA DE AFAZERES JAMAIS INVENTADA...:

	- RESOLVER RECURSIVAMENTE "body" COM UMA NOVA FUNCAO EM executar_resposta!!!!!!!!!!
*/

func executar_resposta(bloco []any, ambiente t_ambiente) (t_ambiente, Resposta, error) {
	if len(bloco) == 1 {
		return ambiente, Resposta{Status: 200, valida: true}, nil
	}

	resposta := Resposta{}
	resposta.valida = true
	informacao := bloco[1].(map[string]any)
	novo_ambiente := ambiente

	status_string, existe := informacao["status"].(string)
	if existe {
		valor, ambiente_r, err := avaliar_expressao(status_string, novo_ambiente)
		if err != nil {
			return ambiente, Resposta{}, err
		}
		if valor.Tipo == ops.Tipo_numero {
			novo_ambiente = ambiente_r
			resposta.Status = valor.Valor.(float64)
		}
		if valor.Tipo == ops.Tipo_string {
			conv, err := strconv.Atoi(valor.Valor.(string))
			if err == nil {
				resposta.Status = float64(conv)
			} else {
				return ambiente, Resposta{}, fmt.Errorf("O campo status deve ser numérico mas é (%v)", valor.Valor)
			}
		}

	}

	headers, existe := informacao["headers"].([]any)
	if existe {
		for _, e := range headers {
			elemento, ok := e.([]any)
			if !ok || len(elemento) != 2 {
				continue
			}
			chave, oka := elemento[0].(string)
			valor, okb := elemento[1].(string)
			if !oka || !okb {
				continue
			}

			chave_resposta, ambiente_r, err := avaliar_expressao(chave, novo_ambiente)
			if err != nil {
				return ambiente, Resposta{}, err
			}
			valor_resposta, ambiente_r, err := avaliar_expressao(valor, ambiente_r)
			if err != nil {
				return ambiente, Resposta{}, err
			}
			chave = chave_resposta.Valor_para_string()
			valor = valor_resposta.Valor_para_string()

			if resposta.Headers == nil {
				resposta.Headers = make(map[string][]string)
			}

			resposta.Headers[chave] = append(resposta.Headers[chave], valor)
		}
	}

	corpo, existe := informacao["body"]
	if existe {
		corpo_processado := corpo

		if mapa, ok := corpo.(map[string]any); ok {
			corpo_processado = make(map[string]any)
			for key, value := range mapa {
				if _, ok := value.(string); !ok {
					continue
				}

				res_key, ambiente_r, err := avaliar_expressao(key, novo_ambiente)
				if err != nil {
					return ambiente, Resposta{}, err
				}
				novo_ambiente = ambiente_r

				res_val, ambiente_r, err := avaliar_expressao(value.(string), novo_ambiente)
				if err != nil {
					return ambiente, Resposta{}, err
				}
				novo_ambiente = ambiente_r

				corpo_processado.(map[string]any)[res_key.Valor_para_string()] = res_val.Valor
			}

		}
		if conteudo, ok := corpo.(string); ok {
			res, ambiente_r, err := avaliar_expressao(conteudo, novo_ambiente)
			if err != nil {
				return ambiente, Resposta{}, err
			}
			novo_ambiente = ambiente_r
			corpo_processado = res.Valor
		}

		resposta.Corpo = corpo_processado
	}

	// fmt.Println(resposta)
	return novo_ambiente, resposta, nil
}

func executar_acao(bloco []any, ambiente t_ambiente) (t_ambiente, Resposta, error) {
	acao := bloco[0].(string)

	if acao == "resposta" {
		return executar_resposta(bloco, ambiente)
	}

	return ambiente, Resposta{}, nil
}

// Interpreta a expressao e retorna seu valor. Também verifica se o caractere inicial é @
func avaliar_expressao(exp string, ambiente t_ambiente) (ops.Valor, t_ambiente, error) {
	if len(exp) == 0 {
		return ops.Novo_valor_nil(), ambiente, nil
	}
	if exp[0] != '@' {
		// conversao, err := strconv.Atoi(exp)
		// if err == nil {
		// 	return ops.Novo_valor_numero(float64(conversao)), ambiente, nil
		// }

		return ops.Novo_valor_string(exp), ambiente, nil
	}

	res, ambiente_r, err := ops.Executar(exp[1:], ambiente)
	if err != nil {
		return ops.Valor{}, ambiente, err
	}
	return res, ambiente_r, nil
}

// Executa também recursivamenet blocos de casos. Retorna uma "Resposta"
func executar_expressao(exp string, casos t_casos, ambiente t_ambiente) (t_ambiente, Resposta, error) {
	res, ambiente_r, err := ops.Executar(exp, ambiente)
	if err != nil {
		return ambiente, Resposta{}, err
	}
	ambiente = ambiente_r

	caso := "s"
	if res.Tipo == ops.Tipo_numero && res.Valor == float64(0) {
		caso = "n"
	} else if res.Tipo == ops.Tipo_string {
		caso = res.Valor.(string)
	}

	sub_blocos, existe := casos[caso]
	if !existe {
		return ambiente, Resposta{}, nil
	}

	ambiente_r, resp, err := processar_blocos(sub_blocos, ambiente)
	if err != nil {
		return ambiente, Resposta{}, err
	}
	ambiente = ambiente_r

	return ambiente, resp, nil
}

func executar_bloco(bloco []any, ambiente t_ambiente) (t_ambiente, Resposta, error) {
	exp := bloco[0].(string)

	switch {
	case len(exp) < 1:
		return ambiente, Resposta{}, nil

	case exp[0] == '@':
		var casos t_casos = nil
		if len(bloco) > 1 {
			casos, _ = bloco[1].(map[string]any)
		}

		ambiente_r, resp, err := executar_expressao(exp[1:], casos, ambiente)
		if err != nil {
			return ambiente, Resposta{}, err
		}
		return ambiente_r, resp, nil

	default:
		ambiente_r, resp, err := executar_acao(bloco, ambiente)
		if err != nil {
			return ambiente, Resposta{}, err
		}
		return ambiente_r, resp, nil
	}
}

func get_check_bloco(candidato any) []any {
	bloco, ok := candidato.([]any)
	if !ok {
		return nil
	}
	if len(bloco) < 1 {
		return nil
	}
	if _, ok := bloco[0].(string); !ok {
		return nil
	}
	return bloco
}

func processar_blocos(blocos any, ambiente t_ambiente) (t_ambiente, Resposta, error) {
	if _, ok := blocos.([]any); !ok {
		return ambiente, Resposta{}, errors.New("Erro processando a estrutura das regras...")
	}

	for _, prox := range blocos.([]any) {
		bloco := get_check_bloco(prox)
		if bloco == nil {
			continue
		}

		ambiente_r, resp, err := executar_bloco(bloco, ambiente)
		if err != nil {
			return ambiente, Resposta{}, err
		}
		ambiente = ambiente_r

		if resp.valida {
			return ambiente, resp, nil
		}
	}

	return ambiente, Resposta{Status: 200}, nil
}

func Executar_regras(input string, ambiente t_ambiente) (t_ambiente, Resposta) {
	var blocos any
	err := json.Unmarshal([]byte(input), &blocos)
	if err != nil {
		logger.Error("Erro processando JSON - ", "erro", err)
		return ambiente, Resposta{Status: 500, Corpo: "O JSON das regras está malformado..."}
	}

	ambiente_r, resp, err := processar_blocos(blocos, ambiente)
	if err != nil {
		logger.Error("Erro processando os blocos - ", "erro", err)
		return ambiente, Resposta{Status: 500, Corpo: "Erro processando as regras...:" + err.Error()}
	}

	return ambiente_r, resp
}
