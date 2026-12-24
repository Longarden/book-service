package main

import (
	"cmp"
	"context"
	"slices"
	"time"

	pb "example.com/book_service/gen/library/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// isLoaned는 그 책이 지금 대출 중인지 본다
// 부르는 쪽이 이미 자물쇠를 잠갔으니 여기서는 잠그지 않는다
func (s *server) isLoaned(bookID int64) bool {
	for _, l := range s.loans { //대출 기록을 하나씩 꺼내서 l에 담음
		if l.Book.Id == bookID && l.ReturnedAt == nil { //그 책이고 반납 시각이 비어있으면
			return true //아직 안돌려줬으니까 대출 중
		}
	}
	return false //끝까지 봤는데 없으면 빌릴 수 있음
}

// saveLoan은 대출 기록을 만들어 사물함에 넣는다 (CreateLoan에서 부른다)
func (s *server) saveLoan(book *pb.Book, member *pb.Member) *pb.Loan {
	now := time.Now()
	s.nextLoanID++
	loan := &pb.Loan{
		Id:       s.nextLoanID,
		Book:     book,
		Member:   member,
		LoanedAt: timestamppb.New(now),
		DueAt:    timestamppb.New(now.AddDate(0, 0, 14)), // 14일 뒤까지 반납
	} // ReturnedAt은 일부러 비워 둔다. 비어 있으면 대출 중이라는 뜻
	s.loans[loan.Id] = loan
	return loan
}

// 책 빌리기 -> 책 있나? -> 회원 있나? -> 대출 중인가? -> 다 통과하면 저장
func (s *server) CreateLoan(ctx context.Context, req *pb.CreateLoanRequest) (*pb.Loan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	book, ok := s.books[req.BookId] //빌리려는 책 찾기
	if !ok {                        //책이 없으면
		return nil, status.Errorf(codes.NotFound, "%d번 책이 없습니다", req.BookId)
	}

	member, ok := s.members[req.MemberId] //빌리는 회원 찾기
	if !ok {                              //회원이 없으면
		return nil, status.Errorf(codes.NotFound, "%d번 회원이 없습니다", req.MemberId)
	}

	if s.isLoaned(book.Id) { //이미 누가 빌려간 책이면
		return nil, status.Errorf(codes.FailedPrecondition, "%d번 책은 이미 대출 중입니다", book.Id)
	}

	return s.saveLoan(book, member), nil //대출 기록 만들어서 저장하고 반환
}

// 대출 기록 하나 조회
func (s *server) GetLoan(ctx context.Context, req *pb.GetLoanRequest) (*pb.Loan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	loan, ok := s.loans[req.Id]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "%d번 대출 기록이 없습니다", req.Id)
	}
	return loan, nil
}

// 책 반납. 반납 시각만 적는다
func (s *server) ReturnLoan(ctx context.Context, req *pb.ReturnLoanRequest) (*pb.Loan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	loan, ok := s.loans[req.Id] //반납할 대출 기록 찾기
	if !ok {                    //기록이 없으면
		return nil, status.Errorf(codes.NotFound, "%d번 대출 기록이 없습니다", req.Id)
	}

	if loan.ReturnedAt != nil { //반납 시각이 이미 있으면 또 반납 못하게 막음
		return nil, status.Errorf(codes.FailedPrecondition, "%d번 대출은 이미 반납했습니다", req.Id)
	}

	loan.ReturnedAt = timestamppb.Now() //지금 시각을 적으면 반납 완료
	return loan, nil
}

// 대출 기록 목록 조회
func (s *server) ListLoans(ctx context.Context, req *pb.ListLoansRequest) (*pb.ListLoansResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1) 고르기. 번호를 안 보내면 0이라서 "조건 없음"으로 본다
	var found []*pb.Loan
	for _, l := range s.loans {
		if req.BookId != 0 && l.Book.Id != req.BookId { //찾는 책이 아니면 건너뛰기
			continue
		}
		if req.MemberId != 0 && l.Member.Id != req.MemberId { //찾는 회원이 아니면 건너뛰기
			continue
		}
		if req.ActiveOnly && l.ReturnedAt != nil { //안돌려준것만 달라고 했는데 반납한거면 건너뛰기
			continue
		}
		found = append(found, l)
	}

	// 2) 줄 세우기 (번호순)
	slices.SortFunc(found, func(a, b *pb.Loan) int { return cmp.Compare(a.Id, b.Id) })

	// 3) 자르기
	start, end := pageRange(len(found), req.Offset, req.Limit)
	return &pb.ListLoansResponse{
		Loans:      found[start:end],
		TotalCount: int32(len(found)),
	}, nil
}
