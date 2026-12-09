package models

type Endereco struct {
	Rua    string
	Numero int
	Cidade string
	Estado string
}

type Contato struct {
	Email     string
	Telefones []string
}

type Cliente struct {
	ID       int
	Nome     string
	Idade    int
	Ativo    bool
	Endereco Endereco
	Contato  Contato
}
