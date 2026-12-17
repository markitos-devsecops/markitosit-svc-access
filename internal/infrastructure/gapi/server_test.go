package gapi_test

import (
	"context"
	"markitoit-svc-golden/internal/domain/types"
	"markitoit-svc-golden/internal/infrastructure/clients"
	"markitoit-svc-golden/internal/infrastructure/gapi"
	"markitoit-svc-golden/internal/test"
	"net"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	status "google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

const testPostgresDSN = "postgres://postgres:postgres@localhost:5433/service_credentials?sslmode=disable"

var hasher = clients.NewBCryptHasher()
var tokener = clients.NewJWTTokener()
var repository, err = clients.NewPostgresRepository(testPostgresDSN)

func TestHealthy(t *testing.T) {
	server := gapi.NewServer(repository, hasher, tokener)

	response, err := server.Healthy(t.Context(), &emptypb.Empty{})

	require.NoError(t, err)
	assert.Equal(t, "ok", response.Metrics.AsMap()["database"])
}

func TestCredentialServiceEndToEnd(t *testing.T) {
	client := startTestServer(t, gapi.NewServer(repository, hasher, tokener))

	registerResponse, err := client.Register(t.Context(), &gapi.RegisterCredentialRequest{
		Username: test.VALID_USERNAME,
		Hash:     test.VALID_HASH,
		Tags:     test.VALID_TAGS,
	})
	require.NoError(t, err)
	require.NotEmpty(t, registerResponse.Id)

	loginResponse, err := client.Login(t.Context(), &gapi.LoginRequest{
		Username: test.VALID_USERNAME,
		Hash:     test.VALID_HASH,
	})
	require.NoError(t, err)
	require.NotEmpty(t, loginResponse.Token)

	t.Cleanup(func() {
		_, _ = client.Delete(context.Background(), &gapi.DeleteCredentialRequest{Id: registerResponse.Id})
	})

	_, err = client.Get(t.Context(), &gapi.GetCredentialRequest{Id: registerResponse.Id})
	require.NoError(t, err)

	_, err = client.Update(t.Context(), &gapi.UpdateCredentialRequest{
		Id:       registerResponse.Id,
		Username: "updated-username@gmail.com",
		Hash:     strings.Repeat("x", types.HASH_HOW_MANY_CHARS),
		Tags:     "updated,tag",
	})
	require.NoError(t, err)

	credential, err := client.Get(t.Context(), &gapi.GetCredentialRequest{Id: registerResponse.Id})
	require.NoError(t, err)
	assert.Equal(t, "updated-username@gmail.com", credential.Username)
	assert.Equal(t, strings.Repeat("x", types.HASH_HOW_MANY_CHARS), credential.Hash)
	assert.Equal(t, "updated,tag", credential.Tags)

	_, err = client.Delete(t.Context(), &gapi.DeleteCredentialRequest{Id: registerResponse.Id})
	require.NoError(t, err)

	_, err = client.Get(t.Context(), &gapi.GetCredentialRequest{Id: registerResponse.Id})
	assert.Equal(t, codes.NotFound, status.Code(err))
}

func startTestServer(t *testing.T, service gapi.CredentialServiceServer) gapi.CredentialServiceClient {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	server := grpc.NewServer()
	gapi.RegisterCredentialServiceServer(server, service)

	go func() {
		_ = server.Serve(listener)
	}()

	t.Cleanup(func() {
		server.Stop()
		_ = listener.Close()
	})

	connection, err := grpc.NewClient(
		listener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = connection.Close()
	})

	return gapi.NewCredentialServiceClient(connection)
}
