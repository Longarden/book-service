package main

import (
	"log"
	"net"
	"sync"

	pb "example.com/book_service/gen/library/v1" // pb = protocol buffer 약자임
	// "example.com/grpc_demo/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct { //안 만든 함수는 Unimplemented가 대신 처리함
	pb.UnimplementedBookServiceServer
	pb.UnimplementedMemberServiceServer
	pb.UnimplementedLoanServiceServer

	mu         sync.Mutex         // 자물쇠: 요청이 동시에 와도 한 명씩
	books      map[int64]*pb.Book // 책 사물함: 번호 -> 책
	nextBookID int64              // 마지막으로 준 책 번호

	members      map[int64]*pb.Member // 회원 사물함: 번호 -> 회원
	nextMemberID int64                // 마지막으로 준 회원 번호

	loans      map[int64]*pb.Loan // 대출 기록 사물함: 번호 -> 대출 기록
	nextLoanID int64              // 마지막으로 준 대출 번호
}

func main() {
	lis, err := net.Listen("tcp", ":50051") // tcp로 50051 포트에서 연결을 기다림
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer() //grpc 서버 생성
	srv := &server{       //서버 구조체 생성
		books:   map[int64]*pb.Book{}, //빈 사물함 만들기
		members: map[int64]*pb.Member{},
		loans:   map[int64]*pb.Loan{},
	}
	pb.RegisterBookServiceServer(s, srv) //BookService 서버 등록
	pb.RegisterMemberServiceServer(s, srv)
	pb.RegisterLoanServiceServer(s, srv)

	reflection.Register(s) //reflection 은 gRPC 서버에 대한 정보를 제공하는 기능을 활성화함

	log.Println("Server is running on port 50051...")
	log.Fatal(s.Serve(lis)) //서버 돌고 -> 서버가 에러로 멈추면 에러 출력하고 종료
}
