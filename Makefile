exec:
	protoc --go_out="." --go-grpc_out="." --go_opt=module=github.com/Udayan853/movie-recommendation-system --go-grpc_opt=module=github.com/Udayan853/movie-recommendation-system proto/movies.proto
	protoc --go_out="." --go-grpc_out="." --go_opt=module=github.com/Udayan853/movie-recommendation-system --go-grpc_opt=module=github.com/Udayan853/movie-recommendation-system proto/recommendation.proto
	protoc --go_out="." --go-grpc_out="." --go_opt=module=github.com/Udayan853/movie-recommendation-system --go-grpc_opt=module=github.com/Udayan853/movie-recommendation-system proto/users.proto

clean:
	rm -rf ./pkg/pb/*
