package ops

import (
	"errors"
	"strconv"
	"strings"
	"unicode"
)

// ----
type token_tipo int

const (
	token_nil token_tipo = iota
	token_numero
	token_string
	token_nome
	token_op
	token_delim
	token_default
	token_ponto
)

type token struct {
	valor any
	tipo  token_tipo
}

var input_index = 0
var string_input = ""
var len_string_input = 0

//---

// OPERADORES--
func get_token_precedence(t token) int {
	switch t.valor {
	// case "|":
	// 	return -2
	// case "&":
	// 	return -1
	case "==", ">", "<", ">=", "<=", "!=", "contem", "inicia", "finaliza":
		return 0
	case "+", "-":
		return 1
	case "*", "/":
		return 2
	case "u-", "!", "maiusculo", "minusculo", "corte":
		return 3
	default:
		return -67
	}
}
func is_token_operator(r rune) bool {
	switch r {
	case '+', '-', '*', '/', '=', '>', '<', '!':
		return true
	}
	return false
}
func is_string_operator(s string) bool {
	switch s {
	case "contem", "inicia", "finaliza", "maiusculo", "minusculo", "corte":
		return true
	}
	return false
}

//------------

func get_token_tipo(input rune) token_tipo {
	switch {
	case input == '.':
		return token_ponto

	case unicode.IsLetter(input) || input == '_' || input == '#' || input == '@':
		return token_nome

	case unicode.IsDigit(input):
		return token_numero

	case is_token_operator(input):
		return token_op

	case input == '(' || input == ')' || input == '\'' || input == '"':
		return token_delim

	default:
		return token_default
	}
}

// para ler os tokens de tipo numero ou nome. considera o ponto como parte do token
func ler_continuo(tipo token_tipo) token {
	var valor strings.Builder
	for ; input_index < len_string_input; input_index++ {
		token_tipo := get_token_tipo(rune(string_input[input_index]))
		if token_tipo != tipo && token_tipo != token_ponto {
			break
		}
		valor.WriteString(string(string_input[input_index]))
	}
	input_index--
	return token{valor.String(), tipo}
}

func ler_string(delim rune) (token, error) {
	valor := ""
	input_index++
	for ; input_index < len_string_input; input_index++ {
		if rune(string_input[input_index]) == delim {
			break
		}

		valor += string(string_input[input_index])
	}
	if input_index >= len_string_input {
		return token{}, errors.New("String nao terminada")
	}
	if rune(string_input[input_index]) != delim {
		return token{}, errors.New("String nao terminada")
	}
	return token{valor, token_string}, nil
}

// se conseguir, le o proximo porraloca e incrementa o contador
func ler_proximo() rune {
	input_index++
	if input_index < len_string_input {
		return rune(string_input[input_index])
	}
	return 0
}

// transformar input string em uma lista de tokens (sem ordem)
func get_tokens(input string) ([]token, error) {
	string_input = input
	input_index = 0
	len_string_input = len(string_input)

	var tokens []token

	for ; input_index < len_string_input; input_index++ {
		char := rune(string_input[input_index])
		token_tipo := get_token_tipo(char)

		switch token_tipo {
		case token_numero:
			novo := ler_continuo(token_tipo)
			valor, err := strconv.ParseFloat(novo.valor.(string), 64)
			if err != nil {
				return nil, errors.New("Falha ao interpretar o número: '" + novo.valor.(string) + "'")
			}
			novo.valor = valor
			tokens = append(tokens, novo)
		case token_nome:
			novo := ler_continuo(token_tipo)
			if is_string_operator(novo.valor.(string)) {
				novo.tipo = token_op
			}
			tokens = append(tokens, novo)

		default:
			switch char {
			case '.':
				tokens = append(tokens, token{".", token_ponto})
			case '-':
				resultado := string(char)

				if len(tokens) == 0 {
					resultado = "u-"
				} else {
					ultimo := tokens[len(tokens)-1].tipo
					if ultimo == token_op {
						resultado = "u-"
					}
				}
				tokens = append(tokens, token{resultado, token_op})
			case '+', '*', '/':
				tokens = append(tokens, token{string(char), token_op})
			case '=', '!', '>', '<':
				if ler_proximo() == '=' {
					tokens = append(tokens, token{string(char) + "=", token_op})
				} else {
					tokens = append(tokens, token{string(char), token_op})
					input_index--
				}
			case '\'', '"':
				novo, err := ler_string(char)
				if err != nil {
					return nil, err
				}
				tokens = append(tokens, novo)
			case '(', ')':
				tokens = append(tokens, token{string(char), token_delim})
			}

		}

	}

	//fmt.Println("sem ordem:", tokens)
	return tokens, nil
}

// organiza tokens para interpretacao com stack
func ordenar_tokens(input []token) ([]token, error) {
	var stack []token
	var final []token

	for _, token := range input {
		// fmt.Println("stack:", stack)
		// fmt.Println("final:", final)
		// fmt.Println()

		if token.tipo == token_numero || token.tipo == token_string || token.tipo == token_nome {
			final = append(final, token)
			continue
		}
		if token.tipo == token_nome && (token.valor.(string)[0] == '#' || token.valor.(string)[0] == '@') {
			final = append(final, token)
			continue
		}
		if len(stack) <= 0 {
			stack = append(stack, token)
			continue
		}
		if token.valor == ")" {
			for {
				if len(stack) == 0 {
					return final, errors.New("Parenteses desbalanceados")
				}

				if stack[len(stack)-1].valor == "(" {
					stack = stack[:len(stack)-1]
					break
				}
				final = append(final, stack[len(stack)-1])
				stack = stack[:len(stack)-1]
			}
			continue
		}
		if token.valor == "(" {
			stack = append(stack, token)
			continue
		}

		for {
			p_self := get_token_precedence(token)
			p_past := get_token_precedence(stack[len(stack)-1])

			if p_self < p_past {
				final = append(final, stack[len(stack)-1])
				stack = stack[:len(stack)-1]
			}

			if len(stack) == 0 || p_self >= p_past {
				stack = append(stack, token)
				break
			}
		}

	}
	for {
		if len(stack) == 0 {
			break
		}

		if stack[len(stack)-1].valor == "(" {
			return final, errors.New("Parenteses desbalanceados")
		}

		final = append(final, stack[len(stack)-1])
		stack = stack[:len(stack)-1]
	}

	//fmt.Println("com ordem:", final)
	return final, nil
}

func preparar_operacao(input string) ([]token, error) {
	if input == "" {
		return nil, errors.New("Operação vazia...")
	}

	toks, err := get_tokens(input)
	if err != nil {
		return nil, errors.New("Expressão: '" + input + "' criou um erro: " + err.Error())
	}

	toks, err = ordenar_tokens(toks)
	if err != nil {
		return nil, errors.New("Expressão: '" + input + "' criou um erro: " + err.Error())
	}

	return toks, nil
}
