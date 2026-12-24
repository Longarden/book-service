# book-service
golang-grpc-docker-k8s


## 실행

```bash
go run ./server
```

## 확인

서버를 켜 둔 채로 다른 터미널에서 실행

```bash
grpcurl -plaintext localhost:50051 list
```
