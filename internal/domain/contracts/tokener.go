package contracts

type Tokener interface {
	GenerateToken(userId string) (string, error)
}
