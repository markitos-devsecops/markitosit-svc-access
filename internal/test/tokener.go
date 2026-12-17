package test

type TokenerStubSpy struct {
	generateCalled bool
}

func NewTokenerStubSpy() *TokenerStubSpy {
	return &TokenerStubSpy{
		generateCalled: false,
	}
}

func (t *TokenerStubSpy) GenerateToken(userId string) (string, error) {
	t.generateCalled = true

	return "token", nil
}

func (t *TokenerStubSpy) GenerateTokenHaveBeenCalled() bool {
	result := t.generateCalled

	t.generateCalled = false

	return result
}
