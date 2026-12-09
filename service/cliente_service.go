package service

import (
	"gerenciamento-clientes/repository"
)

type ClienteService struct {
	repository repository.ClienteRepository
}

func NovoClienteService(repo repository.ClienteRepository) *ClienteService {
	return &ClienteService{
		repository: repo,
	}
}

// func (s *ClienteService) Cadastrar(cliente *models.Cliente) bool {
// 	return false
// }
