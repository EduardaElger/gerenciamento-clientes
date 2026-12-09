package main

import (
	"fmt"

	"gerenciamento-clientes/repository"
	"gerenciamento-clientes/service"
)

func main() {
	fmt.Println("Sistema de gerenciamento de clientes")

	repo := repository.NovoClienteRepository()
	clienteService := service.NovoClienteService(repo)

	_ = clienteService
}
