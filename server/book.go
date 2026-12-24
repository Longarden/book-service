package main

import (
	"context"

	pb "example.com/book_service/gen/library/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"cmp"
	"slices"
	"strings"
)

//책추가

func (s *server) CreateBook(ctx context.Context, req *pb.CreateBookRequest) (*pb.Book, error) { //여기서 req 는 클라이언트가 보낸값임
	//ctx는 gRPC에서 요청과 응답을 처리하는데 사용되는 컨텍스트 객체임
	s.mu.Lock()
	defer s.mu.Unlock() //사용하니까 뮤텍스 떄매 잠구고 defer로 안전하게

	s.nextBookID++
	book := &pb.Book{
		Id:         s.nextBookID,
		Title:      req.Title,
		Author:     req.Author,
		Isbn:       req.Isbn,
		PageCount:  req.PageCount,
		CreateTime: timestamppb.Now(),
	} //req에서 받은거로 구조체 생성

	s.books[s.nextBookID] = book //책 추가

	return book, nil //책 반환

} // 책 추가함수구현

func (s *server) GetBook(ctx context.Context, req *pb.GetBookRequest) (*pb.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	book, ok := s.books[req.Id] // 책 번호로 책을 찾기

	if !ok {
		return nil, status.Errorf(codes.NotFound, "Book with ID %d not found", req.Id) //책이 없으면 에러 반환
	}

	return book, nil

}

// 책 제거 -> 있는지 조회하고 있으면 제거 없으면 없다고 에러로 리턴
func (s *server) DeleteBook(ctx context.Context, req *pb.DeleteBookRequest) (*emptypb.Empty, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.books[req.Id]; !ok { // 책이 없으면
		return nil, status.Errorf(codes.NotFound, "Book with ID %d not found", req.Id) //책이 없으면 에러 반환
	}

	delete(s.books, req.Id) //책 제거

	return &emptypb.Empty{}, nil //책 제거 성공하면 빈값 반환

}

// 책을 조회한 다음에 바꿈
func (s *server) UpdateBook(ctx context.Context, req *pb.UpdateBookRequest) (*pb.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	book, ok := s.books[req.Id]

	if !ok {
		return nil, status.Errorf(codes.NotFound, "Book with ID %d not found", req.Id)
	}

	// 옵셔널로 {id, time ...}뭐 이런식으로 오니까 아닌건 그냥 안바꾸고 있는거만 바꾸게끔 조건 처리

	if req.Title != nil {
		book.Title = *req.Title
	}
	if req.Author != nil {
		book.Author = *req.Author
	}
	if req.Isbn != nil {
		book.Isbn = *req.Isbn
	}
	if req.PageCount != nil {
		book.PageCount = *req.PageCount
	}

	return book, nil
}

//책목록 조회
/*
책을 처음에 고르고 query
줄을 세워야됨 sort_by로 줄 세우기
그다음에 offset로 몇번째부터 가져올지
limit로 몇개 가져올지
*/

func pageRange(total int, offset, limit int32) (start, end int) { //시작이랑 끝 인덱스 조절해주는거
	start = min(max(int(offset), 0), total)
	end = total
	if limit > 0 { // limit을 보냈을 때만 자르기
		end = min(start+int(limit), total)
	}
	return start, end
}

func (s *server) ListBooks(ctx context.Context, req *pb.ListBooksRequest) (*pb.ListBooksResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var found []*pb.Book
	for _, book := range s.books {
		if !strings.Contains(book.Title, req.Query) && !strings.Contains(book.Author, req.Query) {
			continue
		} // 책 제목이나 저자에 검색어가 포함되어 있지 않으면 건너뛰기
		if req.Status == pb.BookStatus_BOOK_STATUS_LOANED && !s.isLoaned(book.Id) {
			continue
		} // "대출 중만" 달라고 했는데 대출 중이 아니면 건너뛰기
		if req.Status == pb.BookStatus_BOOK_STATUS_AVAILABLE && s.isLoaned(book.Id) {
			continue
		} // "대출 가능만" 달라고 했는데 대출 중이면 건너뛰기
		found = append(found, book)
	} //end of for

	// 정렬
	slices.SortFunc(found, func(a, b *pb.Book) int {
		c := cmp.Compare(a.Id, b.Id) // id 기준으로 처음엔 정렬하기
		if req.SortBy == pb.BookSortField_BOOK_SORT_FIELD_TITLE {
			c = cmp.Compare(a.Title, b.Title)
		}
		if req.Descending {
			c = -c // 내림차순이면 부호 바꾸기
		}
		return c
	}) //end of sort

	// 페이지 범위 계산
	start, end := pageRange(len(found), req.Offset, req.Limit)
	return &pb.ListBooksResponse{
		Books:      found[start:end],
		TotalCount: int32(len(found)),
	}, nil
}
