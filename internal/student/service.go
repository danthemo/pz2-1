package student

import (
	"context"

	"example.com/pz2-grpc/gen/studentpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	studentpb.UnimplementedStudentServiceServer
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Ping(_ context.Context, req *studentpb.PingRequest) (*studentpb.PingResponse, error) {
	message := req.GetMessage()
	if message == "" {
		message = "ping"
	}

	return &studentpb.PingResponse{
		Message: "Server received: " + message,
	}, nil
}

func (s *Service) GetStudentByID(_ context.Context, req *studentpb.GetStudentRequest) (*studentpb.GetStudentResponse, error) {
	id := req.GetId()
	if id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid student id")
	}

	student, err := s.repo.GetByID(id)
	if err != nil {
		return nil, status.Error(codes.NotFound, "student not found")
	}

	return &studentpb.GetStudentResponse{
		Student: student,
	}, nil
}
