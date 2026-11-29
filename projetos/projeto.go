package projetos

import (
	"errors"
)

type endpoint struct {
	lugar  string
	regras string
}

var projetos = make(map[string][]endpoint)

func Lista_projetos() []string {
	resultado := []string{}

	for proj := range projetos {
		resultado = append(resultado, proj)
	}

	return resultado
}

func Get_projeto(nome string) error {
	_, existe := projetos[nome]
	if !existe {
		return errors.New("projeto nao existe.")
	}
	return nil
}

func Get_projeto_endpoint(projeto string, lugar string) (string, error) {
	lista, existe := projetos[projeto]
	if !existe {
		return "", errors.New("projeto não existe...")
	}

	index := -1
	for i, end := range lista {
		if end.lugar == lugar {
			index = i
			break
		}
	}

	if index == -1 {
		return "", errors.New("endpoint não existe..")
	}

	return lista[index].regras, nil
}

func Novo_projeto(nome string) error {
	if _, existe := projetos[nome]; existe {
		return errors.New("projeto já exiset")
	}
	projetos[nome] = make([]endpoint, 0)
	return nil
}


func Editar_endpoint(projeto string, lugar string, regras string) error {
	lista, _ := projetos[projeto]

	for i, end := range lista {
		if end.lugar == lugar {
			lista[i].regras = regras
			return nil
		}
	}

	return errors.New("endpoint não existe...")
}

func Criar_endpoint(projeto string, lugar string, regras string) error {
	lista, _ := projetos[projeto]

	for _, end := range lista {
		if end.lugar == lugar {
			return errors.New("endpoint já existe...")
		}
	}

	projetos[projeto] = append(projetos[projeto], endpoint{lugar, regras})
	return nil
}
