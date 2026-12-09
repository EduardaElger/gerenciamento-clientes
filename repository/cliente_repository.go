package repository

import "gerenciamento-clientes/models"

type ClienteRepository interface {
	Cadastrar(cliente *models.Cliente) bool
	BuscarPorID(id int) (*models.Cliente, bool)
	BuscarPorNome(nome string) (*models.Cliente, bool)
	AtualizarEmail(nome string, novoEmail string) bool
	Inativar(id int) bool
	ListarAtivos() []*models.Cliente
	Reativar(id int) bool
	Excluir(id int) bool
}
