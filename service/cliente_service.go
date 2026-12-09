package service

import "gerenciamento-clientes/repository"

type ClienteService struct {
	repository repository.ClienteRepository
}

func NovoClienteService(repo repository.ClienteRepository) *ClienteService {
	return &ClienteService{
		repository: repo,
	}
}
