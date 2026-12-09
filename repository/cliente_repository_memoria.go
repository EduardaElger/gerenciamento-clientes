package repository

import "gerenciamento-clientes/models"

type ClienteRepositoryMemoria struct {
	clientes map[int]*models.Cliente
}

func NovoClienteRepository() *ClienteRepositoryMemoria {
	return &ClienteRepositoryMemoria{
		clientes: make(map[int]*models.Cliente),
	}
}

func (r *ClienteRepositoryMemoria) Cadastrar(cliente *models.Cliente) bool {
	if cliente == nil {
		return false
	}

	if _, existe := r.clientes[cliente.ID]; existe {
		return false
	}

	r.clientes[cliente.ID] = cliente
	return true
}

func (r *ClienteRepositoryMemoria) BuscarPorID(id int) (*models.Cliente, bool) {
	cliente, existe := r.clientes[id]
	if !existe {
		return nil, false
	}

	return cliente, true
}

func (r *ClienteRepositoryMemoria) BuscarPorNome(nome string) (*models.Cliente, bool) {
	for _, cliente := range r.clientes {
		if cliente != nil && cliente.Nome == nome {
			return cliente, true
		}
	}

	return nil, false
}

func (r *ClienteRepositoryMemoria) AtualizarEmail(nome string, novoEmail string) bool {
	cliente, existe := r.BuscarPorNome(nome)
	if !existe {
		return false
	}

	cliente.Contato.Email = novoEmail
	return true
}

func (r *ClienteRepositoryMemoria) Inativar(id int) bool {
	cliente, existe := r.clientes[id]
	if !existe || cliente == nil {
		return false
	}

	cliente.Ativo = false
	return true
}

func (r *ClienteRepositoryMemoria) ListarAtivos() []*models.Cliente {
	clientesAtivos := make([]*models.Cliente, 0)

	for _, cliente := range r.clientes {
		if cliente != nil && cliente.Ativo {
			clientesAtivos = append(clientesAtivos, cliente)
		}
	}

	return clientesAtivos
}

func (r *ClienteRepositoryMemoria) Reativar(id int) bool {
	cliente, existe := r.clientes[id]
	if !existe || cliente == nil {
		return false
	}

	cliente.Ativo = true
	return true
}

func (r *ClienteRepositoryMemoria) Excluir(id int) bool {
	cliente, existe := r.clientes[id]
	if !existe || cliente == nil {
		return false
	}

	delete(r.clientes, id)
	return true
}

// Verifica em tempo de compilação se a struct implementa a interface.
var _ ClienteRepository = (*ClienteRepositoryMemoria)(nil)
