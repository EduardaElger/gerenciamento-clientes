
package repository

import (
	"testing"

	"gerenciamento-clientes/models"
)

func TestCadastrarEBuscarPorID(t *testing.T) {
	repo := NovoClienteRepository()

	cliente := &models.Cliente{
		ID:    1,
		Nome:  "Ana",
		Idade: 25,
		Ativo: true,
	}

	if !repo.Cadastrar(cliente) {
		t.Fatal("esperava que o cadastro fosse realizado")
	}

	clienteEncontrado, existe := repo.BuscarPorID(1)

	if !existe {
		t.Fatal("esperava encontrar o cliente")
	}

	if clienteEncontrado.Nome != "Ana" {
		t.Errorf("esperava Ana, recebeu %s", clienteEncontrado.Nome)
	}
}

func TestNaoPermitirCadastroComIDDuplicado(t *testing.T) {
	repo := NovoClienteRepository()

	cliente1 := &models.Cliente{
		ID:   1,
		Nome: "Ana",
	}

	cliente2 := &models.Cliente{
		ID:   1,
		Nome: "Maria",
	}

	if !repo.Cadastrar(cliente1) {
		t.Fatal("esperava cadastrar o primeiro cliente")
	}

	if repo.Cadastrar(cliente2) {
		t.Fatal("não deveria permitir cadastro com ID duplicado")
	}

	clienteEncontrado, existe := repo.BuscarPorID(1)

	if !existe {
		t.Fatal("esperava encontrar o cliente original")
	}

	if clienteEncontrado.Nome != "Ana" {
		t.Errorf("esperava Ana, recebeu %s", clienteEncontrado.Nome)
	}
}

func TestBuscarPorIDInexistente(t *testing.T) {
	repo := NovoClienteRepository()

	cliente, existe := repo.BuscarPorID(99)

	if existe {
		t.Error("não deveria encontrar um cliente inexistente")
	}

	if cliente != nil {
		t.Error("esperava receber nil")
	}
}

func TestInativarCliente(t *testing.T) {
	repo := NovoClienteRepository()

	cliente := &models.Cliente{
		ID:    1,
		Nome:  "Ana",
		Ativo: true,
	}

	if !repo.Cadastrar(cliente) {
		t.Fatal("esperava cadastrar o cliente")
	}

	if !repo.Inativar(1) {
		t.Fatal("esperava que o cliente fosse inativado")
	}

	clienteEncontrado, existe := repo.BuscarPorID(1)

	if !existe {
		t.Fatal("esperava encontrar o cliente após a inativação")
	}

	if clienteEncontrado.Ativo {
		t.Error("esperava que o cliente estivesse inativo")
	}
}
