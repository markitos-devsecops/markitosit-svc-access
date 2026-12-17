package test

import (
	"context"
)

type HasherStubSpy struct {
	PingCalled bool
	HashCalled bool
}

func NewHasherStubSpy() *HasherStubSpy {
	return &HasherStubSpy{
		PingCalled: false,
		HashCalled: false,
	}
}

func (r *HasherStubSpy) Ping(ctx context.Context) error {
	r.PingCalled = true
	return nil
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
