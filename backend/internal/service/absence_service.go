package service

import (
	"absence-management/internal/storage"
	pb "absence-management/proto/absence/v1"
	"context"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AbsenceServiceServer struct {
	pb.UnimplementedAbsenceServiceServer
	storage storage.Storage
}

func NewAbsenceServiceServer(store storage.Storage) *AbsenceServiceServer {
	return &AbsenceServiceServer{storage: store}
}

func (s *AbsenceServiceServer) CreateAbsence(ctx context.Context, req *pb.CreateAbsenceRequest) (*pb.CreateAbsenceResponse, error) {
	// Resolve team name snapshot: look up from user's current team
	teamName := ""
	users, err := s.storage.GetUsers()
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		if u.ID == req.UserId && u.TeamID != "" {
			teams, err := s.storage.GetTeams("")
			if err != nil {
				return nil, err
			}
			for _, t := range teams {
				if t.ID == u.TeamID {
					teamName = t.Name
					break
				}
			}
			break
		}
	}

	absence := &storage.Absence{
		ID:        uuid.New().String(),
		UserID:    req.UserId,
		StartDate: req.StartDate.AsTime(),
		EndDate:   req.EndDate.AsTime(),
		Reason:    req.Reason,
		Status:    "pending",
		TeamName:  teamName,
	}

	if err := s.storage.CreateAbsence(absence); err != nil {
		return nil, err
	}

	return &pb.CreateAbsenceResponse{Absence: &pb.Absence{
		Id:        absence.ID,
		UserId:    absence.UserID,
		StartDate: timestamppb.New(absence.StartDate),
		EndDate:   timestamppb.New(absence.EndDate),
		Reason:    absence.Reason,
		Status:    absence.Status,
	}}, nil
}

func (s *AbsenceServiceServer) GetAbsences(ctx context.Context, req *pb.GetAbsencesRequest) (*pb.GetAbsencesResponse, error) {
	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()

	absences, err := s.storage.GetAbsences(req.UserId, startDate, endDate)
	if err != nil {
		return nil, err
	}

	var pbAbsences []*pb.Absence
	for _, a := range absences {
		pbAbsences = append(pbAbsences, &pb.Absence{
			Id:        a.ID,
			UserId:    a.UserID,
			StartDate: timestamppb.New(a.StartDate),
			EndDate:   timestamppb.New(a.EndDate),
			Reason:    a.Reason,
			Status:    a.Status,
		})
	}

	return &pb.GetAbsencesResponse{Absences: pbAbsences}, nil
}

func (s *AbsenceServiceServer) UpdateAbsence(ctx context.Context, req *pb.UpdateAbsenceRequest) (*pb.UpdateAbsenceResponse, error) {
	// UpdateAbsenceRequest ne transporte ni userId ni teamName. Sans relecture
	// préalable, le UPDATE écraserait user_id avec une chaîne vide et détacherait
	// l'absence de son propriétaire — ce qui la rend aussi invisible au RBAC.
	existing, err := s.storage.GetAbsenceByID(req.Id)
	if err != nil {
		return nil, err
	}

	absence := &storage.Absence{
		ID:        req.Id,
		UserID:    existing.UserID,
		TeamName:  existing.TeamName,
		StartDate: req.StartDate.AsTime(),
		EndDate:   req.EndDate.AsTime(),
		Reason:    req.Reason,
		Status:    req.Status,
	}

	if err := s.storage.UpdateAbsence(absence); err != nil {
		return nil, err
	}

	return &pb.UpdateAbsenceResponse{Absence: &pb.Absence{
		Id:        absence.ID,
		UserId:    absence.UserID,
		StartDate: timestamppb.New(absence.StartDate),
		EndDate:   timestamppb.New(absence.EndDate),
		Reason:    absence.Reason,
		Status:    absence.Status,
		TeamName:  absence.TeamName,
	}}, nil
}

func (s *AbsenceServiceServer) DeleteAbsence(ctx context.Context, req *pb.DeleteAbsenceRequest) (*pb.DeleteAbsenceResponse, error) {
	if err := s.storage.DeleteAbsence(req.Id); err != nil {
		return &pb.DeleteAbsenceResponse{Success: false}, err
	}
	return &pb.DeleteAbsenceResponse{Success: true}, nil
}
