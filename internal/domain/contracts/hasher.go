package contracts

type Hasher interface {
	Hash(input string) (string, error)
}
