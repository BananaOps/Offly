package service

import (
	"absence-management/internal/storage"
	pb "absence-management/proto/absence/v1"
	"context"
	"strings"

	"github.com/google/uuid"
)

type OrganizationServiceServer struct {
	pb.UnimplementedOrganizationServiceServer
	storage storage.Storage
}

func NewOrganizationServiceServer(store storage.Storage) *OrganizationServiceServer {
	return &OrganizationServiceServer{storage: store}
}

func (s *OrganizationServiceServer) CreateDepartment(ctx context.Context, req *pb.CreateDepartmentRequest) (*pb.CreateDepartmentResponse, error) {
	dept := &storage.Department{
		ID:   uuid.New().String(),
		Name: req.Name,
	}

	if err := s.storage.CreateDepartment(dept); err != nil {
		return nil, err
	}

	return &pb.CreateDepartmentResponse{Department: &pb.Department{
		Id:   dept.ID,
		Name: dept.Name,
	}}, nil
}

func (s *OrganizationServiceServer) GetDepartments(ctx context.Context, req *pb.GetDepartmentsRequest) (*pb.GetDepartmentsResponse, error) {
	depts, err := s.storage.GetDepartments()
	if err != nil {
		return nil, err
	}

	var pbDepts []*pb.Department
	for _, d := range depts {
		pbDepts = append(pbDepts, &pb.Department{
			Id:   d.ID,
			Name: d.Name,
		})
	}

	return &pb.GetDepartmentsResponse{Departments: pbDepts}, nil
}

func (s *OrganizationServiceServer) CreateTeam(ctx context.Context, req *pb.CreateTeamRequest) (*pb.CreateTeamResponse, error) {
	name := strings.TrimSpace(req.Name)

	// Même règle que CreateUser : on renvoie l'équipe de ce nom plutôt que d'en
	// créer une seconde. L'appelant compare l'id renvoyé pour distinguer les deux.
	if name != "" {
		existing, err := s.storage.GetTeams("")
		if err != nil {
			return nil, err
		}
		for _, t := range existing {
			if strings.EqualFold(strings.TrimSpace(t.Name), name) {
				return &pb.CreateTeamResponse{Team: &pb.Team{
					Id:           t.ID,
					Name:         t.Name,
					DepartmentId: t.DepartmentID,
				}}, nil
			}
		}
	}

	team := &storage.Team{
		ID:           uuid.New().String(),
		Name:         name,
		DepartmentID: req.DepartmentId,
	}

	if err := s.storage.CreateTeam(team); err != nil {
		return nil, err
	}

	return &pb.CreateTeamResponse{Team: &pb.Team{
		Id:           team.ID,
		Name:         team.Name,
		DepartmentId: team.DepartmentID,
	}}, nil
}

func (s *OrganizationServiceServer) GetTeams(ctx context.Context, req *pb.GetTeamsRequest) (*pb.GetTeamsResponse, error) {
	teams, err := s.storage.GetTeams(req.DepartmentId)
	if err != nil {
		return nil, err
	}

	var pbTeams []*pb.Team
	for _, t := range teams {
		pbTeams = append(pbTeams, &pb.Team{
			Id:           t.ID,
			Name:         t.Name,
			DepartmentId: t.DepartmentID,
		})
	}

	return &pb.GetTeamsResponse{Teams: pbTeams}, nil
}

func (s *OrganizationServiceServer) UpdateDepartment(ctx context.Context, req *pb.UpdateDepartmentRequest) (*pb.UpdateDepartmentResponse, error) {
	dept := &storage.Department{
		ID:   req.Id,
		Name: req.Name,
	}

	if err := s.storage.UpdateDepartment(dept); err != nil {
		return nil, err
	}

	return &pb.UpdateDepartmentResponse{Department: &pb.Department{
		Id:   dept.ID,
		Name: dept.Name,
	}}, nil
}

func (s *OrganizationServiceServer) DeleteDepartment(ctx context.Context, req *pb.DeleteDepartmentRequest) (*pb.DeleteDepartmentResponse, error) {
	if err := s.storage.DeleteDepartment(req.Id); err != nil {
		return &pb.DeleteDepartmentResponse{Success: false}, err
	}
	return &pb.DeleteDepartmentResponse{Success: true}, nil
}

func (s *OrganizationServiceServer) UpdateTeam(ctx context.Context, req *pb.UpdateTeamRequest) (*pb.UpdateTeamResponse, error) {
	team := &storage.Team{
		ID:           req.Id,
		Name:         strings.TrimSpace(req.Name),
		DepartmentID: req.DepartmentId,
	}

	// Un renommage n'envoie pas de département : sans ce repli, il détacherait
	// l'équipe du sien — la panne qu'a connue job_profile.
	if team.DepartmentID == "" {
		existing, err := s.storage.GetTeams("")
		if err != nil {
			return nil, err
		}
		for _, t := range existing {
			if t.ID == req.Id {
				team.DepartmentID = t.DepartmentID
				break
			}
		}
	}

	if err := s.storage.UpdateTeam(team); err != nil {
		return nil, err
	}

	return &pb.UpdateTeamResponse{Team: &pb.Team{
		Id:           team.ID,
		Name:         team.Name,
		DepartmentId: team.DepartmentID,
	}}, nil
}

func (s *OrganizationServiceServer) DeleteTeam(ctx context.Context, req *pb.DeleteTeamRequest) (*pb.DeleteTeamResponse, error) {
	// Les membres sont détachés d'abord : sans cela ils garderaient un team_id
	// fantôme, et disparaîtraient de l'interface, qui ne les rangerait ni dans
	// une équipe ni dans « Sans équipe ».
	users, err := s.storage.GetUsers()
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		if u.TeamID == req.Id {
			u.TeamID = ""
			if err := s.storage.UpdateUser(u); err != nil {
				return nil, err
			}
		}
	}

	if err := s.storage.DeleteTeam(req.Id); err != nil {
		return &pb.DeleteTeamResponse{Success: false}, err
	}
	return &pb.DeleteTeamResponse{Success: true}, nil
}
