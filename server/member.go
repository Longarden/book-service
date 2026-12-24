package main

import (
	"cmp"
	"context"
	"slices"
	"strings"

	pb "example.com/book_service/gen/library/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// emailTaken은 다른 회원이 이미 그 이메일을 쓰는지 본다
// exceptID 회원은 빼고 본다 (내 이메일을 그대로 다시 보냈을 때 막지 않으려고)
// 부르는 쪽이 이미 자물쇠를 잠갔으니 여기서는 잠그지 않는다
func (s *server) emailTaken(email string, exceptID int64) bool { //다른회원이 그 이메일을 쓰는지 아닌지 보는거임
	for _, m := range s.members { //회원을 한명씩 꺼내서 m에 담음
		if m.Email == email && m.Id != exceptID { //이메일이 같고 뺄 회원이 아니면
			return true //이미 쓰는 사람이 있음
		}
	}
	return false //끝까지 봤는데 없음
}

// 회원 추가 -> 이메일겹치면? -> 넘기고
func (s *server) CreateMember(ctx context.Context, req *pb.CreateMemberRequest) (*pb.Member, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.emailTaken(req.Email, 0) { //이메일이 있을 경우에
		return nil, status.Errorf(codes.AlreadyExists, "이미 가입된 이메일입니다: %s", req.Email) //%s 자리에 이메일이 들어감
	}
	s.nextMemberID++ //새 회원 번호 만들기
	member := &pb.Member{
		Id:    s.nextMemberID,
		Email: req.Email,
		Name:  req.Name,
	} //req에서 받은거로 회원 생성

	s.members[member.Id] = member //회원 사물함에 넣기

	return member, nil
}

//회원 한명 조회

func (s *server) GetMember(ctx context.Context, req *pb.GetMemberRequest) (*pb.Member, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	member, ok := s.members[req.Id] //ok는 있으면 true 없으면 false

	if !ok { //멤버가 없으면
		return nil, status.Errorf(codes.NotFound, "%d번 회원이 없습니다", req.Id)
	}
	return member, nil
}

// 회원 변경 -> 보낸 칸만 바꿈
func (s *server) UpdateMember(ctx context.Context, req *pb.UpdateMemberRequest) (*pb.Member, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	member, ok := s.members[req.Id]
	if !ok { //바꾸려는 멤버가 없으면
		return nil, status.Errorf(codes.NotFound, "%d번 회원이 없습니다", req.Id)
	}

	//바꾸기 전에 이메일부터 검사. 나 자신은 빼고 봄
	if req.Email != nil && s.emailTaken(*req.Email, member.Id) {
		return nil, status.Errorf(codes.AlreadyExists, "이미 가입된 이메일입니다: %s", *req.Email)
	}

	if req.Name != nil { //nil이면 안보낸거라 안바꿈
		member.Name = *req.Name
	}
	if req.Email != nil {
		member.Email = *req.Email
	}
	return member, nil
}

// 회원 제거
func (s *server) DeleteMember(ctx context.Context, req *pb.DeleteMemberRequest) (*emptypb.Empty, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.members[req.Id] //있는지만 보면 되니까 회원은 _로 버림

	if !ok { //지우려는 멤버가 없으면
		return nil, status.Errorf(codes.NotFound, "%d번 회원은 없는 상태입니다", req.Id)
	}

	for _, l := range s.loans { //대출 기록을 하나씩 보면서
		if l.Member.Id == req.Id { //이 회원의 기록이 있으면 못지움
			return nil, status.Errorf(codes.FailedPrecondition, "%d번 회원은 대출 기록이 있어서 지울 수 없습니다", req.Id)
		}
	}

	delete(s.members, req.Id) //회원 제거
	return &emptypb.Empty{}, nil
}

// 회원 목록 조회
func (s *server) ListMembers(ctx context.Context, req *pb.ListMembersRequest) (*pb.ListMembersResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1) 고르기
	var found []*pb.Member
	for _, m := range s.members {
		if !strings.Contains(m.Name, req.Query) && !strings.Contains(m.Email, req.Query) {
			continue
		}
		found = append(found, m)
	}

	// 2) 줄 세우기 (번호순)
	slices.SortFunc(found, func(a, b *pb.Member) int { return cmp.Compare(a.Id, b.Id) })

	// 3) 자르기
	start, end := pageRange(len(found), req.Offset, req.Limit)
	return &pb.ListMembersResponse{
		Members:    found[start:end],
		TotalCount: int32(len(found)),
	}, nil
}
