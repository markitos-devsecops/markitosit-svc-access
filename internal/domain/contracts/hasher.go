package contracts

type Hasher interface {
	Hash(input string) (string, error)
	CheckHash(hash, plain string) bool
}
