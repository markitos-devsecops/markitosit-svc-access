package test

type HasherStubSpy struct {
	HashCalled      bool
	CheckHashCalled bool
}

func NewHasherStubSpy() *HasherStubSpy {
	return &HasherStubSpy{
		HashCalled:      false,
		CheckHashCalled: false,
	}
}

func (r *HasherStubSpy) Hash(password string) (string, error) {
	r.HashCalled = true
	return password, nil
}

func (r *HasherStubSpy) HashHaveBeenCalled() bool {
	result := r.HashCalled

	r.HashCalled = false

	return result
}

func (r *HasherStubSpy) CheckHash(hash, plain string) bool {
	r.CheckHashCalled = true
	return hash == plain
}

func (r *HasherStubSpy) CheckHashHaveBeenCalled() bool {
	result := r.CheckHashCalled

	r.CheckHashCalled = false

	return result
}
