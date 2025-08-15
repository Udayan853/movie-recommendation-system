exec:
	protoc --go_out="." --go-grpc_out="." proto/movies.proto
	protoc --go_out="." --go-grpc_out="." proto/recommendation.proto
	protoc --go_out="." --go-grpc_out="." proto/users.proto

clean:
	rm -rf ./pkg/pb/*
