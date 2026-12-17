package gapi

import (
	"context"
	"errors"
	"markitoit-svc-golden/internal/application"
	"markitoit-svc-golden/internal/domain/contracts"
	"markitoit-svc-golden/internal/domain/models"
	"markitoit-svc-golden/internal/domain/types"
	"markitoit-svc-golden/internal/infrastructure/clients"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ CredentialServiceServer = (*Server)(nil)

var (
	ErrRequestRequired = status.Error(codes.InvalidArgument, "request is required")
)

type Server struct {
	UnimplementedCredentialServiceServer

	repository      contracts.Repository
	loginUseCase    *application.LoginUseCase
	registerUseCase *application.RegisterUseCase
	updateUseCase   *application.UpdateUseCase
	getUseCase      *application.GetUseCase
	deleteUseCase   *application.DeleteUseCase
}

func NewServer(repository contracts.Repository, hasher contracts.Hasher, tokener contracts.Tokener) *Server {
	return &Server{
		repository:      repository,
		registerUseCase: application.NewRegisterUseCase(repository, hasher),
		loginUseCase:    application.NewLoginUseCase(repository, hasher, tokener),
		updateUseCase:   application.NewUpdateUseCase(repository),
		getUseCase:      application.NewGetUseCase(repository),
		deleteUseCase:   application.NewDeleteUseCase(repository),
	}
}

func (s *Server) Healthy(ctx context.Context, _ *emptypb.Empty) (*HealthyResponse, error) {
	if err := s.repository.Ping(ctx); err != nil {
		return nil, status.Error(codes.Internal, "database ping failed")
	}

	metrics, err := structpb.NewStruct(map[string]any{
		"database": "ok",
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "create health metrics")
	}

	return &HealthyResponse{Metrics: metrics}, nil
}

func (s *Server) Register(_ context.Context, request *RegisterCredentialRequest) (*RegisterCredentialResponse, error) {
	if request == nil {
		return nil, ErrRequestRequired
	}

	id, err := s.registerUseCase.Execute(
		request.Username,
		request.Hash,
		request.Tags,
	)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &RegisterCredentialResponse{Id: *id}, nil
}

func (s *Server) Login(_ context.Context, request *LoginRequest) (*LoginResponse, error) {
	if request == nil {
		return nil, ErrRequestRequired
	}

	token, err := s.loginUseCase.Execute(
		request.Username,
		request.Hash,
	)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &LoginResponse{Token: *token}, nil
}

func (s *Server) Update(_ context.Context, request *UpdateCredentialRequest) (*emptypb.Empty, error) {
	if request == nil {
		return nil, ErrRequestRequired
	}

	if err := s.updateUseCase.Execute(
		request.Id,
		request.Username,
		request.Hash,
		request.Tags,
	); err != nil {
		return nil, toGRPCError(err)
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) Get(_ context.Context, request *GetCredentialRequest) (*Credential, error) {
	if request == nil {
		return nil, ErrRequestRequired
	}

	model, err := s.getUseCase.Execute(request.Id)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return credentialToProto(model), nil
}

func (s *Server) Delete(_ context.Context, request *DeleteCredentialRequest) (*emptypb.Empty, error) {
	if request == nil {
		return nil, ErrRequestRequired
	}

	if err := s.deleteUseCase.Execute(request.Id); err != nil {
		return nil, toGRPCError(err)
	}

	return &emptypb.Empty{}, nil
}

func credentialToProto(model *models.Credential) *Credential {
	return &Credential{
		Id:        model.Id.Value(),
		Username:  model.Username.Value(),
		Hash:      model.Hash.Value(),
		Tags:      model.Tags.String(),
		CreatedAt: timestamppb.New(model.CreatedAt),
		UpdatedAt: timestamppb.New(model.UpdatedAt),
	}
}

func toGRPCError(err error) error {
	switch {
	case errors.Is(err, types.ErrInvalidId),
		errors.Is(err, types.ErrInvalidUsername),
		errors.Is(err, types.ErrInvalidHash),
		errors.Is(err, types.ErrInvalidTags),
		errors.Is(err, types.ErrTooManyTags):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, clients.ErrRecordNotFound):
		return status.Error(codes.NotFound, "credential not found")
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
