.PHONY: exec build delete-images run stop clean

exec:
	protoc --go_out="." --go-grpc_out="." --go_opt=module=github.com/Udayan853/movie-recommendation-system --go-grpc_opt=module=github.com/Udayan853/movie-recommendation-system proto/movies.proto
	protoc --go_out="." --go-grpc_out="." --go_opt=module=github.com/Udayan853/movie-recommendation-system --go-grpc_opt=module=github.com/Udayan853/movie-recommendation-system proto/recommendation.proto
	protoc --go_out="." --go-grpc_out="." --go_opt=module=github.com/Udayan853/movie-recommendation-system --go-grpc_opt=module=github.com/Udayan853/movie-recommendation-system proto/users.proto

build: exec
	sudo docker-compose build

delete-images:
	sudo docker rmi movies:latest || true
	sudo docker rmi users:latest || true
	sudo docker rmi recommendation:latest || true
	sudo docker rmi api-gateway:latest || true
	sudo docker image prune -f

run:
	sudo docker-compose up -d

stop:
	sudo docker-compose stop

clean: stop
	rm -rf ./pkg/pb/*
	sudo docker-compose down
