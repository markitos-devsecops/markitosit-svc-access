package contracts

type Tokener interface {
	GenerateToken() (string, error)
}
